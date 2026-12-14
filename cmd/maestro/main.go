package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sort"
	"strings"
	"text/tabwriter"
	"time"
	"unicode"
)

const usage = "Set MAESTRO_LOG to a local JSONL path. Usage: maestro status [--watch] | maestro stage <name> | maestro result pass|fail|blocked [summary] | maestro hook claude|codex"

type event struct {
	Kind     string    `json:"hook_event_name"`
	Session  string    `json:"session_id"`
	Agent    string    `json:"agent_id,omitempty"`
	Name     string    `json:"agent_type,omitempty"`
	Model    string    `json:"model,omitempty"`
	Source   string    `json:"source,omitempty"`
	Provider string    `json:"provider"`
	Stage    string    `json:"stage,omitempty"`
	Outcome  string    `json:"outcome,omitempty"`
	Summary  string    `json:"summary,omitempty"`
	At       time.Time `json:"at"`
}

func main() {
	args := os.Args[1:]
	path := os.Getenv("MAESTRO_LOG")
	if len(args) == 2 && args[0] == "hook" {
		if path != "" {
			// A telemetry error must never affect provider execution or model context.
			_ = record(path, args[1], os.Getenv("MAESTRO_STAGE"), os.Stdin, time.Now())
		}
		return
	}
	if len(args) >= 2 && (args[0] == "stage" || args[0] == "result") {
		e, err := markEvent(args[0], args[1:], time.Now())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			fmt.Fprintln(os.Stderr, usage)
			os.Exit(2)
		}
		if path != "" {
			// Stage marks are best effort, like lifecycle hooks.
			if err := appendEvent(path, e); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}
		return
	}
	if len(args) >= 1 && args[0] == "status" && path != "" {
		var err error
		switch {
		case len(args) == 1:
			err = statusFile(os.Stdout, path)
		case len(args) == 2 && args[1] == "--watch":
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
			defer stop()
			err = watch(ctx, os.Stdout, path, 2*time.Second)
		default:
			err = fmt.Errorf("unknown status option")
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	fmt.Fprintln(os.Stderr, usage)
	os.Exit(2)
}

func statusFile(out io.Writer, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return status(out, f, time.Now())
}

func watch(ctx context.Context, out io.Writer, path string, interval time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		fmt.Fprint(out, "\033[H\033[2J")
		// A hook may be mid-append; report and keep polling instead of exiting.
		if err := statusFile(out, path); err != nil && !os.IsNotExist(err) {
			fmt.Fprintln(out, err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func markEvent(kind string, args []string, now time.Time) (event, error) {
	e := event{Provider: "maestro", At: now.UTC()}
	switch kind {
	case "stage":
		if len(args) != 1 {
			return e, fmt.Errorf("stage takes one name")
		}
		e.Kind, e.Stage = "Stage", args[0]
	case "result":
		e.Kind, e.Outcome = "Result", args[0]
		summary := []rune(strings.Join(args[1:], " "))
		if len(summary) > 120 {
			summary = summary[:120]
		}
		e.Summary = string(summary)
	}
	if !e.valid() {
		return e, fmt.Errorf("invalid %s", kind)
	}
	return e, nil
}

func record(path, provider, stage string, input io.Reader, now time.Time) error {
	if provider != "claude" && provider != "codex" {
		return fmt.Errorf("unknown provider")
	}
	var e event
	if err := json.NewDecoder(io.LimitReader(input, 1<<20)).Decode(&e); err != nil {
		return err
	}
	e.Provider, e.Stage, e.At = provider, stage, now.UTC()
	e.Outcome, e.Summary = "", ""
	if e.Kind != "SessionStart" || e.Source != "resume" {
		e.Source = ""
	}
	if !e.valid() || e.Provider == "maestro" {
		return fmt.Errorf("incomplete or unsupported lifecycle event")
	}
	return appendEvent(path, e)
}

func appendEvent(path string, e event) error {
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(data, '\n'))
	return err
}

func (e event) valid() bool {
	switch e.Kind {
	case "Stage":
		return e.Provider == "maestro" && !e.At.IsZero() && e.Stage != "" && len(e.Stage) <= 40
	case "Result":
		return e.Provider == "maestro" && !e.At.IsZero() &&
			(e.Outcome == "pass" || e.Outcome == "fail" || e.Outcome == "blocked")
	}
	if e.Session == "" || e.At.IsZero() || (e.Provider != "claude" && e.Provider != "codex") {
		return false
	}
	switch e.Kind {
	case "SessionStart", "SessionEnd":
		return e.Agent == ""
	case "SubagentStart", "SubagentStop":
		return e.Agent != ""
	default:
		return false
	}
}

type activity struct {
	event
	start, end time.Time
	resume     time.Time
}

func status(out io.Writer, log io.Reader, now time.Time) error {
	activities := map[[3]string]*activity{}
	var ordered []*activity
	var marks []event
	decoder := json.NewDecoder(log)
	for {
		var e event
		if err := decoder.Decode(&e); err != nil {
			if err == io.EOF {
				break
			}
			return fmt.Errorf("invalid telemetry log: %w", err)
		}
		if !e.valid() {
			return fmt.Errorf("invalid lifecycle event in telemetry log")
		}
		if e.Provider == "maestro" {
			marks = append(marks, e)
			continue
		}
		key := [3]string{e.Provider, e.Session, e.Agent}
		row := activities[key]
		if row == nil {
			row = &activity{}
			activities[key] = row
			ordered = append(ordered, row)
		}
		switch e.Kind {
		case "SessionStart", "SubagentStart":
			if e.Source == "resume" && e.At.After(row.resume) {
				row.resume = e.At
			}
			if row.start.IsZero() || e.At.Before(row.start) {
				row.start = e.At
				// Use the start event's identity while retaining end-only metadata.
				e.Name = available(e.Name, row.Name)
				e.Model = available(e.Model, row.Model)
				e.Stage = available(e.Stage, row.Stage)
				row.event = e
			}
		case "SessionEnd", "SubagentStop":
			if e.At.After(row.end) {
				row.end = e.At
				if row.start.IsZero() {
					row.event = e
				} else {
					row.Name = available(row.Name, e.Name)
					row.Model = available(row.Model, e.Model)
					row.Stage = available(row.Stage, e.Stage)
				}
			}
		}
	}

	sort.SliceStable(marks, func(i, j int) bool { return marks[i].At.Before(marks[j].At) })
	for _, row := range ordered {
		at := row.start
		if at.IsZero() {
			at = row.end
		}
		if row.Stage == "" {
			row.Stage = stageAt(marks, at)
		}
	}

	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprint(w, "MAESTRO\n\n")
	fmt.Fprintln(w, "PROVIDER\tSESSION\tAGENT\tNAME\tSTAGE\tMODEL\tELAPSED\tLIFECYCLE")
	var first, last time.Time
	for _, row := range ordered {
		currentStart := row.start
		if row.resume.After(currentStart) {
			currentStart = row.resume
		}
		state, elapsed, end := "open", "--", now
		if !row.end.IsZero() && !row.end.Before(currentStart) {
			state, end = "ended", row.end
		} else if row.Agent != "" {
			parent := activities[[3]string{row.Provider, row.Session, ""}]
			if parent != nil && !parent.end.IsZero() && !parent.end.Before(currentStart) {
				state, end = "unknown", time.Time{}
			}
		}
		if !currentStart.IsZero() && !end.Before(currentStart) {
			elapsed = end.Sub(currentStart).Truncate(time.Second).String()
		}
		if !row.start.IsZero() && (first.IsZero() || row.start.Before(first)) {
			first = row.start
		}
		if end.After(last) {
			last = end
		}
		name := row.Name
		if row.Agent == "" {
			name = "session"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			row.Provider, display(row.Session), display(row.Agent), display(name),
			display(row.Stage), display(row.Model), elapsed, state)
	}
	if !first.IsZero() && !last.Before(first) {
		fmt.Fprintf(w, "\nObserved wall-clock span: %s\n", last.Sub(first).Truncate(time.Second))
	}
	stages(w, marks, now)
	return w.Flush()
}

// stageAt returns the stage marked most recently at or before t.
func stageAt(marks []event, t time.Time) string {
	stage := ""
	for _, m := range marks {
		if m.Kind == "Stage" && !m.At.After(t) {
			stage = m.Stage
		}
	}
	return stage
}

func stages(w io.Writer, marks []event, now time.Time) {
	var current *event
	type segment struct {
		stage, outcome, summary string
		start                   time.Time
	}
	var segments []segment
	for i := range marks {
		m := marks[i]
		switch {
		case m.Kind == "Stage":
			segments = append(segments, segment{stage: m.Stage, start: m.At})
			current = &marks[i]
		case len(segments) > 0:
			last := &segments[len(segments)-1]
			last.outcome, last.summary = m.Outcome, m.Summary
		}
	}
	if current == nil {
		return
	}
	fmt.Fprint(w, "\nSTAGES\n\nSTAGE\tELAPSED\tRESULT\tSUMMARY\n")
	for i, s := range segments {
		end := now
		if i+1 < len(segments) {
			end = segments[i+1].start
		}
		elapsed := "--"
		if !end.Before(s.start) {
			elapsed = end.Sub(s.start).Truncate(time.Second).String()
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", display(s.stage), elapsed, display(s.outcome), display(s.summary))
	}
	fmt.Fprintf(w, "\nCurrent stage: %s\n", display(current.Stage))
}

func available(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func display(value string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return ' '
		}
		return r
	}, available(value, "--"))
}
