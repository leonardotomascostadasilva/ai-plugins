package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
	"time"
	"unicode"
)

type event struct {
	Kind     string    `json:"hook_event_name"`
	Session  string    `json:"session_id"`
	Agent    string    `json:"agent_id,omitempty"`
	Name     string    `json:"agent_type,omitempty"`
	Model    string    `json:"model,omitempty"`
	Source   string    `json:"source,omitempty"`
	Provider string    `json:"provider"`
	Stage    string    `json:"stage,omitempty"`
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
	if len(args) == 1 && args[0] == "status" && path != "" {
		f, err := os.Open(path)
		if err == nil {
			defer f.Close()
			err = status(os.Stdout, f, time.Now())
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	fmt.Fprintln(os.Stderr, "Set MAESTRO_LOG to a local JSONL path. Usage: maestro status | maestro hook claude|codex")
	os.Exit(2)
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
	if e.Kind != "SessionStart" || e.Source != "resume" {
		e.Source = ""
	}
	if !e.valid() {
		return fmt.Errorf("incomplete or unsupported lifecycle event")
	}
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
	return w.Flush()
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
