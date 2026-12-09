package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"reflect"
	"strings"
	"time"
)

type autopilotConfig struct {
	Provider       string                 `json:"provider"`
	Model          string                 `json:"model"`
	TimeoutSeconds int                    `json:"timeout_seconds"`
	TokenBudget    int64                  `json:"token_budget"`
	Plan           []Task                 `json:"plan"`
	Checks         map[string]CheckConfig `json:"task_checks"`
	Protected      []string               `json:"protected_paths"`
}

type autopilotJournal struct {
	Spec      string            `json:"spec_sha256"`
	Config    string            `json:"config_sha256"`
	Spent     int64             `json:"observed_tokens"`
	Uncertain bool              `json:"uncertain_usage"`
	Protected map[string]string `json:"protected_digests"`
}

func approvedAutopilotHash(spec string) (string, error) {
	var digest string
	for _, line := range strings.Split(spec, "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "Autopilot-SHA256:"); ok {
			value = strings.TrimSpace(value)
			if digest != "" || !checksHashPattern.MatchString(value) {
				return "", errors.New("invalid or duplicate Autopilot-SHA256")
			}
			digest = value
		}
	}
	if digest == "" {
		return "", errors.New("approved Autopilot-SHA256 required")
	}
	return digest, nil
}

func sameApprovedPlan(want, got []Task) bool {
	a := append([]Task(nil), want...)
	b := append([]Task(nil), got...)
	return validatePlan(a) == nil && validatePlan(b) == nil && reflect.DeepEqual(a, b)
}

func validateAutopilot(root string, config autopilotConfig) error {
	if config.TokenBudget <= 0 || config.TokenBudget > 1_000_000_000_000 || config.TimeoutSeconds < 1 || config.TimeoutSeconds > 3600 {
		return errors.New("positive token budget and timeout required")
	}
	if _, _, err := providerArgs(providerRequest{Provider: config.Provider, Model: config.Model, Root: root, Prompt: "approved task", Timeout: time.Duration(config.TimeoutSeconds) * time.Second}); err != nil {
		return err
	}
	plan := append([]Task(nil), config.Plan...)
	if err := validatePlan(plan); err != nil {
		return err
	}
	if len(config.Checks) != len(plan) {
		return errors.New("independent checks required for exactly the approved tasks")
	}
	for _, task := range plan {
		if err := validateChecks(config.Checks[task.ID]); err != nil {
			return fmt.Errorf("task %s: %w", task.ID, err)
		}
	}
	return nil
}

func loadAutopilotJournal(path, specDigest, configDigest string, protected map[string]string) (autopilotJournal, error) {
	var journal autopilotJournal
	err := readJSON(path, &journal)
	if os.IsNotExist(err) {
		journal = autopilotJournal{Spec: specDigest, Config: configDigest, Protected: protected}
		return journal, save(path, journal)
	}
	if err != nil {
		return journal, err
	}
	if journal.Spec != specDigest || journal.Config != configDigest || journal.Spent < 0 || journal.Uncertain || !reflect.DeepEqual(journal.Protected, protected) {
		return journal, errors.New("autopilot journal changed, protected files changed, or usage uncertain; inspect evidence before starting a new approved run")
	}
	return journal, nil
}

func activeAutopilotTask(status RunStatus) (Task, error) {
	for _, task := range status.Tasks {
		if task.Status == TaskRunning {
			return task, nil
		}
	}
	return Task{}, errors.New("no active task")
}

func runApprovedAutopilot(parent context.Context, root, name string, data []byte, runner providerRunner) (RunStatus, error) {
	var status RunStatus
	if len(data) > 1<<20 {
		return status, errors.New("autopilot configuration too large")
	}
	var config autopilotConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return status, err
	}
	if err := validateAutopilot(root, config); err != nil {
		return status, err
	}
	run, err := location(root, name)
	if err != nil {
		return status, err
	}
	release, err := acquireLock(run)
	if err != nil {
		return status, err
	}
	defer release()
	releaseWriter, err := acquireNamedLock(filepath.Dir(filepath.Dir(run)), "writer.lock")
	if err != nil {
		return status, err
	}
	defer releaseWriter()
	status, err = executeLocked(root, run, "status", Options{})
	if err != nil {
		return status, err
	}
	spec, err := os.ReadFile(filepath.Join(run, "spec.md"))
	if err != nil {
		return status, err
	}
	specDigest, configDigest := hash(spec), hash(data)
	approved, err := approvedAutopilotHash(string(spec))
	if err != nil || approved != configDigest || !status.ApprovalCurrent || !equals(status.Approval, specDigest) || status.Blocked || !sameApprovedPlan(config.Plan, status.Tasks) {
		return status, errors.New("current approval, exact approved configuration and matching plan required")
	}
	protected, err := protectedDigests(root, config.Protected)
	if err != nil {
		return status, err
	}
	journalPath := filepath.Join(run, "autopilot.json")
	journal, err := loadAutopilotJournal(journalPath, specDigest, configDigest, protected)
	if err != nil {
		return status, err
	}
	ctx, cancel := context.WithTimeout(parent, time.Duration(config.TimeoutSeconds)*time.Second)
	defer cancel()

	for {
		if status.Blocked {
			return status, errors.New("task repair limit exhausted")
		}
		if _, err := activeAutopilotTask(status); err == nil {
			return status, errors.New("unfinished attempt: verify worker stopped and recover explicitly")
		}
		allPassed := true
		for _, task := range status.Tasks {
			allPassed = allPassed && task.Status == TaskPassed
		}
		if !sameProtected(root, config.Protected, journal.Protected) {
			return status, errors.New("protected files changed")
		}
		if allPassed {
			return status, nil
		}
		if ctx.Err() != nil {
			return status, ctx.Err()
		}
		if journal.Spent >= config.TokenBudget {
			return status, errors.New("autopilot token budget exhausted")
		}
		status, err = executeLocked(root, run, "claim", Options{})
		if err != nil {
			return status, err
		}
		task, err := activeAutopilotTask(status)
		if err != nil {
			return status, err
		}
		taskCtx, err := selectedTaskContext(root, name, task.ID)
		if err != nil {
			return status, err
		}
		contextJSON, err := json.Marshal(taskCtx)
		if err != nil {
			return status, err
		}
		prompt := "Implement only this approved task. Read the approved spec at the supplied path and any referenced failure evidence. Preserve regression files. Do not edit runtime state, commit, push, publish or merge. Independent checks are run by the scheduler. Task context: " + string(contextJSON)
		journal.Uncertain = true
		if err := save(journalPath, journal); err != nil {
			return status, err
		}
		result, evalErr := evaluate(ctx, root, evalConfig{
			Scenario: task.ID, Variant: "autopilot", Provider: config.Provider, Model: config.Model,
			Prompt: prompt, TimeoutSeconds: config.TimeoutSeconds, MaxAttempts: 1,
			TokenBudget: config.TokenBudget - journal.Spent, Protected: config.Protected, Checks: config.Checks[task.ID],
		}, runner)
		evidenceFile := fmt.Sprintf("autopilot-%s-%d.json", task.ID, task.Attempt)
		if err := save(filepath.Join(run, evidenceFile), result); err != nil {
			return status, err
		}
		journal.Uncertain = len(result.Attempts) != 0 && result.Tokens == nil
		if result.Tokens != nil {
			journal.Spent += *result.Tokens
		}
		if err := save(journalPath, journal); err != nil {
			return status, err
		}
		if journal.Uncertain || journal.Spent > config.TokenBudget || !sameProtected(root, config.Protected, journal.Protected) || ctx.Err() != nil {
			return status, errors.New("autopilot blocked; inspect attempt evidence before recovery")
		}
		current, err := executeLocked(root, run, "status", Options{})
		if err != nil {
			return status, err
		}
		active, err := activeAutopilotTask(current)
		if err != nil || !current.ApprovalCurrent || !equals(current.Approval, specDigest) || !sameApprovedPlan(config.Plan, current.Tasks) || active.ID != task.ID || active.Attempt != task.Attempt {
			return current, errors.New("approved state changed during execution")
		}
		action := "pass"
		if evalErr != nil || !result.Accepted {
			if !result.Retryable {
				return current, fmt.Errorf("nonretryable attempt; inspect %s: %v", evidenceFile, evalErr)
			}
			action = "fail"
		}
		evidence, err := json.Marshal(result)
		if err != nil {
			return status, err
		}
		status, err = executeLocked(root, run, action, Options{Task: task.ID, Attempt: task.Attempt, Evidence: filepath.Join(run, evidenceFile) + " sha256:" + hash(evidence)})
		if err != nil {
			return status, err
		}
	}
}

func autopilotCommand(args []string) error {
	if len(args) < 3 {
		return errors.New("usage: engineering autopilot PROJECT RUN CONFIG --execute")
	}
	flags := flag.NewFlagSet("autopilot", flag.ContinueOnError)
	confirmed := flags.Bool("execute", false, "authorize approved provider execution")
	if err := flags.Parse(args[3:]); err != nil {
		return err
	}
	if !*confirmed || flags.NArg() != 0 {
		return errors.New("explicit --execute required")
	}
	root, err := filepath.Abs(args[0])
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(args[2])
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	status, runErr := runApprovedAutopilot(ctx, root, args[1], data, runProvider)
	if err := json.NewEncoder(os.Stdout).Encode(status); err != nil {
		return err
	}
	return runErr
}
