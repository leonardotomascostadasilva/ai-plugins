package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCompactEvidenceAndFailFast(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	config := CheckConfig{Checks: []Check{
		{Name: "pass", Argv: []string{executable, "-test.run=^TestCheckProcess$", "--", "pass"}},
		{Name: "fail", Argv: []string{executable, "-test.run=^TestCheckProcess$", "--", "fail"}},
		{Name: "skip", Argv: []string{executable, "-test.run=^TestCheckProcess$", "--", "pass"}},
	}}
	var stdout bytes.Buffer
	if err := verifyCompactTo(config, t.TempDir(), 10*time.Second, true, &stdout); err == nil {
		t.Fatal("failed verification accepted")
	}
	var report compactReport
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(report.Evidence)
	if len(report.Checks) != 3 || report.Checks[0].Status != "PASS" || report.Checks[1].Status != "FAIL" || report.Checks[2].Status != "SKIPPED" {
		t.Fatalf("unexpected report: %+v", report)
	}
	var results []CheckResult
	data, err := os.ReadFile(filepath.Join(report.Evidence, "results.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &results); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		data, err := os.ReadFile(filepath.Join(report.Evidence, report.Checks[i].Log))
		if err != nil {
			t.Fatal(err)
		}
		if hash(data) != results[i].OutputHash {
			t.Fatal("evidence hash mismatch")
		}
	}
}
