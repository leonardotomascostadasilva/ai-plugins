package main

import (
	"encoding/json"
	"errors"
	"flag"
	"os"
)

type routePlan struct {
	Risk  string   `json:"risk"`
	Roles []string `json:"roles"`
	Gate  bool     `json:"deterministic_gate"`
}

func selectRoute(risk string, readOnly, escalate bool) (routePlan, error) {
	if risk != "simple" && risk != "medium" && risk != "high" {
		return routePlan{}, errors.New("risk must be simple, medium or high")
	}
	if escalate {
		risk = "high"
	}
	if readOnly {
		return routePlan{Risk: risk, Roles: []string{}}, nil
	}
	result := routePlan{Risk: risk, Gate: true}
	switch risk {
	case "simple":
		result.Roles = []string{"implementer", "verifier"}
	case "medium":
		result.Roles = []string{"planner", "implementer", "reviewer", "verifier"}
	case "high":
		result.Roles = []string{"explorer", "requirements", "planner", "implementer", "reviewer", "verifier"}
	}
	return result, nil
}

func routeCommand(args []string) error {
	flags := flag.NewFlagSet("route", flag.ContinueOnError)
	risk := flags.String("risk", "high", "declared risk")
	readOnly := flags.Bool("read-only", false, "no implementation")
	escalate := flags.Bool("escalate", false, "uncertain, security, distributed state or contract change")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected arguments")
	}
	plan, err := selectRoute(*risk, *readOnly, *escalate)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(plan)
}
