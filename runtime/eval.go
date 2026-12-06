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
	Protected      []string    `json:"protected_paths"`
	Checks         CheckConfig `json:"verification"`
}

type evalResult struct {
	Scenario string         `json:"scenario"`
	Variant  string         `json:"variant"`
	Provider string         `json:"provider"`
	Model    string         `json:"model"`
	Run      providerResult `json:"run"`
	Checks   []CheckResult  `json:"checks"`
	Accepted bool           `json:"accepted"`
	Reason   string         `json:"reason,omitempty"`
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

func evaluate(ctx context.Context, root string, config evalConfig, runner providerRunner) (evalResult, error) {
	result := evalResult{Scenario: config.Scenario, Variant: config.Variant, Provider: config.Provider, Model: config.Model}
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
	result.Run, err = runner(ctx, request)
	if err != nil {
		result.Reason = "provider failed"
		return result, err
	}
	if !sameProtected(root, config.Protected, before) {
		result.Reason = "protected regression files changed"
		return result, errors.New(result.Reason)
	}
	if ctx.Err() != nil {
		return result, ctx.Err()
	}
	result.Checks, err = runChecks(config.Checks, root, request.Timeout)
	if err != nil {
		return result, err
	}
	for _, check := range result.Checks {
		if check.Status != "PASS" {
			result.Reason = "independent check failed: " + check.Name
			return result, errors.New(result.Reason)
		}
	}
	if !sameProtected(root, config.Protected, before) {
		result.Reason = "protected regression files changed during verification"
		return result, errors.New(result.Reason)
	}
	result.Accepted = true
	return result, nil
}

func evalCommand(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: engineering eval CONFIG --cwd WORKSPACE --execute")
	}
	flags := flag.NewFlagSet("eval", flag.ContinueOnError)
	root := flags.String("cwd", "", "fresh trusted disposable workspace")
	confirmed := flags.Bool("execute", false, "authorize provider and verification commands")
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
	result, runErr := evaluate(context.Background(), path, config, runProvider)
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		return err
	}
	if runErr != nil {
		return fmt.Errorf("evaluation not accepted: %w", runErr)
	}
	return nil
}
