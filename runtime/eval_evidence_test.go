package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEvalEvidenceCapture(t *testing.T) {
	root, _ := testGitRepository(t)
	out := filepath.Join(t.TempDir(), "evidence")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	config := evalConfig{
		Scenario: "evidence", Variant: "baseline", Provider: "codex", Model: "test-model",
		Prompt: "fixture", TimeoutSeconds: 15, Protected: []string{".gitignore"},
		Checks: CheckConfig{Checks: []Check{{Name: "regression", Argv: []string{exe, "-test.run=^TestCheckProcess$", "--", "pass"}}}},
	}
	runner := func(_ context.Context, request providerRequest) (providerResult, error) {
		if err := request.Capture([]byte("fixture event")); err != nil {
			return providerResult{}, err
		}
		if err := os.WriteFile(filepath.Join(request.Root, "source.txt"), []byte("changed"), 0600); err != nil {
			return providerResult{}, err
		}
		if err := os.WriteFile(filepath.Join(request.Root, "new.txt"), []byte("new"), 0600); err != nil {
			return providerResult{}, err
		}
		return providerResult{}, nil
	}
	result, err := evaluateWithEvidence(context.Background(), root, config, out, runner)
	if err != nil || !result.Accepted {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	for name, want := range map[string]string{
		"provider-01.json": "fixture event",
		"tracked.diff":     "changed",
		"status.z":         "?? new.txt",
		"result.json":      result.Revision,
		"final-head.txt":   result.Revision,
	} {
		data, err := os.ReadFile(filepath.Join(out, name))
		if err != nil || !strings.Contains(string(data), want) {
			t.Fatalf("%s: %q %v", name, data, err)
		}
	}
	if _, err := newEvalEvidenceDir(root, filepath.Join(root, "evidence")); err == nil {
		t.Fatal("accepted internal evidence directory")
	}
	if _, err := newEvalEvidenceDir(root, out); err == nil {
		t.Fatal("accepted existing evidence directory")
	}
	if err := writeEvalEvidence(out, "provider-01.json", []byte("overwrite")); err == nil {
		t.Fatal("overwrote evidence")
	}
}
