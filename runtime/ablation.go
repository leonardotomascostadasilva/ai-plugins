package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
)

type ablationTrial struct {
	Task       string `json:"task"`
	Condition  string `json:"condition"`
	Replica    int    `json:"replica"`
	Correct    int    `json:"correctness"`
	Stress     int    `json:"stress"`
	Scope      int    `json:"scope"`
	Judge      int    `json:"judge"`
	Mandatory  bool   `json:"mandatory_pass"`
	Critical   bool   `json:"critical_regression"`
	Verified   bool   `json:"condition_verified"`
	Transcript bool   `json:"transcript_audited"`
	Blind      bool   `json:"blind_judge_verified"`
	Evidence   string `json:"evidence_sha256"`
	Tokens     *int64 `json:"tokens"`
}

type ablationInput struct {
	Plan   string          `json:"plan_sha256"`
	Tasks  []string        `json:"tasks"`
	Trials []ablationTrial `json:"trials"`
}

type ablationReport struct {
	Medians  map[string]map[string]int `json:"medians"`
	Eligible map[string]bool           `json:"eligible"`
	Selected string                    `json:"selected,omitempty"`
	Status   string                    `json:"status"`
	Warning  string                    `json:"warning"`
}

func scoreAblation(input ablationInput) (ablationReport, error) {
	out := ablationReport{
		Medians:  make(map[string]map[string]int),
		Eligible: map[string]bool{"A": true, "B": true, "C": true},
		Status:   "inconclusive",
		Warning:  "Submitted audit attestations are not independently verified; this report does not authorize deletion.",
	}
	if !checksHashPattern.MatchString(input.Plan) || len(input.Tasks) != 2 || len(input.Trials) != 18 {
		return out, errors.New("two preregistered tasks and exactly eighteen trials required")
	}
	tasks := make(map[string]bool)
	for _, task := range input.Tasks {
		if !nonempty(task) || tasks[task] {
			return out, errors.New("invalid task identity")
		}
		tasks[task] = true
		out.Medians[task] = make(map[string]int)
	}
	type slot struct {
		task, condition string
		replica         int
	}
	seen := make(map[slot]bool)
	evidence := make(map[string]bool)
	scores := make(map[string]map[string][]int)
	for _, row := range input.Trials {
		key := slot{row.Task, row.Condition, row.Replica}
		_, known := out.Eligible[row.Condition]
		if !tasks[row.Task] || !known || row.Replica < 1 || row.Replica > 3 || seen[key] ||
			!checksHashPattern.MatchString(row.Evidence) || evidence[row.Evidence] ||
			row.Correct < 0 || row.Correct > 4 || row.Stress < 0 || row.Stress > 2 ||
			row.Scope < 0 || row.Scope > 2 || row.Judge < 0 || row.Judge > 2 ||
			(row.Tokens != nil && (*row.Tokens < 0 || *row.Tokens > 12_000_000_000_000)) {
			return out, errors.New("invalid or duplicate trial")
		}
		seen[key], evidence[row.Evidence] = true, true
		if !row.Verified || !row.Transcript || !row.Blind {
			return out, errors.New("incomplete or contaminated experiment; no pruning decision")
		}
		if !row.Mandatory || row.Critical || row.Correct != 4 || row.Scope != 2 {
			out.Eligible[row.Condition] = false
		}
		if scores[row.Task] == nil {
			scores[row.Task] = make(map[string][]int)
		}
		scores[row.Task][row.Condition] = append(scores[row.Task][row.Condition], row.Correct+row.Stress+row.Scope+row.Judge)
	}
	for _, task := range input.Tasks {
		for _, condition := range []string{"A", "B", "C"} {
			values := scores[task][condition]
			if len(values) != 3 {
				return out, errors.New("missing trial")
			}
			sort.Ints(values)
			out.Medians[task][condition] = values[1]
		}
	}
	for _, larger := range []string{"C", "B", "A"} {
		if !out.Eligible[larger] {
			continue
		}
		if out.Selected == "" {
			out.Selected = larger
			continue
		}
		better, worse := false, false
		for _, task := range input.Tasks {
			delta := out.Medians[task][larger] - out.Medians[task][out.Selected]
			better = better || delta >= 2
			worse = worse || delta < 0
		}
		if better && !worse {
			out.Selected = larger
		}
	}
	if out.Selected != "" {
		out.Status = "candidate-selection"
	}
	return out, nil
}

func ablationScoreCommand(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: engineering ablation-score RESULTS.json")
	}
	var input ablationInput
	if err := readJSON(args[0], &input); err != nil {
		return err
	}
	out, err := scoreAblation(input)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(out)
}
