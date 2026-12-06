package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestEvalIndependentEvidence(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, check string
		change      bool
		fail        bool
		ok          bool
	}{
		{"passing", "pass", false, false, true},
		{"agent false success", "fail", false, false, false},
		{"changed test", "pass", true, false, false},
		{"provider failure", "pass", false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			file := filepath.Join(root, "regression.txt")
			if err := os.WriteFile(file, []byte("original"), 0600); err != nil {
				t.Fatal(err)
			}
			config := evalConfig{Scenario: "counter", Variant: "baseline", Provider: "codex", Model: "test-model", Prompt: "fix", TimeoutSeconds: 15, Protected: []string{"regression.txt"}, Checks: CheckConfig{Checks: []Check{{Name: "regression", Argv: []string{exe, "-test.run=^TestCheckProcess$", "--", tc.check}}}}}
			runner := func(_ context.Context, request providerRequest) (providerResult, error) {
				if tc.change {
					if err := os.WriteFile(filepath.Join(request.Root, "regression.txt"), []byte("weakened"), 0600); err != nil {
						return providerResult{}, err
					}
				}
				if tc.fail {
					return providerResult{}, errors.New("provider unavailable")
				}
				return providerResult{}, nil
			}
			result, err := evaluate(context.Background(), root, config, runner)
			if (err == nil) != tc.ok || result.Accepted != tc.ok {
				t.Fatalf("result=%+v err=%v", result, err)
			}
		})
	}
}

func TestEvalProtectedTraversal(t *testing.T) {
	if _, err := protectedDigests(t.TempDir(), []string{"../outside"}); err == nil {
		t.Fatal("escaped workspace")
	}
}
