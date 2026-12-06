package main

import (
	"fmt"
	"testing"
)

func TestInspectDispatch(t *testing.T) {
	status := RunStatus{ApprovalCurrent: true, State: State{Tasks: []Task{
		{ID: "a", Status: TaskPassed},
		{ID: "b", Status: TaskPending, Depends: []string{"a"}},
		{ID: "c", Status: TaskPending, Depends: []string{"b"}},
	}}}
	got := inspectDispatch(status)
	if got.Action != "claim_one" || got.ReadyCount != 1 || got.Ready[0] != "b" {
		t.Fatalf("unexpected dispatch: %+v", got)
	}
	status.Tasks[1].Status = TaskRunning
	if got := inspectDispatch(status); got.Action != "inspect_active_attempt" || got.Running != "b" || got.Attempt == nil || *got.Attempt != 0 {
		t.Fatalf("unexpected active attempt: %+v", got)
	}
	status.Blocked = true
	if got := inspectDispatch(status); got.Action != "blocked" {
		t.Fatal(got)
	}
	status.ApprovalCurrent = false
	if got := inspectDispatch(status); got.Action != "approval_required" {
		t.Fatal(got)
	}
}

func TestInspectDispatchBounds(t *testing.T) {
	status := RunStatus{ApprovalCurrent: true}
	for i := 0; i < 50; i++ {
		status.Tasks = append(status.Tasks, Task{ID: fmt.Sprint(i), Status: TaskPending})
	}
	got := inspectDispatch(status)
	if got.ReadyCount != 50 || len(got.Ready) != dispatchLimit {
		t.Fatal(got)
	}
	for i := range status.Tasks {
		status.Tasks[i].Status = TaskPassed
	}
	if got := inspectDispatch(status); got.Action != "candidate_review_and_verification" {
		t.Fatal(got)
	}
	status.ReadyForReview = true
	if got := inspectDispatch(status); got.Action != "ready_for_human_review" {
		t.Fatal(got)
	}
}
