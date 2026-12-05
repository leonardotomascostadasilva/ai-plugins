package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type cachedCheck struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type verificationCache struct {
	Fingerprint string        `json:"fingerprint"`
	Checks      []cachedCheck `json:"checks"`
	Evidence    string        `json:"evidence"`
	Advisory    bool          `json:"advisory_only"`
}

func currentEvidence(project, name string) (verificationCache, error) {
	status, err := execute(project, name, "status", Options{})
	if err != nil {
		return verificationCache{}, err
	}
	if !status.ReadyForReview || status.Verification == nil || !strings.HasPrefix(*status.Verification, "gate:") {
		return verificationCache{}, errors.New("no current strict-gate evidence")
	}
	run, err := location(project, name)
	if err != nil {
		return verificationCache{}, err
	}
	spec, err := os.ReadFile(filepath.Join(run, "spec.md"))
	if err != nil {
		return verificationCache{}, err
	}
	policy, err := checkPolicy(string(spec))
	if err != nil || policy == "" {
		return verificationCache{}, errors.New("approved checks policy missing")
	}
	path := filepath.Join(run, "state.json.gate.json")
	var results []CheckResult
	if err := readJSON(path, &results); err != nil {
		return verificationCache{}, err
	}
	data, err := json.Marshal(results)
	if err != nil {
		return verificationCache{}, err
	}
	if len(results) == 0 || *status.Verification != "gate:"+hash(data) {
		return verificationCache{}, errors.New("verification evidence altered or incomplete")
	}
	cache := verificationCache{Fingerprint: status.CandidateFingerprint, Evidence: path, Advisory: true, Checks: []cachedCheck{}}
	for _, result := range results {
		if result.Status != "PASS" || result.ExitCode == nil || *result.ExitCode != 0 || !nonempty(result.OutputHash) {
			return verificationCache{}, errors.New("verification evidence contains non-passing check")
		}
		cache.Checks = append(cache.Checks, cachedCheck{result.Name, result.Status})
	}
	return cache, nil
}

func evidenceCommand(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: engineering evidence PROJECT RUN")
	}
	result, err := currentEvidence(args[0], args[1])
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}
