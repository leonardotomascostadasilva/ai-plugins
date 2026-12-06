package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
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
	run, err := location(project, name)
	if err != nil {
		return verificationCache{}, err
	}
	spec, err := os.ReadFile(filepath.Join(run, "spec.md"))
	if err != nil {
		return verificationCache{}, err
	}
	path := filepath.Join(run, "state.json.gate.json")
	results, err := verifiedGateResults(path, spec, status)
	if err != nil {
		return verificationCache{}, err
	}
	cache := verificationCache{Fingerprint: status.CandidateFingerprint, Evidence: path, Advisory: true, Checks: []cachedCheck{}}
	for _, result := range results {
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
