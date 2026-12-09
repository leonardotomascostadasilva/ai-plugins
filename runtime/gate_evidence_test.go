package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifiedGateResults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gate.json")
	legacy := []byte("approved work")
	strict := []byte("Checks-SHA256: " + strings.Repeat("a", 64))
	zero := 0
	data, err := json.Marshal([]CheckResult{{Name: "test", Status: "PASS", ExitCode: &zero, OutputHash: "digest"}})
	if err != nil {
		t.Fatal(err)
	}
	status := RunStatus{State: State{Approval: ptr(hash(legacy)), Verification: ptr("gate:" + hash(data))}, ReadyForReview: true}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := verifiedGateResults(path, legacy, status); err == nil {
		t.Fatal("legacy verification accepted as strict gate")
	}
	status.Approval = ptr(hash(strict))
	if _, err := verifiedGateResults(path, strict, status); err != nil {
		t.Fatal(err)
	}
	if _, err := verifiedGateResults(path, append(strict, '\n'), status); err == nil {
		t.Fatal("changed approved spec accepted")
	}
	if err := os.WriteFile(path, []byte("[]"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := verifiedGateResults(path, strict, status); err == nil {
		t.Fatal("altered evidence accepted")
	}
}
