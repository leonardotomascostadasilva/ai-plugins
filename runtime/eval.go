package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type evalConfig struct {
	Scenario       string      `json:"scenario"`
	Variant        string      `json:"variant"`
	Provider       string      `json:"provider"`
	Model          string      `json:"model"`
	Prompt         string      `json:"prompt"`
	TimeoutSeconds int         `json:"timeout_seconds"`
	MaxAttempts    int         `json:"max_attempts,omitempty"`
	TokenBudget    int64       `json:"token_budget,omitempty"`
	Protected      []string    `json:"protected_paths"`
	Checks         CheckConfig `json:"verification"`
}

type evalAttempt struct {
	Run    providerResult `json:"run"`
	Checks []CheckResult  `json:"checks"`
}

type evalResult struct {
	Revision  string         `json:"revision,omitempty"`
	Scenario  string         `json:"scenario"`
	Variant   string         `json:"variant"`
	Provider  string         `json:"provider"`
	Model     string         `json:"model"`
	Run       providerResult `json:"run"`
	Checks    []CheckResult  `json:"checks"`
	Accepted  bool           `json:"accepted"`
	Retryable bool           `json:"retryable"`
	Reason    string         `json:"reason,omitempty"`
	Attempts  []evalAttempt  `json:"attempts"`
	Tokens    *int64         `json:"total_tokens"`
}

func protectedDigests(root string, paths []string) (map[string]string, error) {
	if len(paths) == 0 {
		return nil, errors.New("protected regression files required")
	}
	result := make(map[string]string, len(paths))
	for _, name := range paths {
		clean := filepath.Clean(name)
		if filepath.IsAbs(name) || clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
			return nil, errors.New("protected path must be relative to workspace")
		}
		path := root
		for _, part := range strings.Split(clean, string(os.PathSeparator)) {
			path = filepath.Join(path, part)
			info, err := os.Lstat(path)
			if err != nil || info.Mode()&os.ModeSymlink != 0 {
				return nil, errors.New("protected path missing or contains symlink")
			}
		}
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 8<<20 {
			return nil, errors.New("protected path must be a bounded regular file")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		result[clean] = hash(data)
	}
	return result, nil
}

func sameProtected(root string, paths []string, before map[string]string) bool {
	after, err := protectedDigests(root, paths)
	if err != nil || len(before) != len(after) {
		return false
	}
	for name, digest := range before {
		if after[name] != digest {
			return false
		}
	}
	return true
}

func evaluate(parent context.Context, root string, config evalConfig, runner providerRunner) (result evalResult, runErr error) {
	result = evalResult{Scenario: config.Scenario, Variant: config.Variant, Provider: config.Provider, Model: config.Model}
	if !nonempty(config.Scenario) || !nonempty(config.Variant) || config.TimeoutSeconds < 1 || config.TimeoutSeconds > 3600 {
		return result, errors.New("scenario, variant and timeout required")
	}
	request := providerRequest{Provider: config.Provider, Model: config.Model, Root: root, Prompt: config.Prompt, Timeout: time.Duration(config.TimeoutSeconds) * time.Second}
	if _, _, err := providerArgs(request); err != nil {
		return result, err
	}
	if err := validateChecks(config.Checks); err != nil {
		return result, err
	}
	before, err := protectedDigests(root, config.Protected)
	if err != nil {
		return result, err
	}
	budget, err := newEvalBudget(config.TokenBudget, config.MaxAttempts)
	if err != nil {
		return result, err
	}
	ctx, cancel := context.WithTimeout(parent, request.Timeout)
	defer cancel()
	defer func() { result.Tokens = budget.measured() }()
	for {
		if ctx.Err() != nil {
			return result, ctx.Err()
		}
		if err := budget.begin(); err != nil {
			return result, err
		}
		result.Run, err = runner(ctx, request)
		result.Checks = nil
		result.Retryable = false
		usageErr := budget.observe(config.Provider, result.Run.Usage)
		result.Attempts = append(result.Attempts, evalAttempt{Run: result.Run})
		if err != nil {
			result.Reason = "provider failed"
			return result, err
		}
		if usageErr != nil {
			result.Reason = usageErr.Error()
			return result, usageErr
		}
		if !sameProtected(root, config.Protected, before) {
			result.Reason = "protected regression files changed"
			return result, errors.New(result.Reason)
		}
		if ctx.Err() != nil {
			return result, ctx.Err()
		}
		result.Checks, err = runChecksContext(ctx, config.Checks, root, request.Timeout)
		result.Attempts[len(result.Attempts)-1].Checks = result.Checks
		if err != nil {
			return result, err
		}
		if !sameProtected(root, config.Protected, before) {
			result.Reason = "protected regression files changed during verification"
			return result, errors.New(result.Reason)
		}
		var failed []string
		for _, check := range result.Checks {
			if check.Status == "BLOCKED" {
				result.Reason = "verification blocked: " + check.Name
				return result, errors.New(result.Reason)
			}
			if check.Status != "PASS" {
				failed = append(failed, check.Name)
			}
		}
		if ctx.Err() != nil {
			return result, ctx.Err()
		}
		if len(failed) == 0 {
			result.Accepted = true
			result.Reason = ""
			return result, nil
		}
		result.Retryable = true
		result.Reason = "independent checks failed: " + strings.Join(failed, ", ")
		// Start a fresh bounded attempt only for observed verification failures.
		request.Prompt = config.Prompt + "\nRepair the current workspace. Independent checks failed: " + strings.Join(failed, ", ")
	}
}

func evalCommand(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: engineering eval CONFIG --cwd WORKSPACE --execute [--isolated] [--evidence-dir NEW_DIR]")
	}
	flags := flag.NewFlagSet("eval", flag.ContinueOnError)
	root := flags.String("cwd", "", "fresh trusted disposable workspace")
	confirmed := flags.Bool("execute", false, "authorize provider and verification commands")
	isolated := flags.Bool("isolated", false, "use and discard a detached worktree at source HEAD")
	evidenceDir := flags.String("evidence-dir", "", "opt-in local raw evidence in a new directory outside the repository")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 || !*confirmed || *root == "" {
		return errors.New("workspace and explicit execution approval required")
	}
	path, err := filepath.Abs(*root)
	if err != nil {
		return err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	var config evalConfig
	if err := readJSON(args[0], &config); err != nil {
		return err
	}
	var result evalResult
	var runErr error
	if *evidenceDir != "" {
		if !*isolated {
			return errors.New("evidence capture requires --isolated")
		}
		result, runErr = evaluateWithEvidence(context.Background(), path, config, *evidenceDir, runProvider)
	} else if *isolated {
		result, runErr = evaluateIsolated(context.Background(), path, config, runProvider)
	} else {
		result, runErr = evaluate(context.Background(), path, config, runProvider)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		return err
	}
	if runErr != nil {
		return fmt.Errorf("evaluation not accepted: %w", runErr)
	}
	return nil
}
