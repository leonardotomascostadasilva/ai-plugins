package main

import (
	"encoding/json"
	"errors"
	"os"
)

const dispatchLimit = 32

type dispatchInspection struct {
	Action     string   `json:"action"`
	Ready      []string `json:"ready"`
	ReadyCount int      `json:"ready_count"`
	Running    string   `json:"running,omitempty"`
	Attempt    *int     `json:"attempt,omitempty"`
}

func inspectDispatch(status RunStatus) dispatchInspection {
	out := dispatchInspection{Ready: []string{}}
	switch {
	case !status.ApprovalCurrent:
		out.Action = "approval_required"
	case status.Blocked:
		out.Action = "blocked"
	case len(status.Tasks) == 0:
		out.Action = "plan_required"
	default:
		passed := make(map[string]bool)
		for _, task := range status.Tasks {
			if task.Status == TaskBlocked {
				out.Action = "blocked"
				return out
			}
			passed[task.ID] = task.Status == TaskPassed
			if task.Status == TaskRunning {
				attempt := task.Attempt
				out.Running, out.Attempt = task.ID, &attempt
			}
		}
		for _, task := range status.Tasks {
			if task.Status != TaskPending {
				continue
			}
			ready := true
			for _, dep := range task.Depends {
				ready = ready && passed[dep]
			}
			if ready {
				out.ReadyCount++
				if len(out.Ready) < dispatchLimit {
					out.Ready = append(out.Ready, task.ID)
				}
			}
		}
		switch {
		case out.Running != "":
			out.Action = "inspect_active_attempt"
		case out.ReadyCount > 0:
			out.Action = "claim_one"
		case status.ReadyForReview:
			out.Action = "ready_for_human_review"
		default:
			out.Action = "candidate_review_and_verification"
		}
	}
	return out
}

func orchestrateCommand(args []string) error {
	if len(args) > 2 {
		return coordinateCommand(args)
	}
	if len(args) != 2 {
		return errors.New("usage: engineering orchestrate PROJECT RUN")
	}
	status, err := execute(args[0], args[1], "status", Options{})
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(inspectDispatch(status))
}
