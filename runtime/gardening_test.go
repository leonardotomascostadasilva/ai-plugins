package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestGardenRecurrence(t *testing.T) {
	ledger := make(map[string]gardenObservation)
	observeGarden(ledger, "architecture/domain", "a", false)
	observeGarden(ledger, "architecture/domain", "a", true)
	observeGarden(ledger, "architecture/domain", "b", true)
	if len(ledger) != 1 || ledger["architecture/domain"].Count != 2 || !ledger["architecture/domain"].Passed {
		t.Fatalf("unexpected ledger: %+v", ledger)
	}
	path := filepath.Join(t.TempDir(), "ledger.json")
	if err := save(path, ledger); err != nil {
		t.Fatal(err)
	}
	ledger = nil
	if err := gardenRead(path, &ledger); err != nil {
		t.Fatal(err)
	}
	observeGarden(ledger, "architecture/domain", "a", false)
	entry := ledger["architecture/domain"]
	if entry.Count != 2 || entry.Snapshot != "a" || entry.Passed {
		t.Fatalf("revisiting a persisted snapshot must update status without counting it again: %+v", entry)
	}
}

func TestGardenLegacyLedger(t *testing.T) {
	ledger := map[string]gardenObservation{
		"rule": {Key: "rule", Snapshot: "known", Count: 3, Passed: true},
	}
	observeGarden(ledger, "rule", "new", true)
	observeGarden(ledger, "rule", "known", false)
	if entry := ledger["rule"]; entry.Count != 4 || entry.Passed {
		t.Fatalf("legacy count or known snapshot lost: %+v", entry)
	}
}

func TestGardenPair(t *testing.T) {
	rule := gardenRule{Key: "rule", NegativeExit: 3, Negative: Check{Name: "bad", Argv: []string{"tool", "bad"}}, Positive: Check{Name: "good", Argv: []string{"tool", "good"}}}
	if err := validateGarden(gardenConfig{Rules: []gardenRule{rule}}); err != nil {
		t.Fatal(err)
	}
	if err := validateGarden(gardenConfig{Rules: []gardenRule{rule, rule}}); err == nil {
		t.Fatal("duplicate accepted")
	}
	bad, good := 3, 0
	negative := CheckResult{Status: "FAIL", ExitCode: &bad}
	positive := CheckResult{Status: "PASS", ExitCode: &good}
	if !gardenPairPassed(rule, negative, positive) || gardenPairPassed(rule, positive, positive) || gardenPairPassed(rule, negative, negative) {
		t.Fatal("invalid pair handling")
	}
	negative.Status = "BLOCKED"
	if gardenPairPassed(rule, negative, positive) {
		t.Fatal("blocked fixture accepted")
	}
}

func TestGardenEvidence(t *testing.T) {
	run := t.TempDir()
	spec := []byte("Gardening-SHA256: " + hash([]byte("policy")))
	status := RunStatus{State: State{CandidateFingerprint: "snapshot"}, CandidateCurrent: true}
	if err := requireGarden(run, spec, status); err == nil {
		t.Fatal("missing evidence accepted")
	}
	if err := save(filepath.Join(run, "garden-evidence.json"), gardenEvidence{Approval: hash(spec), Candidate: "snapshot", Policy: hash([]byte("policy"))}); err != nil {
		t.Fatal(err)
	}
	if err := requireGarden(run, spec, status); err != nil {
		t.Fatal(err)
	}
	status.CandidateFingerprint = "different"
	if err := requireGarden(run, spec, status); err == nil {
		t.Fatal("stale evidence accepted")
	}
	if err := os.Remove(filepath.Join(run, "garden-evidence.json")); err != nil {
		t.Fatal(err)
	}
	if err := requireGarden(run, []byte("legacy"), status); err != nil {
		t.Fatal(err)
	}
}

func TestGardenCommandLifecycle(t *testing.T) {
	root, _ := testGitRepository(t)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"pass", "fail"} {
		t.Run(mode, func(t *testing.T) {
			config := gardenConfig{Rules: []gardenRule{{
				Key:          "fixture/" + mode,
				Negative:     Check{Name: "negative", Argv: []string{exe, "-test.run=^TestCheckProcess$", "--", "fail"}},
				NegativeExit: 3,
				Positive:     Check{Name: "positive", Argv: []string{exe, "-test.run=^TestCheckProcess$", "--", mode}},
			}}}
			if mode == "fail" {
				config.Rules[0].Negative.Argv = []string{exe, "-test.run=^TestCheckProcess$", "--", "pass"}
			}
			data, err := json.Marshal(config)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			spec, plan, policy := filepath.Join(dir, "spec"), filepath.Join(dir, "plan"), filepath.Join(dir, "garden.json")
			writeFixture(t, spec, "Gardening-SHA256: "+hash(data))
			writeFixture(t, plan, `[{"id":"a","scope":"fixture","criteria":["check"]}]`)
			writeFixture(t, policy, string(data))
			call := func(action string, opts Options) RunStatus {
				t.Helper()
				status, err := execute(root, mode, action, opts)
				if err != nil {
					t.Fatal(err)
				}
				return status
			}
			call("init", Options{File: spec})
			call("approve", Options{Confirm: true})
			call("plan", Options{File: plan})
			call("claim", Options{})
			call("pass", Options{Task: "a", Evidence: "fixture"})
			call("candidate", Options{Candidate: "one"})
			status := call("review", Options{Candidate: "one", Evidence: "reviewed"})
			err = gardenCommand([]string{root, mode, policy, "--execute"})
			run, locErr := location(root, mode)
			if locErr != nil {
				t.Fatal(locErr)
			}
			specBytes, readErr := os.ReadFile(spec)
			if readErr != nil {
				t.Fatal(readErr)
			}
			gateErr := requireGarden(run, specBytes, status)
			if mode == "pass" {
				if err != nil || gateErr != nil {
					t.Fatalf("valid fixture rejected: %v %v", err, gateErr)
				}
				writeFixture(t, filepath.Join(root, "source.txt"), "changed")
				status = call("status", Options{})
				if requireGarden(run, specBytes, status) == nil {
					t.Fatal("stale fixture evidence accepted")
				}
			} else if err == nil || gateErr == nil {
				t.Fatal("failed positive fixture accepted")
			}
		})
	}
}
