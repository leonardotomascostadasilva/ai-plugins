package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func autopilotFixture(t *testing.T, mode string, limit int64) (string, []byte) {
	t.Helper()
	root := t.TempDir()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(root, "regression.txt"), "original")
	check := func(name string) CheckConfig {
		return CheckConfig{Checks: []Check{{Name: name, Argv: []string{exe, "-test.run=^TestCheckProcess$", "--", mode}}}}
	}
	config := autopilotConfig{
		Provider: "codex", Model: "test-model", TimeoutSeconds: 30, TokenBudget: limit,
		Plan: []Task{
			{ID: "a", Scope: "first", Criteria: []string{"test"}},
			{ID: "b", Scope: "second", Criteria: []string{"test"}, Depends: []string{"a"}},
		},
		Checks:    map[string]CheckConfig{"a": check("first"), "b": check("second")},
		Protected: []string{"regression.txt"},
	}
	data, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := json.Marshal(config.Plan)
	if err != nil {
		t.Fatal(err)
	}
	specPath, planPath := filepath.Join(root, "draft.md"), filepath.Join(root, "plan.json")
	writeFixture(t, specPath, "Approved tasks\nAutopilot-SHA256: "+hash(data))
	writeFixture(t, planPath, string(plan))
	for _, step := range []struct {
		action string
		opts   Options
	}{
		{"init", Options{File: specPath}},
		{"approve", Options{Confirm: true}},
		{"plan", Options{File: planPath}},
	} {
		if _, err := execute(root, "test", step.action, step.opts); err != nil {
			t.Fatalf("%s: %v", step.action, err)
		}
	}
	return root, data
}

func TestAutopilotDependencies(t *testing.T) {
	root, data := autopilotFixture(t, "pass", 100)
	var calls []string
	input, output := int64(10), int64(5)
	runner := func(_ context.Context, request providerRequest) (providerResult, error) {
		calls = append(calls, request.Prompt)
		return providerResult{Usage: providerUsage{Input: &input, Output: &output}}, nil
	}
	status, err := runApprovedAutopilot(context.Background(), root, "test", data, runner)
	if err != nil || len(calls) != 2 || status.ReadyForReview {
		t.Fatalf("unexpected completion: %v %+v %d", err, status, len(calls))
	}
	if !strings.Contains(calls[0], "\"id\":\"a\"") || !strings.Contains(calls[1], "\"id\":\"b\"") {
		t.Fatal("tasks executed out of dependency order")
	}
	for _, task := range status.Tasks {
		if task.Status != TaskPassed || !nonempty(task.Evidence) {
			t.Fatal("missing successful task evidence")
		}
	}
	dir, err := location(root, "test")
	if err != nil {
		t.Fatal(err)
	}
	var journal autopilotJournal
	if err := readJSON(filepath.Join(dir, "autopilot.json"), &journal); err != nil || journal.Spent != 30 || journal.Uncertain {
		t.Fatalf("journal=%+v error=%v", journal, err)
	}
	if _, err := runApprovedAutopilot(context.Background(), root, "test", data, runner); err != nil || len(calls) != 2 {
		t.Fatal("completed work rerun")
	}
}

func TestAutopilotBudgetPersists(t *testing.T) {
	root, data := autopilotFixture(t, "pass", 15)
	calls := 0
	input, output := int64(10), int64(5)
	runner := func(context.Context, providerRequest) (providerResult, error) {
		calls++
		return providerResult{Usage: providerUsage{Input: &input, Output: &output}}, nil
	}
	for i := 0; i < 2; i++ {
		status, err := runApprovedAutopilot(context.Background(), root, "test", data, runner)
		if err == nil || status.Tasks[0].Status != TaskPassed || status.Tasks[1].Status != TaskPending || calls != 1 {
			t.Fatalf("budget bypass: %+v %v %d", status, err, calls)
		}
	}
}

func TestAutopilotUnknownUsageBlocksResume(t *testing.T) {
	root, data := autopilotFixture(t, "pass", 100)
	calls := 0
	runner := func(context.Context, providerRequest) (providerResult, error) {
		calls++
		return providerResult{}, nil
	}
	for i := 0; i < 2; i++ {
		if _, err := runApprovedAutopilot(context.Background(), root, "test", data, runner); err == nil || calls != 1 {
			t.Fatalf("unknown usage did not block: %v %d", err, calls)
		}
	}
}

func TestAutopilotRepairLimit(t *testing.T) {
	root, data := autopilotFixture(t, "fail", 100)
	calls := 0
	input, output := int64(10), int64(5)
	runner := func(context.Context, providerRequest) (providerResult, error) {
		calls++
		return providerResult{Usage: providerUsage{Input: &input, Output: &output}}, nil
	}
	status, err := runApprovedAutopilot(context.Background(), root, "test", data, runner)
	if err == nil || !status.Blocked || status.Tasks[0].Status != TaskBlocked || status.Tasks[1].Status != TaskPending || calls != maxRepairAttempts+1 {
		t.Fatalf("repair limit bypass: %+v %v %d", status, err, calls)
	}
}

func TestAutopilotRejectsChangedConfig(t *testing.T) {
	root, data := autopilotFixture(t, "pass", 100)
	runner := func(context.Context, providerRequest) (providerResult, error) {
		t.Fatal("provider called without current config approval")
		return providerResult{}, nil
	}
	if _, err := runApprovedAutopilot(context.Background(), root, "test", append(data, ' '), runner); err == nil {
		t.Fatal("unapproved config accepted")
	}
}
