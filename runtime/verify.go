package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Check struct {
	Name string   `json:"name"`
	Argv []string `json:"argv"`
}

type CheckConfig struct {
	Checks []Check `json:"checks"`
}

type CheckResult struct {
	Name       string   `json:"name"`
	Argv       []string `json:"argv"`
	Status     string   `json:"status"`
	ExitCode   *int     `json:"exit_code,omitempty"`
	OutputHash string   `json:"output_sha256,omitempty"`
	OutputTail string   `json:"output_tail,omitempty"`
	Reason     string   `json:"reason,omitempty"`
	Seconds    float64  `json:"seconds"`
}

func validateChecks(config CheckConfig) error {
	if len(config.Checks) == 0 {
		return errors.New("checks must be a nonempty list")
	}
	for _, check := range config.Checks {
		if !nonempty(check.Name) || len(check.Argv) == 0 {
			return errors.New("check name and argv required")
		}
		for _, arg := range check.Argv {
			if arg == "" || strings.ContainsRune(arg, 0) {
				return errors.New("argv must contain nonempty strings without NUL")
			}
		}
	}
	return nil
}

func runCheck(check Check, cwd string, timeout time.Duration) CheckResult {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, check.Argv[0], check.Argv[1:]...)
	cmd.Dir = cwd
	cmd.WaitDelay = 2 * time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	result := CheckResult{Name: check.Name, Argv: check.Argv, Seconds: time.Since(start).Seconds()}
	if ctx.Err() != nil {
		result.Status = "BLOCKED"
		result.Reason = "timeout"
		return result
	}
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		result.Status = "PASS"
		code := 0
		result.ExitCode = &code
	case errors.As(err, &exitErr):
		result.Status = "FAIL"
		code := exitErr.ExitCode()
		result.ExitCode = &code
	default:
		result.Status = "BLOCKED"
		result.Reason = err.Error()
		return result
	}

	output := append(stdout.Bytes(), stderr.Bytes()...)
	result.OutputHash = hash(output)
	if len(output) > 4000 {
		output = output[len(output)-4000:]
	}
	result.OutputTail = strings.ToValidUTF8(string(output), "\uFFFD")
	return result
}

func runChecks(config CheckConfig, cwd string, timeout time.Duration) ([]CheckResult, error) {
	if err := validateChecks(config); err != nil {
		return nil, err
	}
	if timeout <= 0 {
		return nil, errors.New("timeout must be positive")
	}
	results := make([]CheckResult, 0, len(config.Checks))
	for _, check := range config.Checks {
		results = append(results, runCheck(check, cwd, timeout))
	}
	return results, nil
}

func verifyCommand(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: engineering verify CONFIG --cwd PROJECT --execute [--timeout SECONDS]")
	}
	flags := flag.NewFlagSet("verify", flag.ContinueOnError)
	cwd := flags.String("cwd", "", "trusted project directory")
	timeout := flags.Int("timeout", 120, "timeout in seconds")
	execute := flags.Bool("execute", false, "confirm reviewed local commands")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 || *cwd == "" || *timeout < 1 || *timeout > 3600 {
		return errors.New("project and timeout between 1 and 3600 seconds required")
	}
	var config CheckConfig
	if err := readJSON(args[0], &config); err != nil {
		return err
	}
	if err := validateChecks(config); err != nil {
		return err
	}
	if !*execute {
		return errors.New("review commands and explicitly pass --execute")
	}
	root, err := filepath.Abs(*cwd)
	if err != nil {
		return err
	}
	info, err := os.Stat(root)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("project must be a directory")
	}
	results, err := runChecks(config, root, time.Duration(*timeout)*time.Second)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(results); err != nil {
		return err
	}
	for _, result := range results {
		if result.Status != "PASS" {
			return fmt.Errorf("verification did not pass")
		}
	}
	return nil
}
