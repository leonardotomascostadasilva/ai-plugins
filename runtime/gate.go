package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
)

var checksHashPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

func checkPolicy(spec string) (string, error) {
	return specDigestField(spec, "Checks-SHA256")
}

func specDigestField(spec, key string) (string, error) {
	var result string
	for _, line := range strings.Split(spec, "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), key+":"); ok {
			value = strings.TrimSpace(value)
			if result != "" || !checksHashPattern.MatchString(value) {
				return "", fmt.Errorf("invalid or duplicate %s", key)
			}
			result = value
		}
	}
	return result, nil
}

// Runs only reviewed local commands whose exact configuration was approved.
func executeGate(project, statePath string, state *State, options Options, specDigest, approvedChecks string) error {
	if approvedChecks == "" || !options.Confirm || !equals(state.Approval, specDigest) || state.Blocked || state.Review == nil || !equals(state.Candidate, options.Candidate) || !nonempty(options.Candidate) {
		return errors.New("gate requires approved checks, current reviewed candidate and explicit execution confirmation")
	}
	current, err := candidateCurrent(project, *state)
	if err != nil || !current {
		return errors.New("candidate changed or unavailable")
	}
	data, err := os.ReadFile(options.File)
	if err != nil {
		return err
	}
	if hash(data) != approvedChecks {
		return errors.New("check configuration differs from approved specification")
	}
	var config CheckConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return err
	}
	if err := validateChecks(config); err != nil {
		return err
	}
	state.Verification = nil
	if err := save(statePath, *state); err != nil {
		return err
	}
	// Keep stdout machine-readable for the outer run command.
	results, err := runChecks(config, project, 300*time.Second)
	if err != nil {
		return err
	}
	if err := save(statePath+".gate.json", results); err != nil {
		return err
	}
	for _, result := range results {
		if result.Status != "PASS" {
			return fmt.Errorf("gate failed: %s (%s); inspect %s", result.Name, result.Status, statePath+".gate.json")
		}
	}
	current, err = candidateCurrent(project, *state)
	if err != nil || !current {
		return errors.New("candidate changed during verification")
	}
	evidence, err := json.Marshal(results)
	if err != nil {
		return err
	}
	state.Verification = ptr("gate:" + hash(evidence))
	return nil
}
