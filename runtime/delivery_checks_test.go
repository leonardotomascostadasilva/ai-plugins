package main

import "testing"

func TestValidateDeliveryChecks(t *testing.T) {
	build := deliveryCheck{Name: "build", Bucket: "pass", State: "SUCCESS"}
	test := deliveryCheck{Name: "test", Bucket: "pass", State: "SUCCESS"}
	docs := deliveryCheck{Name: "docs", Bucket: "pass", State: "SUCCESS"}
	required := []string{"build", "test"}
	for _, tc := range []struct {
		name     string
		required []string
		checks   []deliveryCheck
		wantOK   bool
	}{
		{"green", required, []deliveryCheck{build, test, docs}, true},
		{"missing configuration", nil, []deliveryCheck{build, test}, false},
		{"unrelated only", required, []deliveryCheck{docs}, false},
		{"missing test", required, []deliveryCheck{build}, false},
		{"no checks", required, nil, false},
		{"duplicate required name", required, []deliveryCheck{build, build, test}, false},
		{"failed", required, []deliveryCheck{build, {Name: "test", Bucket: "fail", State: "FAILURE"}}, false},
		{"pending", required, []deliveryCheck{build, {Name: "test", Bucket: "pending", State: "IN_PROGRESS"}}, false},
		{"skipped", required, []deliveryCheck{build, {Name: "test", Bucket: "skipping", State: "SKIPPED"}}, false},
		{"inconsistent state", required, []deliveryCheck{build, {Name: "test", Bucket: "pass", State: "NEUTRAL"}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateDeliveryChecks(tc.required, tc.checks); (err == nil) != tc.wantOK {
				t.Fatalf("validateDeliveryChecks() = %v; want success %v", err, tc.wantOK)
			}
		})
	}
}
