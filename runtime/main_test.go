package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestWorkflow(t *testing.T) {
	root := t.TempDir()
	spec := filepath.Join(root, "draft.md")
	planFile := filepath.Join(root, "plan.json")
	writeFixture(t, spec, "Fix increment")
	writeFixture(t, planFile, `[
		{"id":"a","scope":"fix","criteria":["test"]},
		{"id":"b","scope":"integration","criteria":["build"],"depends_on":["a"]}
	]`)

	call := func(action string, options Options, wantSuccess bool) RunStatus {
		t.Helper()
		result, err := execute(root, "counter", action, options)
		if (err == nil) != wantSuccess {
			t.Fatalf("%s: success=%t, want %t, error=%v", action, err == nil, wantSuccess, err)
		}
		return result
	}

	call("init", Options{File: spec}, true)
	call("plan", Options{File: planFile}, false)
	call("approve", Options{}, false)
	call("approve", Options{Confirm: true}, true)
	call("plan", Options{File: planFile}, true)

	call("claim", Options{}, true)
	call("claim", Options{}, false)
	call("pass", Options{Task: "a", Attempt: 1, Evidence: "stale"}, false)
	call("pass", Options{Task: "a", Evidence: "test"}, true)
	call("claim", Options{}, true)
	call("pass", Options{Task: "b", Evidence: "build"}, true)

	call("candidate", Options{}, false)
	call("candidate", Options{Candidate: "diff1"}, true)
	call("verification", Options{Candidate: "diff1", Evidence: "test"}, false)
	call("review", Options{Candidate: "diff1", Evidence: "review"}, true)
	call("verification", Options{Candidate: "diff2", Evidence: "test"}, false)

	result := call("verification", Options{Candidate: "diff1", Evidence: "test"}, true)
	if !result.ReadyForReview {
		t.Fatal("verified candidate must be ready for review")
	}

	call("repair", Options{Task: "a", Candidate: "diff1", Evidence: "failure"}, true)
	call("verification", Options{Candidate: "diff1", Evidence: "stale"}, false)

	result = call("claim", Options{}, true)
	if result.Tasks[0].Attempt != 1 || result.Tasks[0].Status != "running" || result.Tasks[1].Status != "pending" {
		t.Fatalf("repair did not reopen dependencies: %+v", result.Tasks)
	}

	call("recover", Options{Task: "a", Attempt: 1, Evidence: "worker stopped"}, true)
	call("claim", Options{}, true)
	call("fail", Options{Task: "a", Attempt: 2, Evidence: "failure"}, true)
	call("claim", Options{}, false)
}

func TestLegacyAndChangedSpec(t *testing.T) {
	root := t.TempDir()
	run, err := location(root, "legacy")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(run, 0700); err != nil {
		t.Fatal(err)
	}

	spec := "original"
	writeFixture(t, filepath.Join(run, "spec.md"), spec)
	legacy := map[string]any{
		"approval": hash([]byte(spec)),
		"tasks": []map[string]any{
			{
				"id":         "a",
				"scope":      "fix",
				"criteria":   []string{"test"},
				"depends_on": []string{},
				"status":     "running",
				"attempt":    0,
			},
		},
		"candidate":    nil,
		"review":       nil,
		"verification": nil,
	}
	if err := save(filepath.Join(run, "state.json"), legacy); err != nil {
		t.Fatal(err)
	}

	if _, err := execute(root, "legacy", "pass", Options{Task: "a", Evidence: "test"}); err != nil {
		t.Fatal(err)
	}

	writeFixture(t, filepath.Join(run, "spec.md"), "changed")
	if _, err := execute(root, "legacy", "candidate", Options{Candidate: "diff"}); err == nil {
		t.Fatal("stale approval accepted")
	}
}

func TestLockAndInvalidName(t *testing.T) {
	root := t.TempDir()
	if _, err := location(root, "../escape"); err == nil {
		t.Fatal("accepted invalid name")
	}

	spec := filepath.Join(root, "draft")
	writeFixture(t, spec, "spec")
	if _, err := execute(root, "run", "init", Options{File: spec}); err != nil {
		t.Fatal(err)
	}

	dir, err := location(root, "run")
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(dir, ".lock"), "active")

	if _, err := execute(root, "run", "approve", Options{Confirm: true}); err == nil {
		t.Fatal("accepted concurrent mutation")
	}
}
