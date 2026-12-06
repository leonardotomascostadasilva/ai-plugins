package main

import (
	"path/filepath"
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

func TestGardenScanCommandLifecycle(t *testing.T) {
	root, _ := testGitRepository(t)
	if _, err := deliveryExec(root, "git", "remote", "add", "origin", "https://github.com/owner/repo.git"); err != nil {
		t.Fatal(err)
	}
	installTestProcess(t, "gh")
	base, head := strings.Repeat("a", 40), strings.Repeat("b", 40)
	t.Setenv("TEST_GH_PRS", `[{"number":1,"baseRefOid":"`+base+`","headRefOid":"`+head+`"}]`)
	args := []string{root, "owner/repo", "--execute"}
	if err := gardenScanCommand(args); err != nil {
		t.Fatal(err)
	}
	if err := gardenScanCommand(append(args, "--ack", "1:"+base+":"+head)); err != nil {
		t.Fatal(err)
	}
	var state gardenScanState
	if err := gardenRead(filepath.Join(root, ".engineering", "garden-prs.json"), &state); err != nil || state.Reviewed[1] != base+":"+head {
		t.Fatalf("acknowledgment missing: %+v %v", state, err)
	}
	if err := gardenScanCommand(append(args, "--ack", "1:"+base+":"+head)); err == nil {
		t.Fatal("already reviewed identity accepted")
	}
	t.Setenv("TEST_GH_LIST_FAIL", "1")
	if err := gardenScanCommand(args); err == nil {
		t.Fatal("failed listing accepted")
	}
}
