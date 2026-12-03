package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCandidateFingerprintChanges(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "source.go")
	writeFixture(t, path, "original")
	first, err := fingerprint(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, ".engineering"), 0700); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(root, ".engineering", "state.json"), "updated")
	second, err := fingerprint(root)
	if err != nil || second != first {
		t.Fatalf("runtime metadata changed fingerprint: %v", err)
	}
	writeFixture(t, path, "modified")
	third, err := fingerprint(root)
	if err != nil || third == first {
		t.Fatalf("source change not detected: %v", err)
	}
	newFile := filepath.Join(root, "new.go")
	writeFixture(t, newFile, "new")
	fourth, err := fingerprint(root)
	if err != nil || fourth == third {
		t.Fatalf("new file not detected: %v", err)
	}
	if err := os.Remove(newFile); err != nil {
		t.Fatal(err)
	}
	last, err := fingerprint(root)
	if err != nil || last != third {
		t.Fatalf("file removal not detected: %v", err)
	}
}

func TestStaleCandidateBlocksDelivery(t *testing.T) {
	root := t.TempDir()
	spec := filepath.Join(root, "spec.md")
	plan := filepath.Join(root, "plan.json")
	source := filepath.Join(root, "source.go")
	writeFixture(t, spec, "Fix source")
	writeFixture(t, plan, `[{"id":"fix","scope":"source","criteria":["test"]}]`)
	writeFixture(t, source, "original")

	call := func(action string, options Options) RunStatus {
		t.Helper()
		result, err := execute(root, "test", action, options)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	call("init", Options{File: spec})
	call("approve", Options{Confirm: true})
	call("plan", Options{File: plan})
	call("claim", Options{})
	call("pass", Options{Task: "fix", Evidence: "test"})
	call("candidate", Options{Candidate: "diff"})
	call("review", Options{Candidate: "diff", Evidence: "review"})
	result := call("verification", Options{Candidate: "diff", Evidence: "test"})
	if !result.ReadyForReview || !result.CandidateCurrent {
		t.Fatal("expected current verified candidate")
	}
	writeFixture(t, source, "changed")
	result = call("status", Options{})
	if result.ReadyForReview || result.CandidateCurrent {
		t.Fatal("stale candidate accepted")
	}
	if _, err := execute(root, "test", "verification", Options{Candidate: "diff", Evidence: "stale"}); err == nil {
		t.Fatal("stale verification accepted")
	}
	call("candidate", Options{Candidate: "diff2"})
	result = call("status", Options{})
	if result.ReadyForReview || result.Review != nil || result.Verification != nil {
		t.Fatal("new candidate retained stale evidence")
	}
}
