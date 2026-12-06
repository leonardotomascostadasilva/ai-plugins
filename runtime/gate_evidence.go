package main

import (
	"encoding/json"
	"errors"
	"strings"
)

func verifiedGateResults(path string, spec []byte, status RunStatus) ([]CheckResult, error) {
	if !status.ReadyForReview || !equals(status.Approval, hash(spec)) || status.Verification == nil || !strings.HasPrefix(*status.Verification, "gate:") {
		return nil, errors.New("no current strict-gate evidence")
	}
	policy, err := checkPolicy(string(spec))
	if err != nil || policy == "" {
		return nil, errors.New("approved checks policy missing")
	}
	var results []CheckResult
	if err := readJSON(path, &results); err != nil {
		return nil, err
	}
	data, err := json.Marshal(results)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 || *status.Verification != "gate:"+hash(data) {
		return nil, errors.New("verification evidence altered or incomplete")
	}
	for _, result := range results {
		if result.Status != "PASS" || result.ExitCode == nil || *result.ExitCode != 0 || !nonempty(result.OutputHash) {
			return nil, errors.New("verification evidence contains non-passing check")
		}
	}
	return results, nil
}
