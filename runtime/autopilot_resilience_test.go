package main

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestAutopilotInterruptedAttempt(t *testing.T) {
	root, data := autopilotFixture(t, "pass", 100)
	if _, err := execute(root, "test", "claim", Options{}); err != nil {
		t.Fatal(err)
	}
	runner := func(context.Context, providerRequest) (providerResult, error) {
		t.Fatal("interrupted attempt was replayed without recovery")
		return providerResult{}, nil
	}
	if _, err := runApprovedAutopilot(context.Background(), root, "test", data, runner); err == nil {
		t.Fatal("unfinished attempt accepted")
	}
}

func TestAutopilotProtectsOriginalRegression(t *testing.T) {
	root, data := autopilotFixture(t, "pass", 100)
	input, output := int64(10), int64(5)
	calls := 0
	runner := func(_ context.Context, request providerRequest) (providerResult, error) {
		calls++
		writeFixture(t, filepath.Join(request.Root, "regression.txt"), "weakened")
		return providerResult{Usage: providerUsage{Input: &input, Output: &output}}, nil
	}
	status, err := runApprovedAutopilot(context.Background(), root, "test", data, runner)
	if err == nil || status.Tasks[0].Status == TaskPassed || calls != 1 {
		t.Fatalf("changed regression accepted: %+v %v %d", status, err, calls)
	}
	if _, err := runApprovedAutopilot(context.Background(), root, "test", data, runner); err == nil || calls != 1 {
		t.Fatal("changed regression was silently accepted on resume")
	}
}

func TestAutopilotProviderFailurePersistsUncertainty(t *testing.T) {
	root, data := autopilotFixture(t, "pass", 100)
	calls := 0
	runner := func(context.Context, providerRequest) (providerResult, error) {
		calls++
		return providerResult{}, errors.New("provider disconnected")
	}
	if _, err := runApprovedAutopilot(context.Background(), root, "test", data, runner); err == nil {
		t.Fatal("provider failure accepted")
	}
	dir, err := location(root, "test")
	if err != nil {
		t.Fatal(err)
	}
	var journal autopilotJournal
	if err := readJSON(filepath.Join(dir, "autopilot.json"), &journal); err != nil || !journal.Uncertain {
		t.Fatalf("uncertainty was lost: %+v %v", journal, err)
	}
	var evidence evalResult
	if err := readJSON(filepath.Join(dir, "autopilot-a-0.json"), &evidence); err != nil || evidence.Accepted || evidence.Tokens != nil {
		t.Fatalf("incorrect failure evidence: %+v %v", evidence, err)
	}
	if _, err := runApprovedAutopilot(context.Background(), root, "test", data, runner); err == nil || calls != 1 {
		t.Fatal("provider failure was silently replayed")
	}
}

func TestAutopilotCancellationBeforeClaim(t *testing.T) {
	root, data := autopilotFixture(t, "pass", 100)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	runner := func(context.Context, providerRequest) (providerResult, error) {
		t.Fatal("provider started after cancellation")
		return providerResult{}, nil
	}
	status, err := runApprovedAutopilot(ctx, root, "test", data, runner)
	if !errors.Is(err, context.Canceled) || status.Tasks[0].Status != TaskPending {
		t.Fatalf("cancellation not respected: %+v %v", status, err)
	}
}

func TestAutopilotBudgetOverrunBlocksDelivery(t *testing.T) {
	root, data := autopilotFixture(t, "pass", 10)
	input, output := int64(10), int64(5)
	calls := 0
	runner := func(context.Context, providerRequest) (providerResult, error) {
		calls++
		return providerResult{Usage: providerUsage{Input: &input, Output: &output}}, nil
	}
	status, err := runApprovedAutopilot(context.Background(), root, "test", data, runner)
	if err == nil || status.Tasks[0].Status == TaskPassed || status.ReadyForReview {
		t.Fatalf("over-budget task accepted: %+v %v", status, err)
	}
	dir, err := location(root, "test")
	if err != nil {
		t.Fatal(err)
	}
	var journal autopilotJournal
	if err := readJSON(filepath.Join(dir, "autopilot.json"), &journal); err != nil || journal.Spent != 15 {
		t.Fatalf("actual consumption not recorded: %+v %v", journal, err)
	}
	if _, err := runApprovedAutopilot(context.Background(), root, "test", data, runner); err == nil || calls != 1 {
		t.Fatal("budget overrun did not block resume")
	}
}

func TestAutopilotCancellationRecovery(t *testing.T) {
	root, data := autopilotFixture(t, "pass", 100)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	input, output := int64(10), int64(5)
	calls := 0
	runner := func(context.Context, providerRequest) (providerResult, error) {
		calls++
		cancel()
		return providerResult{Usage: providerUsage{Input: &input, Output: &output}}, nil
	}
	if _, err := runApprovedAutopilot(ctx, root, "test", data, runner); err == nil {
		t.Fatal("cancelled task accepted")
	}
	status, err := execute(root, "test", "status", Options{})
	if err != nil || status.Tasks[0].Status != TaskRunning || calls != 1 {
		t.Fatalf("interrupted state lost: %+v %v", status, err)
	}
	if _, err := execute(root, "test", "recover", Options{Task: "a", Attempt: 0, Confirm: true, Evidence: "fixture worker returned; cancellation observed"}); err != nil {
		t.Fatal(err)
	}
	status, err = runApprovedAutopilot(context.Background(), root, "test", data, func(context.Context, providerRequest) (providerResult, error) {
		calls++
		return providerResult{Usage: providerUsage{Input: &input, Output: &output}}, nil
	})
	if err != nil || calls != 3 || status.Tasks[0].Attempt != 1 || status.Tasks[1].Status != TaskPassed {
		t.Fatalf("recovery failed: %+v %v calls=%d", status, err, calls)
	}
	dir, err := location(root, "test")
	if err != nil {
		t.Fatal(err)
	}
	var journal autopilotJournal
	if err := readJSON(filepath.Join(dir, "autopilot.json"), &journal); err != nil || journal.Spent != 45 || journal.Uncertain {
		t.Fatalf("recovery lost usage: %+v %v", journal, err)
	}
}
