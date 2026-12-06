package main

import "testing"

func TestUsageUnknownIsNotZero(t *testing.T) {
	input, output := int64(100), int64(20)
	rows := []usageObservation{
		{ID: "1", Provider: "codex", Model: "same", Scenario: "counter", Variant: "baseline", Accepted: true, InputTokens: &input, OutputTokens: &output},
		{ID: "2", Provider: "codex", Model: "same", Scenario: "counter", Variant: "baseline", Accepted: false},
		{ID: "3", Provider: "codex", Model: "same", Scenario: "counter", Variant: "compact", Accepted: true},
	}
	groups, err := summarizeUsage(rows)
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 2 || groups[0].Runs != 2 || groups[0].Accepted != 1 || groups[0].Measured != 1 || groups[0].MedianTokens == nil || *groups[0].MedianTokens != 120 || groups[1].MedianTokens != nil {
		t.Fatalf("incorrect metrics: %+v", groups)
	}
	if _, err := summarizeUsage(append(rows, rows[0])); err == nil {
		t.Fatal("duplicate observation accepted")
	}
}
