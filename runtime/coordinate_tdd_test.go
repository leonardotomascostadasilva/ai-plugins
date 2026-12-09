package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTDDCheckProcess(t *testing.T) {
	if os.Getenv("ENGINEERING_TDD_CHECK") != "1" {
		return
	}
	src, err := os.ReadFile("source.txt")
	if err != nil {
		os.Exit(2)
	}
	if string(src) != "correct" {
		fmt.Println("expected behavior missing")
		os.Exit(1)
	}
	os.Exit(0)
}

func TestOrchestrateTDD(t *testing.T) {
	t.Setenv("ENGINEERING_TDD_CHECK", "1")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, scenario := range []struct {
		name, marker string
		writeSource  bool
		wantCalls    int
		blocked      bool
	}{
		{"red then green", "expected behavior missing", false, 2, false},
		{"wrong red", "another failure", false, 1, false},
		{"production edited before red", "expected behavior missing", true, 1, false},
		{"writer reported scope change", "expected behavior missing", false, 2, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			root, base := testGitRepository(t)
			source := filepath.Join(root, "source.txt")
			writeFixture(t, source, "incorrect")
			config := tddConfig{Task: "fix", TestPaths: []string{"test.txt"}, Cases: []tddCase{{
				Criterion: "CA-01", ExpectedFailure: scenario.marker,
				Check: Check{Name: "regression", Argv: []string{exe, "-test.run=^TestTDDCheckProcess$"}},
			}}}
			data, err := json.Marshal(config)
			if err != nil {
				t.Fatal(err)
			}
			fixtures := t.TempDir()
			draft, plan, checks := filepath.Join(fixtures, "draft.md"), filepath.Join(fixtures, "plan.json"), filepath.Join(fixtures, "checks.json")
			checkData, err := json.Marshal(CheckConfig{Checks: []Check{config.Cases[0].Check}})
			if err != nil {
				t.Fatal(err)
			}
			writeFixture(t, checks, string(checkData))
			planJSON := `[{"id":"fix","scope":"Correct behavior","criteria":["CA-01"]}]`
			writeFixture(t, draft, "Approved card\nReview-Base: "+base+"\nTDD-SHA256: fix "+hash(data)+"\nChecks-SHA256: "+hash(checkData)+"\nPlan-SHA256: "+hash([]byte(planJSON)))
			writeFixture(t, plan, planJSON)
			for _, step := range []struct {
				action string
				opts   Options
			}{{"init", Options{File: draft}}, {"approve", Options{Confirm: true}}} {
				if _, err := execute(root, "card", step.action, step.opts); err != nil {
					t.Fatal(err)
				}
			}
			writeFixture(t, plan, `[{"id":"fix","scope":"Different scope","criteria":["CA-01"]}]`)
			if _, err := execute(root, "card", "plan", Options{File: plan}); err == nil || !strings.Contains(err.Error(), "differs from approved Plan-SHA256") {
				t.Fatalf("changed plan was not rejected: %v", err)
			}
			writeFixture(t, plan, planJSON)
			if _, err := execute(root, "card", "plan", Options{File: plan}); err != nil {
				t.Fatal(err)
			}
			calls := 0
			err = implementTask(context.Background(), root, "card", data, providerRequest{Provider: "claude", Model: "sonnet", Timeout: 10 * time.Second},
				func(_ context.Context, request providerRequest) (providerResult, error) {
					calls++
					if calls == 1 {
						writeFixture(t, filepath.Join(root, "test.txt"), "expected correct")
					}
					if calls == 2 || scenario.writeSource {
						writeFixture(t, source, "correct")
					}
					handoff := "MAESTRO-TDD: READY"
					if scenario.blocked && calls == 2 {
						handoff = "MAESTRO-TDD: BLOCKED\nAdditional scope required"
					}
					return providerResult{Digest: "writer output", Handoff: handoff}, nil
				})
			wantPass := scenario.wantCalls == 2 && !scenario.blocked
			if (err == nil) != wantPass || calls != scenario.wantCalls {
				t.Fatalf("calls=%d, err=%v", calls, err)
			}
			status, err := execute(root, "card", "status", Options{})
			if err != nil || (status.Tasks[0].Status == TaskPassed) != wantPass {
				t.Fatalf("unexpected state: %+v, err=%v", status, err)
			}
			if !wantPass {
				return
			}
			if _, err := execute(root, "card", "candidate", Options{Candidate: "fixed"}); err != nil {
				t.Fatal(err)
			}
			review, err := coordinate(context.Background(), root, "card", "review",
				providerRequest{Provider: "claude", Model: "sonnet", Timeout: time.Second},
				func(_ context.Context, req providerRequest) (providerResult, error) {
					if !req.ReadOnly {
						t.Error("reviewer must be read-only")
					}
					if !strings.Contains(req.Prompt, "defensive security audit") {
						t.Error("reviewer did not receive the defensive audit scope")
					}
					run, err := location(root, "card")
					if err != nil {
						return providerResult{}, err
					}
					path := filepath.Join(run, "review-diff.txt")
					diff, err := os.ReadFile(path)
					if err != nil || !strings.Contains(req.Prompt, path) || !strings.Contains(string(diff), base) ||
						!strings.Contains(string(diff), "+correct") || !strings.Contains(string(diff), "test.txt") {
						t.Errorf("reviewer missing base-bound diff and new files: %s %v", diff, err)
					}
					return providerResult{Handoff: "Reviewed CA-01"}, nil
				})
			if err != nil || !equals(review.Candidate, "fixed") || len(review.Handoffs) != 1 {
				t.Fatalf("invalid independent review: %+v %v", review, err)
			}
			run, err := location(root, "card")
			if err != nil {
				t.Fatal(err)
			}
			report := filepath.Join(run, "agents-review.json")
			if _, err := execute(root, "card", "review", Options{Candidate: "fixed", Evidence: "unbound review"}); err == nil {
				t.Fatal("accepted free-form review for an approved plan")
			}
			if _, err := execute(root, "card", "review", Options{Candidate: "stale", File: report}); err == nil {
				t.Fatal("accepted a review for a different candidate")
			}
			diffPath := filepath.Join(run, "review-diff.txt")
			diff, err := os.ReadFile(diffPath)
			if err != nil {
				t.Fatal(err)
			}
			writeFixture(t, diffPath, "different diff")
			if _, err := execute(root, "card", "review", Options{Candidate: "fixed", File: report}); err == nil {
				t.Fatal("accepted a review whose diff changed")
			}
			writeFixture(t, diffPath, string(diff))
			if _, err := execute(root, "card", "review", Options{Candidate: "fixed", File: report}); err != nil {
				t.Fatal(err)
			}
			status, err = execute(root, "card", "gate", Options{Candidate: "fixed", File: checks, Confirm: true})
			if err != nil || !status.ReadyForReview {
				t.Fatalf("candidate did not pass final verification: %+v %v", status, err)
			}

		})
	}
}
