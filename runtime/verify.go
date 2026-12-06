package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	stdhash "hash"
	"io"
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
	return runCheckWithOutput(check, cwd, timeout, newCheckOutput(), nil)
}

func runCheckWithOutput(check Check, cwd string, timeout time.Duration, output *checkOutput, extra io.Writer) CheckResult {
	return runCheckContextWithOutput(context.Background(), check, cwd, timeout, output, extra)
}

func runCheckContextWithOutput(parent context.Context, check Check, cwd string, timeout time.Duration, output *checkOutput, extra io.Writer) CheckResult {
	start := time.Now()
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, check.Argv[0], check.Argv[1:]...)
	cmd.Dir = cwd
	cmd.WaitDelay = 2 * time.Second
	var writer io.Writer = output
	if extra != nil {
		writer = io.MultiWriter(output, extra)
	}
	cmd.Stdout = writer
	cmd.Stderr = writer

	err := cmd.Run()
	result := CheckResult{Name: check.Name, Argv: check.Argv, Seconds: time.Since(start).Seconds()}
	result.OutputHash = fmt.Sprintf("%x", output.digest.Sum(nil))
	result.OutputTail = strings.ToValidUTF8(string(output.tail), "\uFFFD")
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

	return result
}

func runChecks(config CheckConfig, cwd string, timeout time.Duration) ([]CheckResult, error) {
	return runChecksContext(context.Background(), config, cwd, timeout)
}

func runChecksContext(ctx context.Context, config CheckConfig, cwd string, timeout time.Duration) ([]CheckResult, error) {
	if err := validateChecks(config); err != nil {
		return nil, err
	}
	if timeout <= 0 {
		return nil, errors.New("timeout must be positive")
	}
	results := make([]CheckResult, 0, len(config.Checks))
	for _, check := range config.Checks {
		results = append(results, runCheckContextWithOutput(ctx, check, cwd, timeout, newCheckOutput(), nil))
	}
	return results, nil
}

func verifyCommand(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: engineering verify CONFIG --cwd PROJECT --execute [--timeout SECONDS] [--compact [--fail-fast]]")
	}
	flags := flag.NewFlagSet("verify", flag.ContinueOnError)
	cwd := flags.String("cwd", "", "trusted project directory")
	timeout := flags.Int("timeout", 120, "timeout in seconds")
	execute := flags.Bool("execute", false, "confirm reviewed local commands")
	compact := flags.Bool("compact", false, "return compact diagnostics and local evidence")
	failFast := flags.Bool("fail-fast", false, "skip remaining checks after failure (compact only)")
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
	if *failFast && !*compact {
		return errors.New("--fail-fast requires --compact")
	}
	if *compact {
		return verifyCompact(config, root, time.Duration(*timeout)*time.Second, *failFast)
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

const outputTailLimit = 4000

// The same writer receives both streams. os/exec serializes writes to it.
type checkOutput struct {
	digest stdhash.Hash
	tail   []byte
}

func newCheckOutput() *checkOutput {
	return &checkOutput{digest: sha256.New(), tail: make([]byte, 0, outputTailLimit)}
}

func (output *checkOutput) Write(data []byte) (int, error) {
	size := len(data)
	_, _ = output.digest.Write(data)
	if size >= outputTailLimit {
		output.tail = append(output.tail[:0], data[size-outputTailLimit:]...)
		return size, nil
	}
	overflow := len(output.tail) + size - outputTailLimit
	if overflow > 0 {
		copy(output.tail, output.tail[overflow:])
		output.tail = output.tail[:len(output.tail)-overflow]
	}
	output.tail = append(output.tail, data...)
	return size, nil
}
