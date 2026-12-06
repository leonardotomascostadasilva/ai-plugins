package main

import (
	"strings"
	"testing"
)

func TestTRXSummary(t *testing.T) {
	input := `<TestRun xmlns="urn:trx"><Results><UnitTestResult testName="ok" outcome="Passed"/><UnitTestResult testName="bad" outcome="Failed"><Output><ErrorInfo><Message>expected 1</Message></ErrorInfo></Output></UnitTestResult><UnitTestResult testName="skip" outcome="NotExecuted"/></Results></TestRun>`
	result, err := summarizeTRX(strings.NewReader(input))
	if err != nil || result.Total != 3 || result.Passed != 1 || result.Failed != 1 || result.Other != 1 || len(result.Failures) != 1 || result.Failures[0].Message != "expected 1" {
		t.Fatalf("unexpected result: %+v %v", result, err)
	}
	for _, bad := range []string{"", "<TestRun/>", "<TestRun><Results>", "<Other/>"} {
		if _, err := summarizeTRX(strings.NewReader(bad)); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}
