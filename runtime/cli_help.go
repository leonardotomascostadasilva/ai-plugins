package main

import (
	"fmt"
	"io"
	"strings"
)

type cliHelpEntry struct {
	usage   string
	example string
}

var cliHelpEntries = []cliHelpEntry{
	{"engineering garden-scan PROJECT OWNER/REPO --execute [--ack NUMBER:BASE:HEAD]", "engineering garden-scan . owner/repo --execute"},
	{"engineering learning PROJECT inspect SOURCE... | record REVIEW_SHA256 --confirm SOURCE...", "engineering learning . inspect transcript.txt"},
	{"engineering garden PROJECT RUN CONFIG --execute", "engineering garden . counter garden.json --execute"},
	{"engineering ablation-score RESULTS.json", "engineering ablation-score results.json"},
	{"engineering eval-compare BASELINE.json PSTACK.json", "engineering eval-compare baseline.json pstack.json"},
	{"engineering compatibility PROJECT", "engineering compatibility ."},
	{"engineering orchestrate PROJECT RUN", "engineering orchestrate . counter"},
	{"engineering orchestrate PROJECT RUN implement --file CONFIG --provider NAME --model MODEL --execute", "engineering orchestrate . counter implement --file tdd.json --provider claude --model sonnet --execute"},
	{"engineering orchestrate PROJECT RUN investigate|review --provider NAME --model MODEL --execute", "engineering orchestrate . counter investigate --provider claude --model sonnet --execute"},
	{"engineering run PROJECT RUN ACTION [--file PATH --confirm --task ID --attempt N --evidence TEXT --candidate ID]", "engineering run . counter status"},
	{"engineering validate REPOSITORY", "engineering validate .."},
	{"engineering install codex REPOSITORY PROJECT", "engineering install codex /path/to/plugins /path/to/project"},
	{"engineering verify CONFIG --cwd PROJECT --execute [--timeout SECONDS] [--compact [--fail-fast]]", "engineering verify checks.json --cwd . --execute --compact --fail-fast"},
	{"engineering evidence PROJECT RUN", "engineering evidence . counter"},
	{"engineering fix PROJECT RUN --language go|csharp --file PATH --confirm", "engineering fix . counter --language go --file fix.json --confirm"},
	{"engineering index PROJECT [PREFIX]", "engineering index ."},
	{"engineering search PROJECT LITERAL", "engineering search . FindOneAndUpdate"},
	{"engineering route --risk simple|medium|high [--read-only] [--escalate]", "engineering route --risk medium"},
	{"engineering context PROJECT RUN TASK", "engineering context . counter fix"},
	{"engineering trx RESULT.trx", "engineering trx results.trx"},
	{"engineering autopilot PROJECT RUN CONFIG --execute", "engineering autopilot . counter config.json --execute"},
	{"engineering eval CONFIG --cwd WORKSPACE --execute [--isolated] [--evidence-dir NEW_DIR]", "engineering eval scenarios.json --cwd . --execute --isolated"},
	{"engineering metrics OBSERVATIONS.json", "engineering metrics observations.json"},
	{"engineering --version", "engineering --version"},
}

func printCLIHelp(w io.Writer, args []string) bool {
	if len(args) == 1 && isHelp(args[0]) {
		fmt.Fprintln(w, "engineering: local verification, evidence and workflow tools")
		for _, entry := range cliHelpEntries {
			fmt.Fprintln(w, entry.usage)
		}
		fmt.Fprintln(w, "Use engineering COMMAND --help for an example.")
		return true
	}
	if len(args) != 2 || !isHelp(args[1]) {
		return false
	}
	found := false
	for _, entry := range cliHelpEntries {
		if strings.Fields(entry.usage)[1] == args[0] {
			fmt.Fprintln(w, entry.usage)
			fmt.Fprintln(w, "Example:", entry.example)
			found = true
		}
	}
	return found
}

func isHelp(arg string) bool {
	return arg == "--help" || arg == "-h"
}
