package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
)

type usageObservation struct {
	ID           string `json:"id"`
	Provider     string `json:"provider"`
	Model        string `json:"model"`
	Scenario     string `json:"scenario"`
	Variant      string `json:"variant"`
	Accepted     bool   `json:"accepted"`
	InputTokens  *int64 `json:"input_tokens"`
	OutputTokens *int64 `json:"output_tokens"`
}

type usageGroup struct {
	Provider     string   `json:"provider"`
	Model        string   `json:"model"`
	Scenario     string   `json:"scenario"`
	Variant      string   `json:"variant"`
	Runs         int      `json:"runs"`
	Accepted     int      `json:"accepted"`
	Measured     int      `json:"measured"`
	MedianTokens *float64 `json:"median_tokens"`
	totals       []int64
}

func summarizeUsage(observations []usageObservation) ([]usageGroup, error) {
	if len(observations) == 0 {
		return nil, errors.New("observations required")
	}
	groups := make(map[[4]string]*usageGroup)
	seen := make(map[string]bool)
	for _, row := range observations {
		if !nonempty(row.ID) || seen[row.ID] || !nonempty(row.Provider) || !nonempty(row.Model) || !nonempty(row.Scenario) || !nonempty(row.Variant) {
			return nil, errors.New("missing observation identity or duplicate ID")
		}
		seen[row.ID] = true
		for _, value := range []*int64{row.InputTokens, row.OutputTokens} {
			if value != nil && (*value < 0 || *value > 1_000_000_000_000) {
				return nil, errors.New("token count out of range")
			}
		}
		key := [4]string{row.Provider, row.Model, row.Scenario, row.Variant}
		group := groups[key]
		if group == nil {
			group = &usageGroup{Provider: row.Provider, Model: row.Model, Scenario: row.Scenario, Variant: row.Variant}
			groups[key] = group
		}
		group.Runs++
		if row.Accepted {
			group.Accepted++
		}
		if row.InputTokens != nil && row.OutputTokens != nil {
			group.Measured++
			group.totals = append(group.totals, *row.InputTokens+*row.OutputTokens)
		}
	}
	result := make([]usageGroup, 0, len(groups))
	for _, group := range groups {
		sort.Slice(group.totals, func(i, j int) bool { return group.totals[i] < group.totals[j] })
		if size := len(group.totals); size > 0 {
			median := float64(group.totals[size/2])
			if size%2 == 0 {
				median = (median + float64(group.totals[size/2-1])) / 2
			}
			group.MedianTokens = &median
		}
		result = append(result, *group)
	}
	sort.Slice(result, func(i, j int) bool {
		a, b := result[i], result[j]
		return fmt.Sprint([]string{a.Provider, a.Model, a.Scenario, a.Variant}) < fmt.Sprint([]string{b.Provider, b.Model, b.Scenario, b.Variant})
	})
	return result, nil
}

func metricsCommand(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: engineering metrics OBSERVATIONS.json")
	}
	var observations []usageObservation
	if err := readJSON(args[0], &observations); err != nil {
		return err
	}
	result, err := summarizeUsage(observations)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}
