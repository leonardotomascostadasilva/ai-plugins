package main

import (
	"fmt"
	"testing"
)

func ablationFixture() ablationInput {
	input := ablationInput{Plan: hash([]byte("plan")), Tasks: []string{"gate", "comparison"}}
	for _, task := range input.Tasks {
		for _, condition := range []string{"A", "B", "C"} {
			for replica := 1; replica <= 3; replica++ {
				input.Trials = append(input.Trials, ablationTrial{
					Task: task, Condition: condition, Replica: replica, Correct: 4, Scope: 2, Stress: 2, Judge: 1,
					Mandatory: true, Verified: true, Transcript: true, Blind: true,
					Evidence: hash([]byte(fmt.Sprintf("%s/%s/%d", task, condition, replica))),
				})
			}
		}
	}
	return input
}

func TestAblationSelection(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*ablationInput)
		want string
		fail bool
	}{
		{"tie", func(*ablationInput) {}, "C", false},
		{"missing", func(i *ablationInput) { i.Trials = i.Trials[:17] }, "", true},
		{"duplicate", func(i *ablationInput) { i.Trials[1] = i.Trials[0] }, "", true},
		{"leak", func(i *ablationInput) { i.Trials[0].Transcript = false }, "", true},
		{"critical", func(i *ablationInput) { i.Trials[6].Critical = true }, "B", false},
		{"larger wins", func(i *ablationInput) {
			for n := range i.Trials {
				if i.Trials[n].Condition == "C" {
					i.Trials[n].Stress = 0
				}
			}
		}, "B", false},
		{"tradeoff", func(i *ablationInput) {
			for n := range i.Trials {
				r := &i.Trials[n]
				if r.Condition == "C" && r.Task == "gate" {
					r.Stress = 0
				}
				if r.Condition != "C" && r.Task == "comparison" {
					r.Stress = 0
				}
			}
		}, "C", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := ablationFixture()
			tc.edit(&input)
			out, err := scoreAblation(input)
			if (err != nil) != tc.fail || out.Selected != tc.want {
				t.Fatalf("result=%+v err=%v", out, err)
			}
		})
	}
}
