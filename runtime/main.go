package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
)

var version = "dev"

type Options struct {
	File      string
	Task      string
	Evidence  string
	Candidate string
	Attempt   int
	Confirm   bool
}

func run(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "--version":
			fmt.Println(version)
			return nil
		case "evidence":
			return evidenceCommand(args[1:])
		case "delivery":
			return deliveryCommand(args[1:])
		case "fix":
			return fixCommand(args[1:])
		case "index":
			return indexCommand(args[1:])
		case "search":
			return searchCommand(args[1:])
		case "route":
			return routeCommand(args[1:])
		case "context":
			return contextCommand(args[1:])
		case "trx":
			return trxCommand(args[1:])
		case "autopilot":
			return autopilotCommand(args[1:])
		case "eval":
			return evalCommand(args[1:])
		case "metrics":
			return metricsCommand(args[1:])
		case "verify":
			return verifyCommand(args[1:])
		case "validate":
			if len(args) != 2 {
				return errors.New("usage: engineering validate REPOSITORY")
			}
			return validateRepository(args[1])
		case "install":
			if len(args) != 4 || args[1] != "codex" {
				return errors.New("usage: engineering install codex REPOSITORY PROJECT")
			}
			return installCodex(args[2], args[3])
		case "run":
			args = args[1:]
		}
	}

	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Println("engineering run PROJECT RUN ACTION [--file PATH --confirm --task ID --attempt N --evidence TEXT --candidate ID]")
		fmt.Println("engineering validate REPOSITORY")
		fmt.Println("engineering install codex REPOSITORY PROJECT")
		fmt.Println("engineering verify CONFIG --cwd PROJECT --execute [--timeout SECONDS] [--compact [--fail-fast]]")
		fmt.Println("engineering evidence PROJECT RUN")
		fmt.Println("engineering delivery PROJECT RUN prepare|publish|status [--confirm]")
		fmt.Println("engineering fix PROJECT RUN --language go|csharp --file PATH --confirm")
		fmt.Println("engineering index PROJECT [PREFIX]")
		fmt.Println("engineering search PROJECT LITERAL")
		fmt.Println("engineering route --risk simple|medium|high [--read-only] [--escalate]")
		fmt.Println("engineering context PROJECT RUN TASK")
		fmt.Println("engineering trx RESULT.trx")
		fmt.Println("engineering autopilot PROJECT RUN CONFIG --execute")
		fmt.Println("engineering eval CONFIG --cwd WORKSPACE --execute [--isolated]")
		fmt.Println("engineering metrics OBSERVATIONS.json")
		fmt.Println("engineering --version")
		return nil
	}

	if len(args) < 3 {
		return errors.New("usage: engineering PROJECT RUN ACTION [options]; use --help")
	}

	flags := flag.NewFlagSet(args[2], flag.ContinueOnError)
	flags.SetOutput(os.Stderr)

	var options Options
	flags.StringVar(&options.File, "file", "", "input file")
	flags.BoolVar(&options.Confirm, "confirm", false, "human confirmed")
	flags.StringVar(&options.Task, "task", "", "task ID")
	flags.IntVar(&options.Attempt, "attempt", -1, "attempt number")
	flags.StringVar(&options.Evidence, "evidence", "", "evidence")
	flags.StringVar(&options.Candidate, "candidate", "", "candidate ID")

	if err := flags.Parse(args[3:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected arguments")
	}

	result, err := execute(args[0], args[1], args[2], options)
	if err != nil {
		return err
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(result)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "BLOCKED:", err)
		os.Exit(1)
	}
}
