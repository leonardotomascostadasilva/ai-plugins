package main

import (
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strings"
)

const maxRepairAttempts = 2

type TaskStatus string

const (
	TaskPending TaskStatus = "pending"
	TaskRunning TaskStatus = "running"
	TaskPassed  TaskStatus = "passed"
	TaskBlocked TaskStatus = "blocked"
)

var taskIDPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

type Task struct {
	ID       string     `json:"id"`
	Scope    string     `json:"scope"`
	Criteria []string   `json:"criteria"`
	Depends  []string   `json:"depends_on"`
	Status   TaskStatus `json:"status"`
	Attempt  int        `json:"attempt"`
	Evidence string     `json:"evidence,omitempty"`
}

type State struct {
	Approval             *string `json:"approval"`
	Tasks                []Task  `json:"tasks"`
	Candidate            *string `json:"candidate"`
	CandidateFingerprint string  `json:"candidate_fingerprint,omitempty"`
	Review               *string `json:"review"`
	Verification         *string `json:"verification"`
	Repairs              int     `json:"repairs"`
	Blocked              bool    `json:"blocked"`
	RepairEvidence       string  `json:"repair_evidence,omitempty"`
}

func nonempty(value string) bool {
	return strings.TrimSpace(value) != ""
}

func ptr(value string) *string {
	return &value
}

func equals(value *string, expected string) bool {
	return value != nil && *value == expected
}

func validatePlan(tasks []Task) error {
	if len(tasks) == 0 {
		return errors.New("nonempty plan required")
	}

	seen := make(map[string]bool)
	for i := range tasks {
		task := &tasks[i]
		if !taskIDPattern.MatchString(task.ID) || seen[task.ID] {
			return errors.New("invalid task id")
		}
		if !nonempty(task.Scope) || len(task.Criteria) == 0 {
			return errors.New("scope and criteria required")
		}
		for _, criterion := range task.Criteria {
			if !nonempty(criterion) {
				return errors.New("empty criterion")
			}
		}
		for _, dependency := range task.Depends {
			if !seen[dependency] {
				return errors.New("dependencies must precede task")
			}
		}

		seen[task.ID] = true
		task.Status = TaskPending
		task.Attempt = 0
		task.Evidence = ""
		if task.Depends == nil {
			task.Depends = []string{}
		}
	}

	return nil
}

func mutate(state *State, action string, options Options, digest string) error {
	if action == "approve" {
		if len(state.Tasks) > 0 {
			return errors.New("start a new run to change approved scope")
		}
		if !options.Confirm {
			return errors.New("explicit human confirmation required")
		}
		state.Approval = ptr(digest)
		return nil
	}

	if !equals(state.Approval, digest) {
		return errors.New("specification not approved or changed")
	}
	if state.Blocked {
		return errors.New("run blocked; review evidence")
	}

	switch action {
	case "plan":
		return plan(state, options.File, options.planDigest)
	case "claim":
		return claim(state)
	case "pass", "fail", "recover":
		return recordAttempt(state, action, options)
	case "candidate":
		return recordCandidate(state, options.Candidate)
	case "repair":
		return repair(state, options)
	case "review", "verification":
		return recordCheck(state, action, options)
	default:
		return errors.New("unknown action")
	}
}

func plan(state *State, file, expectedDigest string) error {
	if len(state.Tasks) > 0 {
		return errors.New("plan already exists")
	}

	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if expectedDigest != "" && hash(data) != expectedDigest {
		return errors.New("plan file differs from approved Plan-SHA256")
	}
	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return err
	}
	if err := validatePlan(tasks); err != nil {
		return err
	}

	state.Tasks = tasks
	return nil
}

func claim(state *State) error {
	done := make(map[string]bool)
	for _, task := range state.Tasks {
		if task.Status == TaskRunning || task.Status == TaskBlocked {
			return errors.New("active or blocked task exists")
		}
		done[task.ID] = task.Status == TaskPassed
	}

	for i := range state.Tasks {
		task := &state.Tasks[i]
		if task.Status != TaskPending {
			continue
		}

		ready := true
		for _, dependency := range task.Depends {
			if !done[dependency] {
				ready = false
				break
			}
		}
		if ready {
			task.Status = TaskRunning
			return nil
		}
	}

	return errors.New("no ready task")
}

func recordAttempt(state *State, action string, options Options) error {
	for i := range state.Tasks {
		task := &state.Tasks[i]
		if task.ID != options.Task || task.Status != TaskRunning || task.Attempt != options.Attempt {
			continue
		}
		if !nonempty(options.Evidence) {
			return errors.New("evidence required")
		}

		task.Evidence = options.Evidence
		switch {
		case action == "pass":
			task.Status = TaskPassed
		case task.Attempt >= maxRepairAttempts:
			task.Status = TaskBlocked
			state.Blocked = true
		default:
			task.Attempt++
			task.Status = TaskPending
		}
		return nil
	}

	return errors.New("no matching active attempt")
}

func recordCandidate(state *State, candidate string) error {
	if len(state.Tasks) == 0 {
		return errors.New("unfinished tasks")
	}
	for _, task := range state.Tasks {
		if task.Status != TaskPassed {
			return errors.New("unfinished tasks")
		}
	}
	if !nonempty(candidate) {
		return errors.New("candidate required")
	}

	state.Candidate = ptr(candidate)
	state.Review = nil
	state.Verification = nil
	return nil
}

func repair(state *State, options Options) error {
	if !nonempty(options.Candidate) || !equals(state.Candidate, options.Candidate) {
		return errors.New("stale candidate")
	}
	if !nonempty(options.Evidence) {
		return errors.New("failure evidence required")
	}

	found := false
	for _, task := range state.Tasks {
		if task.ID == options.Task {
			found = true
			break
		}
	}
	if !found {
		return errors.New("unknown repair task")
	}

	state.RepairEvidence = options.Evidence
	state.Candidate = nil
	state.CandidateFingerprint = ""
	state.Review = nil
	state.Verification = nil
	if state.Repairs >= maxRepairAttempts {
		state.Blocked = true
		return nil
	}
	state.Repairs++

	// Dependencies precede their dependents, so one pass propagates the repair.
	affected := map[string]bool{options.Task: true}
	for i := range state.Tasks {
		task := &state.Tasks[i]
		for _, dependency := range task.Depends {
			if affected[dependency] {
				affected[task.ID] = true
			}
		}
		if !affected[task.ID] {
			continue
		}

		if task.Attempt >= maxRepairAttempts {
			state.Blocked = true
			task.Status = TaskBlocked
		} else {
			task.Attempt++
			task.Status = TaskPending
			task.Evidence = ""
		}
	}

	return nil
}

func recordCheck(state *State, action string, options Options) error {
	if !nonempty(options.Candidate) || !equals(state.Candidate, options.Candidate) {
		return errors.New("stale candidate")
	}
	if action == "verification" && state.Review == nil {
		return errors.New("review required")
	}
	if !nonempty(options.Evidence) {
		return errors.New("evidence required")
	}

	if action == "review" {
		state.Review = ptr(options.Evidence)
		state.Verification = nil
	} else {
		state.Verification = ptr(options.Evidence)
	}

	return nil
}

func validateState(state State) error {
	if state.Repairs < 0 || state.Repairs > maxRepairAttempts {
		return errors.New("invalid repair count")
	}
	if state.Tasks == nil {
		return errors.New("missing task list")
	}
	tasks := append([]Task(nil), state.Tasks...)
	if len(tasks) > 0 {
		if state.Approval == nil {
			return errors.New("tasks without approval")
		}
		if err := validatePlan(tasks); err != nil {
			return err
		}
	}

	running := 0
	allPassed := len(state.Tasks) > 0
	passed := make(map[string]bool)
	for _, task := range state.Tasks {
		if task.Attempt < 0 || task.Attempt > maxRepairAttempts {
			return errors.New("invalid task attempt")
		}
		switch task.Status {
		case TaskPending, TaskBlocked:
		case TaskRunning:
			running++
		case TaskPassed:
			if !nonempty(task.Evidence) {
				return errors.New("passed task without evidence")
			}
		default:
			return errors.New("invalid task status")
		}
		if task.Status == TaskRunning || task.Status == TaskPassed {
			for _, dependency := range task.Depends {
				if !passed[dependency] {
					return errors.New("unfinished dependency")
				}
			}
		}
		passed[task.ID] = task.Status == TaskPassed
		allPassed = allPassed && passed[task.ID]
	}
	if running > 1 {
		return errors.New("multiple running tasks")
	}
	if state.Candidate != nil && (!allPassed || !nonempty(*state.Candidate)) {
		return errors.New("invalid candidate")
	}
	if state.Review != nil && (state.Candidate == nil || !nonempty(*state.Review)) {
		return errors.New("invalid review")
	}
	if state.Verification != nil && (state.Review == nil || !nonempty(*state.Verification)) {
		return errors.New("invalid verification")
	}
	return nil
}
