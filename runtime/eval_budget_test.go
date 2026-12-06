package main

import "testing"

func TestEvalBudget(t *testing.T) {
	input, output, cached, creation := int64(70), int64(10), int64(30), int64(20)
	usage := providerUsage{Input: &input, Output: &output, Cached: &cached, CacheCreation: &creation}
	if total, ok := measuredTokens("codex", usage); !ok || total != 80 {
		t.Fatal("Codex cache counted twice")
	}
	if total, ok := measuredTokens("claude", usage); !ok || total != 130 {
		t.Fatal("Claude cache not counted")
	}
	if _, err := newEvalBudget(0, 2); err == nil {
		t.Fatal("unbudgeted retry")
	}
	budget, err := newEvalBudget(100, 3)
	if err != nil {
		t.Fatal(err)
	}
	if err := budget.begin(); err != nil {
		t.Fatal(err)
	}
	if err := budget.observe("codex", usage); err != nil {
		t.Fatal(err)
	}
	if err := budget.begin(); err != nil {
		t.Fatal(err)
	}
	if err := budget.observe("codex", usage); err == nil {
		t.Fatal("budget overrun accepted")
	}
	if err := budget.begin(); err == nil {
		t.Fatal("extra invocation accepted")
	}
	if measured := budget.measured(); measured == nil || *measured != 160 {
		t.Fatal("incorrect measured total")
	}
}

func TestEvalBudgetUnknown(t *testing.T) {
	budget, err := newEvalBudget(100, 3)
	if err != nil {
		t.Fatal(err)
	}
	if err := budget.begin(); err != nil {
		t.Fatal(err)
	}
	if err := budget.observe("codex", providerUsage{}); err == nil {
		t.Fatal("unknown usage accepted under budget")
	}
	if budget.measured() != nil || budget.begin() == nil {
		t.Fatal("unknown usage treated as zero")
	}
}
