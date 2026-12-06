package main

import (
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
