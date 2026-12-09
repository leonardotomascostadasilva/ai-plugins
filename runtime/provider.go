package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
)

type providerRequest struct {
	Provider       string
	Model          string
	Root           string
	Prompt         string
	Timeout        time.Duration
	Capture        func([]byte) error
	ReadOnly       bool
	RequireHandoff bool
}

type providerUsage struct {
	Input         *int64 `json:"input_tokens"`
	Output        *int64 `json:"output_tokens"`
	Cached        *int64 `json:"cached_input_tokens,omitempty"`
	CacheCreation *int64 `json:"cache_creation_input_tokens,omitempty"`
}

type providerResult struct {
	Usage   providerUsage `json:"usage"`
	Seconds float64       `json:"seconds"`
	Digest  string        `json:"output_sha256"`
	Handoff string        `json:"handoff,omitempty"`
}

type providerRunner func(context.Context, providerRequest) (providerResult, error)

func providerArgs(request providerRequest) (string, []string, error) {
	if !nonempty(request.Model) || strings.HasPrefix(request.Model, "-") || !nonempty(request.Prompt) || len(request.Prompt) > 32000 || !nonempty(request.Root) || request.Timeout <= 0 || request.Timeout > time.Hour {
		return "", nil, errors.New("explicit model, project, bounded prompt and timeout required")
	}
	switch request.Provider {
	case "codex":
		sandbox := "workspace-write"
		if request.ReadOnly {
			sandbox = "read-only"
		}
		return "codex", []string{"exec", "--json", "--sandbox", sandbox, "--model", request.Model, "--", request.Prompt}, nil
	case "claude":
		if request.ReadOnly {
			return "claude", []string{"-p", "--output-format", "json", "--permission-mode", "plan", "--tools", "Read,Glob,Grep", "--model", request.Model, "--", request.Prompt}, nil
		}
		return "claude", []string{"-p", "--output-format", "json", "--permission-mode", "default", "--model", request.Model, "--", request.Prompt}, nil
	default:
		return "", nil, errors.New("provider must be codex or claude")
	}
}

const providerOutputLimit = 8 << 20

type providerOutput struct {
	buffer   bytes.Buffer
	overflow bool
}

func (out *providerOutput) Write(p []byte) (int, error) {
	if len(p) > providerOutputLimit-out.buffer.Len() {
		out.overflow = true
		return len(p), nil
	}
	return out.buffer.Write(p)
}

func runProvider(parent context.Context, request providerRequest) (providerResult, error) {
	tool, args, err := providerArgs(request)
	if err != nil {
		return providerResult{}, err
	}
	ctx, cancel := context.WithTimeout(parent, request.Timeout)
	defer cancel()
	start := time.Now()
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Dir = request.Root
	cmd.WaitDelay = 2 * time.Second
	var out providerOutput
	cmd.Stdout, cmd.Stderr = &out, io.Discard
	err = cmd.Run()
	result := providerResult{Seconds: time.Since(start).Seconds(), Digest: hash(out.buffer.Bytes())}
	if request.Capture != nil && !out.overflow {
		if captureErr := request.Capture(out.buffer.Bytes()); captureErr != nil {
			return result, fmt.Errorf("capture provider output: %w", captureErr)
		}
	}
	if ctx.Err() != nil {
		return result, ctx.Err()
	}
	if err != nil {
		return result, fmt.Errorf("provider process failed: %w", err)
	}
	if out.overflow {
		return result, errors.New("provider output exceeded limit")
	}
	result.Usage, err = parseProviderUsage(request.Provider, out.buffer.Bytes())
	if err == nil && (request.ReadOnly || request.RequireHandoff) {
		result.Handoff = providerHandoff(request.Provider, out.buffer.Bytes())
		if result.Handoff == "" {
			err = errors.New("provider did not return a handoff")
		}
	}
	return result, err
}

func parseProviderUsage(provider string, data []byte) (providerUsage, error) {
	type event struct {
		Type    string        `json:"type"`
		Subtype string        `json:"subtype"`
		IsError bool          `json:"is_error"`
		Usage   providerUsage `json:"usage"`
	}
	var usage providerUsage
	if provider == "codex" {
		scanner := bufio.NewScanner(bytes.NewReader(data))
		scanner.Buffer(make([]byte, 4096), providerOutputLimit)
		completed := 0
		for scanner.Scan() {
			if len(bytes.TrimSpace(scanner.Bytes())) == 0 {
				continue
			}
			var row event
			if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
				return usage, errors.New("invalid Codex event")
			}
			switch row.Type {
			case "error", "turn.failed":
				return usage, errors.New("Codex reported failure")
			case "turn.completed":
				completed++
				usage = row.Usage
			}
		}
		if scanner.Err() != nil || completed != 1 {
			return usage, errors.New("exactly one completed Codex turn required")
		}
	} else if provider == "claude" {
		var row event
		if err := json.Unmarshal(data, &row); err != nil || row.Type != "result" || row.Subtype != "success" || row.IsError {
			return usage, errors.New("Claude did not report successful completion")
		}
		usage = row.Usage
		// Claude reports cache reads separately from uncached input.
		var cache struct {
			Usage struct {
				Read *int64 `json:"cache_read_input_tokens"`
			} `json:"usage"`
		}
		if err := json.Unmarshal(data, &cache); err != nil {
			return usage, errors.New("invalid Claude usage")
		}
		usage.Cached = cache.Usage.Read
	} else {
		return usage, errors.New("unknown provider")
	}
	for _, value := range []*int64{usage.Input, usage.Output, usage.Cached, usage.CacheCreation} {
		if value != nil && (*value < 0 || *value > 1_000_000_000_000) {
			return usage, errors.New("invalid provider token count")
		}
	}
	return usage, nil
}

func providerHandoff(provider string, data []byte) string {
	if provider == "claude" {
		var result struct {
			Result string `json:"result"`
		}
		_ = json.Unmarshal(data, &result)
		return boundedText(result.Result, 8192)
	}
	var handoff string
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		var event struct {
			Type string `json:"type"`
			Item struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"item"`
		}
		if json.Unmarshal(line, &event) == nil && event.Type == "item.completed" && event.Item.Type == "agent_message" {
			handoff = event.Item.Text
		}
	}
	return boundedText(handoff, 8192)
}
