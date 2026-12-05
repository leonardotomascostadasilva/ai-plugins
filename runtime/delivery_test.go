package main

import "testing"

func TestDeliveryPolicy(t *testing.T) {
	spec := "Delivery: owner/repo#42\nDelivery-Branch: card-42-fix"
	policy, err := parseDeliveryPolicy(spec)
	if err != nil || policy.Repo != "owner/repo" || policy.Card != "42" || policy.Branch != "card-42-fix" {
		t.Fatalf("invalid policy: %+v %v", policy, err)
	}
	for _, invalid := range []string{"", spec + "\nDelivery: other/repo#1", "Delivery: owner/repo#42\nDelivery-Branch: main", "Delivery: ../repo#42\nDelivery-Branch: card-42-fix", "Delivery: owner/repo#42\nDelivery-Branch: card-43-fix"} {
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
