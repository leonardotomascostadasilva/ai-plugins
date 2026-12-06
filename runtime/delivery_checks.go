package main

import (
	"errors"
	"fmt"
)

type deliveryCheck struct {
	Name   string `json:"name"`
	Bucket string `json:"bucket"`
	State  string `json:"state"`
}

func validateDeliveryChecks(required []string, checks []deliveryCheck) error {
	if len(required) == 0 {
		return errors.New("approved remote checks required")
	}
	counts := make(map[string]int, len(checks))
	for _, check := range checks {
		if check.Bucket != "pass" || check.State != "SUCCESS" {
			return fmt.Errorf("remote check %q not successful", check.Name)
		}
		counts[check.Name]++
	}
	for _, name := range required {
		if counts[name] != 1 {
			return fmt.Errorf("required remote check %q missing or ambiguous", name)
		}
	}
	return nil
}
