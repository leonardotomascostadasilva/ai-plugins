package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestEvidenceCacheRejectsStaleAndAlteredResults(t *testing.T) {
	root := t.TempDir()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	config := CheckConfig{Checks: []Check{{Name: "test", Argv: []string{exe, "-test.run=^TestCheckProcess$", "--", "pass"}}}}
	data, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	spec, plan, checks := filepath.Join(root, "draft"), filepath.Join(root, "plan"), filepath.Join(root, "checks")
	writeFixture(t, spec, "Checks-SHA256: "+hash(data))
	writeFixture(t, plan, `[{"id":"a","scope":"test","criteria":["pass"]}]`)
	writeFixture(t, checks, string(data))
	source := filepath.Join(root, "source")
	writeFixture(t, source, "original")
	call := func(action string, opts Options) {
		t.Helper()
		if _, err := execute(root, "cache", action, opts); err != nil {
			t.Fatal(err)
		}
	}
	call("init", Options{File: spec})
	call("approve", Options{Confirm: true})
	call("plan", Options{File: plan})
	call("claim", Options{})
	call("pass", Options{Task: "a", Evidence: "done"})
	call("candidate", Options{Candidate: "one"})
	call("review", Options{Candidate: "one", Evidence: "reviewed"})
	call("gate", Options{Candidate: "one", File: checks, Confirm: true})
	cached, err := currentEvidence(root, "cache")
	if err != nil || !cached.Advisory || len(cached.Checks) != 1 {
		t.Fatalf("cache miss: %+v %v", cached, err)
	}
	writeFixture(t, source, "changed")
	if _, err := currentEvidence(root, "cache"); err == nil {
		t.Fatal("stale candidate cache accepted")
	}
	writeFixture(t, source, "original")
	writeFixture(t, cached.Evidence, "[]")
	if _, err := currentEvidence(root, "cache"); err == nil {
		t.Fatal("altered evidence accepted")
	}
}
