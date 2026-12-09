package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var runNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

type RunStatus struct {
	State
	ApprovalCurrent  bool `json:"approval_current"`
	CandidateCurrent bool `json:"candidate_current"`
	ReadyForReview   bool `json:"ready_for_review"`
}

func hash(data []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func readJSON(path string, value any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, value)
}

func save(path string, value any) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".state-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(value); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return replaceFile(file.Name(), path)
}

func location(project, name string) (string, error) {
	if !runNamePattern.MatchString(name) {
		return "", errors.New("invalid run name")
	}

	root, err := filepath.Abs(project)
	if err != nil {
		return "", err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}

	info, err := os.Stat(root)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("project must be a directory")
	}

	path := root
	for _, part := range []string{".engineering", "runs", name} {
		path = filepath.Join(path, part)
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return "", errors.New("run path must not contain symlinks or non-directories")
		}

		resolved, err := filepath.EvalSymlinks(path)
		if err != nil {
			return "", err
		}
		relative, err := filepath.Rel(root, resolved)
		if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
			return "", errors.New("run escapes project")
		}
	}

	return path, nil
}

func specHash(run string) (string, error) {
	data, err := os.ReadFile(filepath.Join(run, "spec.md"))
	if err != nil {
		return "", err
	}
	return hash(data), nil
}

func initialize(run, specFile string) error {
	data, err := os.ReadFile(specFile)
	if err != nil {
		return err
	}
	if !nonempty(string(data)) {
		return errors.New("empty specification")
	}

	if err := os.MkdirAll(filepath.Dir(run), 0700); err != nil {
		return err
	}
	if err := os.Mkdir(run, 0700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(run, "spec.md"), data, 0600); err != nil {
		return errors.Join(err, os.RemoveAll(run))
	}

	if err := save(filepath.Join(run, "state.json"), State{Tasks: []Task{}}); err != nil {
		return errors.Join(err, os.RemoveAll(run))
	}
	return nil
}

func acquireLock(run string) (func(), error) {
	return acquireNamedLock(run, ".lock")
}

func acquireNamedLock(directory, name string) (func(), error) {
	path := filepath.Join(directory, name)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}

	if _, err := fmt.Fprint(file, os.Getpid()); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return nil, err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return nil, err
	}

	return func() { _ = os.Remove(path) }, nil
}

func execute(project, name, action string, options Options) (RunStatus, error) {
	run, err := location(project, name)
	if err != nil {
		return RunStatus{}, err
	}

	if action == "init" {
		if err := initialize(run, options.File); err != nil {
			return RunStatus{}, err
		}
	}

	mutating := action != "init" && action != "status"
	if mutating {
		release, err := acquireLock(run)
		if err != nil {
			return RunStatus{}, err
		}
		defer release()
	}

	return executeLocked(project, run, action, options)
}

// Caller must hold the run lock for mutations.
func executeLocked(project, run, action string, options Options) (RunStatus, error) {
	mutating := action != "init" && action != "status"
	path := filepath.Join(run, "state.json")
	var state State
	if err := readJSON(path, &state); err != nil {
		return RunStatus{}, err
	}
	if err := validateState(state); err != nil {
		return RunStatus{}, fmt.Errorf("invalid persisted state: %w", err)
	}

	spec, err := os.ReadFile(filepath.Join(run, "spec.md"))
	if err != nil {
		return RunStatus{}, err
	}
	digest := hash(spec)

	if mutating {
		if action == "plan" {
			planDigest, err := specDigestField(string(spec), "Plan-SHA256")
			if err != nil {
				return RunStatus{}, err
			}
			options.planDigest = planDigest
		}
		if action == "verification" || action == "gate" {
			approvedChecks, err := checkPolicy(string(spec))
			if err != nil {
				return RunStatus{}, err
			}
			if approvedChecks != "" && action == "verification" {
				return RunStatus{}, errors.New("approved spec requires gate, not free-form verification")
			}
			if action == "gate" {
				if err := executeGate(project, path, &state, options, digest, approvedChecks); err != nil {
					return RunStatus{}, err
				}
				action = "status"
			}
		}
		if action == "review" || action == "verification" {
			current, err := candidateCurrent(project, state)
			if err != nil {
				return RunStatus{}, err
			}
			if !current {
				return RunStatus{}, errors.New("candidate changed or missing fingerprint; register a new candidate")
			}
		}
		if action == "review" {
			planDigest, err := specDigestField(string(spec), "Plan-SHA256")
			if err != nil {
				return RunStatus{}, err
			}
			if planDigest != "" && options.File == "" {
				return RunStatus{}, errors.New("approved plan requires the candidate-bound agent review file")
			}
			if options.File != "" {
				evidence, err := checkedAgentReview(options.File, run, state, options.Candidate, digest, planDigest != "")
				if err != nil {
					return RunStatus{}, err
				}
				options.Evidence = evidence
			}
		}
		if action != "status" {
			if err := mutate(&state, action, options, digest); err != nil {
				return RunStatus{}, err
			}
		}
		if action == "candidate" {
			state.CandidateFingerprint, err = fingerprint(project)
			if err != nil {
				return RunStatus{}, err
			}
		}
		if err := validateState(state); err != nil {
			return RunStatus{}, err
		}
		if err := save(path, state); err != nil {
			return RunStatus{}, err
		}
	}

	current := equals(state.Approval, digest)
	candidateMatches, err := candidateCurrent(project, state)
	if err != nil {
		return RunStatus{}, err
	}
	return RunStatus{
		State:            state,
		ApprovalCurrent:  current,
		CandidateCurrent: candidateMatches,
		ReadyForReview:   current && candidateMatches && !state.Blocked && state.Review != nil && state.Verification != nil,
	}, nil
}
