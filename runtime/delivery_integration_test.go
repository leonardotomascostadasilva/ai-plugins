package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func deliveryTestPolicy() deliveryPolicy {
	return deliveryPolicy{Repo: "owner/repo", Card: "42", Branch: "card-42-fix", Checks: []string{"build", "test"}}
}

func deliveryTestPR(t *testing.T, head string) deliveryPR {
	t.Helper()
	pr := deliveryPR{Number: 7, URL: "https://github.com/owner/repo/pull/7", HeadRefName: "card-42-fix", HeadRefOID: head, BaseRefName: "main", Body: "Card: #42"}
	pr.HeadOwner.Login = "owner"
	return pr
}

func setTestPRs(t *testing.T, prs ...deliveryPR) {
	t.Helper()
	data, err := json.Marshal(prs)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TEST_GH_PRS", string(data))
}

func TestDeliveryFindPRProcess(t *testing.T) {
	installTestProcess(t, "gh")
	root := t.TempDir()
	valid := deliveryTestPR(t, strings.Repeat("a", 40))
	wrongCard, wrongOwner, wrongBase, duplicateCard := valid, valid, valid, valid
	wrongCard.Body = "Card: #43"
	wrongOwner.HeadOwner.Login = "other"
	wrongBase.BaseRefName = "dev"
	duplicateCard.Body = "Card: #42\nCard: #42"
	for _, tc := range []struct {
		name string
		prs  []deliveryPR
		ok   bool
		nil  bool
	}{
		{"match", []deliveryPR{valid}, true, false},
		{"empty", nil, true, true},
		{"ambiguous", []deliveryPR{valid, valid}, false, true},
		{"wrong card", []deliveryPR{wrongCard}, false, true},
		{"wrong owner", []deliveryPR{wrongOwner}, false, true},
		{"wrong base", []deliveryPR{wrongBase}, false, true},
		{"duplicate card", []deliveryPR{duplicateCard}, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setTestPRs(t, tc.prs...)
			pr, err := findDeliveryPR(root, deliveryTestPolicy())
			if (err == nil) != tc.ok || (pr == nil) != tc.nil {
				t.Fatalf("pr=%+v err=%v", pr, err)
			}
		})
	}
	t.Setenv("TEST_GH_PRS", "not JSON")
	if _, err := findDeliveryPR(root, deliveryTestPolicy()); err == nil {
		t.Fatal("malformed response accepted")
	}
	t.Setenv("TEST_GH_LIST_FAIL", "1")
	if _, err := findDeliveryPR(root, deliveryTestPolicy()); err == nil {
		t.Fatal("failed CLI accepted")
	}
}

func TestDeliveryReportProcess(t *testing.T) {
	installTestProcess(t, "gh")
	root, head := testGitRepository(t)
	valid := deliveryTestPR(t, head)
	green := `[{"name":"build","bucket":"pass","state":"SUCCESS"},{"name":"test","bucket":"pass","state":"SUCCESS"}]`
	for _, tc := range []struct {
		name, checks, exit string
		ok                 bool
	}{
		{"green", green, "", true},
		{"missing required", `[{"name":"docs","bucket":"pass","state":"SUCCESS"}]`, "", false},
		{"pending", `[{"name":"build","bucket":"pending","state":"IN_PROGRESS"}]`, "8", false},
		{"failed CLI with green payload", green, "1", false},
		{"unknown CLI failure", green, "2", false},
		{"invalid JSON", "{", "", false},
		{"empty", "[]", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setTestPRs(t, valid)
			t.Setenv("TEST_GH_CHECKS", tc.checks)
			t.Setenv("TEST_GH_EXIT", tc.exit)
			if err := reportDelivery(root, deliveryTestPolicy()); (err == nil) != tc.ok {
				t.Fatalf("report error=%v want success=%v", err, tc.ok)
			}
		})
	}
	t.Setenv("TEST_GH_CHECKS", green)
	stale := valid
	stale.HeadRefOID = strings.Repeat("b", 40)
	setTestPRs(t, stale)
	if err := reportDelivery(root, deliveryTestPolicy()); err == nil {
		t.Fatal("stale PR accepted")
	}
	setTestPRs(t, valid)
	after, err := json.Marshal([]deliveryPR{stale})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TEST_GH_AFTER", string(after))
	t.Setenv("TEST_GH_MARKER", filepath.Join(t.TempDir(), "changed"))
	if err := reportDelivery(root, deliveryTestPolicy()); err == nil || !strings.Contains(err.Error(), "PR changed") {
		t.Fatalf("changed head accepted: %v", err)
	}
}

func TestDeliveryPrepareLocal(t *testing.T) {
	root, _ := testGitRepository(t)
	if _, err := deliveryExec(root, "git", "remote", "add", "origin", "https://github.com/owner/repo.git"); err != nil {
		t.Fatal(err)
	}
	spec := filepath.Join(t.TempDir(), "spec.md")
	writeFixture(t, spec, "Delivery: owner/repo#42\nDelivery-Branch: card-42-fix\nDelivery-Check: test")
	if _, err := execute(root, "delivery", "init", Options{File: spec}); err != nil {
		t.Fatal(err)
	}
	args := []string{root, "delivery", "prepare", "--confirm"}
	if err := deliveryCommand(args); err == nil {
		t.Fatal("unapproved delivery prepared")
	}
	if _, err := execute(root, "delivery", "approve", Options{Confirm: true}); err != nil {
		t.Fatal(err)
	}
	dirty := filepath.Join(root, "dirty.txt")
	writeFixture(t, dirty, "not committed")
	if err := deliveryCommand(args); err == nil {
		t.Fatal("dirty checkout accepted")
	}
	if err := os.Remove(dirty); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := deliveryCommand(args); err != nil {
			t.Fatal(err)
		}
	}
	out, err := deliveryExec(root, "git", "branch", "--show-current")
	if err != nil || strings.TrimSpace(string(out)) != "card-42-fix" {
		t.Fatalf("branch=%s err=%v", out, err)
	}
	if err := deliveryCommand([]string{root, "delivery", "publish", "--confirm"}); err == nil {
		t.Fatal("publish without gate accepted")
	}
}
