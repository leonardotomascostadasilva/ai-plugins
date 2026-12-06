package main

import "testing"

func TestCompareEvaluations(t *testing.T) {
	x, y := int64(100), int64(75)
	a := evalResult{
		Variant: "baseline", Scenario: "counter", Provider: "codex", Model: "test-model",
		Revision: "0123456789012345678901234567890123456789", Accepted: true,
		Attempts: []evalAttempt{{}}, Checks: []CheckResult{{Status: "PASS"}}, Tokens: &x,
	}
	b := a
	b.Variant, b.Tokens = "pstack", &y
	got, err := compareEvaluations(a, b)
	if err != nil || got.TokenDeltaPct == nil || *got.TokenDeltaPct != -25 {
		t.Fatalf("unexpected comparison: %+v %v", got, err)
	}
	b.Accepted = false
	got, err = compareEvaluations(a, b)
	if err != nil || got.TokenDeltaPct != nil {
		t.Fatalf("failed run reported savings: %+v %v", got, err)
	}
	b.Accepted, b.Tokens = true, nil
	got, err = compareEvaluations(a, b)
	if err != nil || got.TokenDeltaPct != nil {
		t.Fatalf("unknown usage reported savings: %+v %v", got, err)
	}
	b.Model = "other"
	if _, err := compareEvaluations(a, b); err == nil {
		t.Fatal("mismatched model accepted")
	}
	b.Model, b.Revision = a.Model, ""
	if _, err := compareEvaluations(a, b); err == nil {
		t.Fatal("missing revision accepted")
	}
}
