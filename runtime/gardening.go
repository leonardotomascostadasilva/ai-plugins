package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

var gardenKeyPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._/-]{0,159}$`)

const gardenFileLimit = 2 << 20

type gardenRule struct {
	Key          string `json:"key"`
	Negative     Check  `json:"negative"`
	NegativeExit int    `json:"negative_exit"`
	Positive     Check  `json:"positive"`
}

type gardenConfig struct {
	Rules []gardenRule `json:"rules"`
}

type gardenObservation struct {
	Key               string   `json:"key"`
	Snapshot          string   `json:"snapshot"`
	Count             int      `json:"count"`
	Passed            bool     `json:"passed"`
	PreviousSnapshots []string `json:"previous_snapshots,omitempty"`
}

type gardenEvidence struct {
	Approval  string `json:"approval"`
	Candidate string `json:"candidate"`
	Policy    string `json:"policy"`
}

func gardenPolicy(spec string) (string, error) {
	var policy string
	for _, line := range strings.Split(spec, "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "Gardening-SHA256:"); ok {
			value = strings.TrimSpace(value)
			if policy != "" || !checksHashPattern.MatchString(value) {
				return "", errors.New("invalid or duplicate Gardening-SHA256")
			}
			policy = value
		}
	}
	return policy, nil
}

func validateGarden(config gardenConfig) error {
	if len(config.Rules) == 0 || len(config.Rules) > 32 {
		return errors.New("gardening requires 1 to 32 approved rules")
	}
	seen := make(map[string]bool)
	for _, rule := range config.Rules {
		if !gardenKeyPattern.MatchString(rule.Key) || seen[rule.Key] || rule.NegativeExit < 1 || rule.NegativeExit > 125 {
			return errors.New("invalid or duplicate gardening key or exit code")
		}
		seen[rule.Key] = true
		if err := validateChecks(CheckConfig{Checks: []Check{rule.Negative, rule.Positive}}); err != nil {
			return err
		}
		if strings.Join(rule.Negative.Argv, "\x00") == strings.Join(rule.Positive.Argv, "\x00") {
			return errors.New("negative and positive commands must differ")
		}
	}
	return nil
}

func observeGarden(ledger map[string]gardenObservation, key, snapshot string, passed bool) {
	entry := ledger[key]
	if entry.Snapshot != snapshot {
		index := slices.Index(entry.PreviousSnapshots, snapshot)
		if index == -1 {
			entry.Count++
		} else {
			entry.PreviousSnapshots = slices.Delete(entry.PreviousSnapshots, index, index+1)
		}
		if entry.Snapshot != "" {
			entry.PreviousSnapshots = append(entry.PreviousSnapshots, entry.Snapshot)
		}
	}
	entry.Key, entry.Snapshot, entry.Passed = key, snapshot, passed
	ledger[key] = entry
}

func gardenPairPassed(rule gardenRule, negative, positive CheckResult) bool {
	return negative.Status == "FAIL" && negative.ExitCode != nil && *negative.ExitCode == rule.NegativeExit &&
		positive.Status == "PASS" && positive.ExitCode != nil && *positive.ExitCode == 0
}

func gardenRead(path string, value any) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > gardenFileLimit {
		return errors.New("gardening file must be a bounded regular file")
	}
	return readJSON(path, value)
}

func gardenCommand(args []string) error {
	if len(args) != 4 || args[3] != "--execute" {
		return errors.New("usage: engineering garden PROJECT RUN CONFIG --execute")
	}
	root, err := discoveryRoot(args[0])
	if err != nil {
		return err
	}
	run, err := location(root, args[1])
	if err != nil {
		return err
	}
	release, err := acquireLock(run)
	if err != nil {
		return err
	}
	defer release()
	status, err := execute(root, args[1], "status", Options{})
	if err != nil {
		return err
	}
	if !status.ApprovalCurrent || !status.CandidateCurrent || status.Blocked || status.Review == nil {
		return errors.New("gardening requires a current approved reviewed candidate")
	}
	spec, err := os.ReadFile(filepath.Join(run, "spec.md"))
	if err != nil {
		return err
	}
	policy, err := gardenPolicy(string(spec))
	if err != nil || policy == "" {
		return errors.New("approved gardening policy required")
	}
	info, err := os.Lstat(args[2])
	if err != nil || !info.Mode().IsRegular() || info.Size() > gardenFileLimit {
		return errors.New("invalid gardening config file")
	}
	data, err := os.ReadFile(args[2])
	if err != nil || hash(data) != policy {
		return errors.New("gardening config differs from approved policy")
	}
	var config gardenConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return err
	}
	if err := validateGarden(config); err != nil {
		return err
	}
	// A failed re-run must invalidate old evidence before any commands execute.
	evidencePath := filepath.Join(run, "garden-evidence.json")
	if err := os.Remove(evidencePath); err != nil && !os.IsNotExist(err) {
		return err
	}
	// Repository-local ledger shared across runs, serialized independently.
	dir := filepath.Dir(run)
	unlock, err := acquireNamedLock(dir, ".garden.lock")
	if err != nil {
		return err
	}
	defer unlock()
	ledgerPath := filepath.Join(dir, "garden-ledger.json")
	ledger := make(map[string]gardenObservation)
	if err := gardenRead(ledgerPath, &ledger); err != nil && !os.IsNotExist(err) {
		return err
	}
	if ledger == nil || len(ledger) > 4096 {
		return errors.New("invalid or full gardening ledger")
	}
	snapshot := status.CandidateFingerprint
	passed := true
	report := make([]gardenObservation, 0, len(config.Rules))
	for _, rule := range config.Rules {
		negative := runCheck(rule.Negative, root, 60*time.Second)
		positive := runCheck(rule.Positive, root, 60*time.Second)
		ok := gardenPairPassed(rule, negative, positive)
		observeGarden(ledger, rule.Key, snapshot, ok)
		observation := ledger[rule.Key]
		observation.PreviousSnapshots = nil
		report = append(report, observation)
		passed = passed && ok
	}
	if len(ledger) > 4096 {
		return errors.New("gardening ledger capacity exceeded")
	}
	data, err = json.MarshalIndent(ledger, "", "  ")
	if err != nil {
		return err
	}
	if len(data) > gardenFileLimit {
		return errors.New("gardening ledger size limit exceeded")
	}
	if err := writeAtomic(ledgerPath, data, 0600); err != nil {
		return err
	}
	if err := json.NewEncoder(os.Stdout).Encode(report); err != nil {
		return err
	}
	if !passed {
		return errors.New("gardening prevention checks failed")
	}
	current, err := candidateCurrent(root, status.State)
	if err != nil || !current {
		return errors.New("candidate changed during gardening")
	}
	return save(evidencePath, gardenEvidence{Approval: hash(spec), Candidate: snapshot, Policy: policy})
}

func requireGarden(run string, spec []byte, status RunStatus) error {
	policy, err := gardenPolicy(string(spec))
	if err != nil {
		return err
	}
	if policy == "" {
		return nil
	}
	var evidence gardenEvidence
	if err := gardenRead(filepath.Join(run, "garden-evidence.json"), &evidence); err != nil {
		return fmt.Errorf("gardening evidence required: %w", err)
	}
	if !status.CandidateCurrent || evidence.Approval != hash(spec) || evidence.Candidate != status.CandidateFingerprint || evidence.Policy != policy {
		return errors.New("gardening evidence is stale")
	}
	return nil
}
