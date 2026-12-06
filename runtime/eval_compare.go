package main

import (
	"encoding/json"
	"errors"
	"os"
)

type evalComparison struct {
	Scenario         string   `json:"scenario"`
	Provider         string   `json:"provider"`
	Model            string   `json:"model"`
	Revision         string   `json:"revision"`
	BaselineAccepted bool     `json:"baseline_accepted"`
	PstackAccepted   bool     `json:"pstack_accepted"`
	BaselineAttempts int      `json:"baseline_attempts"`
	PstackAttempts   int      `json:"pstack_attempts"`
	BaselineTokens   *int64   `json:"baseline_tokens"`
	PstackTokens     *int64   `json:"pstack_tokens"`
	TokenDeltaPct    *float64 `json:"observed_token_delta_pct,omitempty"`
	Provenance       string   `json:"provenance"`
}

func compareEvaluations(a, b evalResult) (evalComparison, error) {
	if a.Variant != "baseline" || b.Variant != "pstack" ||
		!deliverySHAPattern.MatchString(a.Revision) || a.Revision != b.Revision ||
		!nonempty(a.Scenario) || a.Scenario != b.Scenario ||
		!nonempty(a.Model) || a.Model != b.Model ||
		(a.Provider != "codex" && a.Provider != "claude") || a.Provider != b.Provider {
		return evalComparison{}, errors.New("matching isolated baseline and pstack results required")
	}
	for _, r := range []evalResult{a, b} {
		if len(r.Attempts) == 0 || len(r.Attempts) > maxRepairAttempts+1 {
			return evalComparison{}, errors.New("invalid attempt count")
		}
		if r.Tokens != nil && (*r.Tokens < 0 || *r.Tokens > 12_000_000_000_000) {
			return evalComparison{}, errors.New("invalid token total")
		}
		if r.Accepted {
			if len(r.Checks) == 0 {
				return evalComparison{}, errors.New("accepted result lacks checks")
			}
			for _, check := range r.Checks {
				if check.Status != "PASS" {
					return evalComparison{}, errors.New("accepted result contains non-passing checks")
				}
			}
		}
	}
	out := evalComparison{
		Scenario: a.Scenario, Provider: a.Provider, Model: a.Model, Revision: a.Revision,
		BaselineAccepted: a.Accepted, PstackAccepted: b.Accepted,
		BaselineAttempts: len(a.Attempts), PstackAttempts: len(b.Attempts),
		BaselineTokens: a.Tokens, PstackTokens: b.Tokens,
		Provenance: "UNVERIFIED: supplied result files do not prove plugin activation or matched experimental conditions",
	}
	if a.Accepted && b.Accepted && a.Tokens != nil && b.Tokens != nil && *a.Tokens > 0 {
		delta := 100 * (float64(*b.Tokens) - float64(*a.Tokens)) / float64(*a.Tokens)
		out.TokenDeltaPct = &delta
	}
	return out, nil
}

func evalCompareCommand(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: engineering eval-compare BASELINE.json PSTACK.json")
	}
	var a, b evalResult
	if err := readJSON(args[0], &a); err != nil {
		return err
	}
	if err := readJSON(args[1], &b); err != nil {
		return err
	}
	out, err := compareEvaluations(a, b)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(out)
}
