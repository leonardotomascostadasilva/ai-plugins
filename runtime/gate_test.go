package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestApprovedGateRejectsManualAndChangedChecks(t *testing.T) {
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
	call := func(action string, opts Options) RunStatus {
		t.Helper()
		result, err := execute(root, "gate", action, opts)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	call("init", Options{File: spec})
	call("approve", Options{Confirm: true})
	call("plan", Options{File: plan})
	call("claim", Options{})
	call("pass", Options{Task: "a", Evidence: "done"})
	call("candidate", Options{Candidate: "one"})
	call("review", Options{Candidate: "one", Evidence: "reviewed"})
	if _, err := execute(root, "gate", "verification", Options{Candidate: "one", Evidence: "claimed"}); err == nil {
		t.Fatal("manual verification bypassed policy")
	}
	if !call("gate", Options{Candidate: "one", File: checks, Confirm: true}).ReadyForReview {
		t.Fatal("gate did not record readiness")
	}
	writeFixture(t, checks, "{}")
	if _, err := execute(root, "gate", "gate", Options{Candidate: "one", File: checks, Confirm: true}); err == nil {
		t.Fatal("changed checks accepted")
	}
}

func TestGitFingerprintIgnoresBuildOutputs(t *testing.T) {
	root := t.TempDir()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	if output, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("%s: %v", output, err)
	}
	writeFixture(t, filepath.Join(root, ".gitignore"), "out/\n")
	writeFixture(t, filepath.Join(root, "source.go"), "source")
	first, err := fingerprint(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "out"), 0700); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(root, "out", "build"), "generated")
	second, err := fingerprint(root)
	if err != nil || first != second {
		t.Fatalf("ignored output changed fingerprint: %v", err)
	}
	writeFixture(t, filepath.Join(root, "source.go"), "changed")
	third, err := fingerprint(root)
	if err != nil || third == second {
		t.Fatal("source change missed")
	}
}
