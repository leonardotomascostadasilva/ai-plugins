package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstallerRejectsConcurrentWriter(t *testing.T) {
	root := t.TempDir()
	release, err := acquireNamedLock(root, ".engineering-install.lock")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if err := installFrom("..", root, "unused"); err == nil {
		t.Fatal("concurrent installer accepted")
	}
	if _, err := os.Stat(filepath.Join(root, ".engineering-install.lock")); err != nil {
		t.Fatal(err)
	}
}

func TestExhaustedTaskBlocksRun(t *testing.T) {
	state := State{Tasks: []Task{{ID: "a", Status: TaskRunning, Attempt: maxRepairAttempts}}}
	if err := recordAttempt(&state, "fail", Options{Task: "a", Attempt: maxRepairAttempts, Evidence: "failure"}); err != nil {
		t.Fatal(err)
	}
	if !state.Blocked || state.Tasks[0].Status != TaskBlocked {
		t.Fatal("exhausted task did not block run")
	}
}
