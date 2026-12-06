package main

import (
	"strings"
	"testing"
)

func TestGardenPRDiscovery(t *testing.T) {
	pr := gardenPR{Number: 1, BaseRefOID: strings.Repeat("a", 40), HeadRefOID: strings.Repeat("b", 40)}
	state := gardenScanState{Reviewed: make(map[int]string)}
	pending, err := pendingGardenPRs([]gardenPR{pr}, state)
	if err != nil || len(pending) != 1 {
		t.Fatalf("new PR not discovered: %+v %v", pending, err)
	}
	state.Reviewed[pr.Number] = gardenPRIdentity(pr)
	pending, err = pendingGardenPRs([]gardenPR{pr}, state)
	if err != nil || len(pending) != 0 {
		t.Fatal("unchanged reviewed PR repeated")
	}
	pr.BaseRefOID = strings.Repeat("c", 40)
	pending, err = pendingGardenPRs([]gardenPR{pr}, state)
	if err != nil || len(pending) != 1 {
		t.Fatal("changed base not discovered")
	}
	pr.HeadRefOID = "invalid"
	if _, err := pendingGardenPRs([]gardenPR{pr}, state); err == nil {
		t.Fatal("invalid head accepted")
	}
}
