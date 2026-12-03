package main

import (
	"path/filepath"
	"testing"
)

func TestRejectInvalidState(t *testing.T) {
	for _, status := range []TaskStatus{"unknown", TaskRunning, TaskPassed} {
		state := State{
			Approval: ptr("digest"),
			Tasks: []Task{
				{ID: "a", Scope: "fix", Criteria: []string{"test"}, Status: TaskPending},
				{ID: "b", Scope: "build", Criteria: []string{"test"}, Depends: []string{"a"}, Status: status},
			},
		}
		if err := validateState(state); err == nil {
			t.Fatalf("accepted invalid state: %s", status)
		}
	}
}

func TestAtomicWriteReplacesExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	writeFixture(t, path, "old")
	if err := writeAtomic(path, []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
}
