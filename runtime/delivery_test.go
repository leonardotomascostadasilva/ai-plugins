package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeliveryPolicy(t *testing.T) {
	spec := "Delivery: owner/repo#42\nDelivery-Branch: card-42-fix\nDelivery-Check: build"
	policy, err := parseDeliveryPolicy(spec)
	if err != nil || policy.Repo != "owner/repo" || policy.Card != "42" || policy.Branch != "card-42-fix" || len(policy.Checks) != 1 || policy.Checks[0] != "build" {
		t.Fatalf("invalid policy: %+v %v", policy, err)
	}
	for _, invalid := range []string{"", "Delivery: owner/repo#42\nDelivery-Branch: card-42-fix", spec + "\nDelivery-Check: build", spec + "\nDelivery-Check: ", spec + "\nDelivery: other/repo#1", "Delivery: owner/repo#42\nDelivery-Branch: main", "Delivery: ../repo#42\nDelivery-Branch: card-42-fix", "Delivery: owner/repo#42\nDelivery-Branch: card-43-fix"} {
		if _, err := parseDeliveryPolicy(invalid); err == nil {
			t.Fatalf("accepted invalid spec %q", invalid)
		}
	}
	if !matchingOrigin("git@github.com:owner/repo.git\n", policy.Repo) || !matchingOrigin("https://github.com/owner/repo.git", policy.Repo) || matchingOrigin("https://github.com/other/repo", policy.Repo) || matchingOrigin("https://github.com/owner/repo\nhttps://github.com/other/repo", policy.Repo) {
		t.Fatal("origin validation failed")
	}
	if err := deliveryCommand([]string{"project", "run", "publish"}); err == nil {
		t.Fatal("unconfirmed publish accepted")
	}
}

func TestDeliveryRequiresRealGateEvidence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gate.json")
	legacy := []byte("approved work")
	strict := []byte("Checks-SHA256: " + strings.Repeat("a", 64))
	zero := 0
	data, err := json.Marshal([]CheckResult{{Name: "test", Status: "PASS", ExitCode: &zero, OutputHash: "digest"}})
	if err != nil {
		t.Fatal(err)
	}
	status := RunStatus{State: State{Approval: ptr(hash(legacy)), Verification: ptr("gate:" + hash(data))}, ReadyForReview: true}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := verifiedGateResults(path, legacy, status); err == nil {
		t.Fatal("legacy verification accepted as strict gate")
	}
	status.Approval = ptr(hash(strict))
	if _, err := verifiedGateResults(path, strict, status); err != nil {
		t.Fatal(err)
	}
	if _, err := verifiedGateResults(path, append(strict, '\n'), status); err == nil {
		t.Fatal("changed approved spec accepted")
	}
	if err := os.WriteFile(path, []byte("[]"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := verifiedGateResults(path, strict, status); err == nil {
		t.Fatal("altered evidence accepted")
	}
}
