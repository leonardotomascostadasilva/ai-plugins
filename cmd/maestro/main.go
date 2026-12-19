package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"
	"time"
	"unicode"
)

const usage = "Set MAESTRO_LOG to a local JSONL path. Usage: maestro status [--watch] | maestro stage <name> | maestro result pass|fail|blocked [summary] | maestro hook claude|codex | maestro wrap | maestro run [--] <command> [args...] | maestro check [--approve | --only <id-prefix>] <file>"

type event struct {
	Kind     string `json:"hook_event_name"`
	Session  string `json:"session_id"`
	Agent    string `json:"agent_id,omitempty"`
	Name     string `json:"agent_type,omitempty"`
	Model    string `json:"model,omitempty"`
	Source   string `json:"source,omitempty"`
	Provider string `json:"provider"`
	Stage    string `json:"stage,omitempty"`
	Outcome  string `json:"outcome,omitempty"`
	Summary  string `json:"summary,omitempty"`
	// Transcript is the local path of the provider's own transcript. Only its
	// token usage is read, and only by status; no transcript content is logged.
	Transcript      string    `json:"transcript_path,omitempty"`
	AgentTranscript string    `json:"agent_transcript_path,omitempty"`
	At              time.Time `json:"at"`
}

func main() {
	args := os.Args[1:]
	path := os.Getenv("MAESTRO_LOG")
	if len(args) >= 1 && args[0] == "run" {
		command := args[1:]
		if len(command) > 0 && command[0] == "--" {
			command = command[1:]
		}
		os.Exit(run(os.Stdout, runDir(), command, time.Now))
	}
	if len(args) >= 1 && args[0] == "check" {
		o, err := parseCheckArgs(args[1:])
		if err != nil {
			fmt.Fprintln(os.Stderr, "maestro check:", err)
			fmt.Fprintln(os.Stderr, usage)
			os.Exit(checkBadCall)
		}
		record, err := approvalRecord()
		if err != nil {
			fmt.Fprintln(os.Stderr, "maestro check:", err)
			os.Exit(checkBadCall)
		}
		os.Exit(runChecks(os.Stdout, o, record, repoRoot(), runDir(), time.Now))
	}
	if len(args) == 2 && args[0] == "hook" {
		if path != "" {
			// A telemetry error must never affect provider execution or model context.
			_ = record(path, args[1], os.Getenv("MAESTRO_STAGE"), os.Stdin, time.Now())
		}
		return
	}
	if len(args) == 1 && args[0] == "wrap" {
		// A hook error must never block the command: it then runs unchanged.
		_ = wrap(os.Stdin, os.Stdout)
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
	e.Transcript, e.AgentTranscript = transcriptPath(e), ""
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
	samples    []sample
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
				e.Transcript = available(e.Transcript, row.Transcript)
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
					row.Transcript = available(row.Transcript, e.Transcript)
				}
			}
		}
	}

	sort.SliceStable(marks, func(i, j int) bool { return marks[i].At.Before(marks[j].At) })
	var all []sample
	counted := map[string]bool{}
	for _, row := range ordered {
		at := row.start
		if at.IsZero() {
			at = row.end
		}
		if row.Stage == "" {
			row.Stage = stageAt(marks, at)
		}
		if row.Transcript != "" {
			// A missing or unreadable transcript only leaves the counts empty.
			samples, _ := readUsage(row.Transcript, row.Agent == "")
			// Transcripts can overlap, for example after /clear: a response
			// counts once, in the first row that shows it.
			for _, x := range samples {
				if x.id != "" && counted[x.id] {
					continue
				}
				counted[x.id] = x.id != ""
				row.samples = append(row.samples, x)
			}
			all = append(all, row.samples...)
			if row.Model == "" {
				row.Model = lastModel(row.samples)
			}
		}
	}

	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprint(w, "MAESTRO\n\n")
	fmt.Fprintln(w, "PROVIDER\tSESSION\tAGENT\tNAME\tSTAGE\tMODEL\tELAPSED\tIN\tCACHED\tOUT\tLIFECYCLE")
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
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			row.Provider, display(row.Session), display(row.Agent), display(name),
			display(row.Stage), display(row.Model), elapsed, sum(row.samples, nil), state)
	}
	if !first.IsZero() && !last.Before(first) {
		fmt.Fprintf(w, "\nObserved wall-clock span: %s\n", last.Sub(first).Truncate(time.Second))
	}
	if len(all) > 0 {
		fmt.Fprintf(w, "Observed tokens (in, cached, out): %s\n", strings.ReplaceAll(sum(all, nil), "\t", ", "))
	}
	stages(w, marks, all, now)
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

func stages(w io.Writer, marks []event, samples []sample, now time.Time) {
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
	fmt.Fprint(w, "\nSTAGES\n\nSTAGE\tELAPSED\tIN\tCACHED\tOUT\tRESULT\tSUMMARY\n")
	for i, s := range segments {
		end := now
		next := time.Time{}
		if i+1 < len(segments) {
			end, next = segments[i+1].start, segments[i+1].start
		}
		elapsed := "--"
		if !end.Before(s.start) {
			elapsed = end.Sub(s.start).Truncate(time.Second).String()
		}
		// Usage belongs to the stage marked most recently before each response.
		in := func(x sample) bool {
			return !x.at.Before(s.start) && (next.IsZero() || x.at.Before(next))
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", display(s.stage), elapsed, sum(samples, in),
			display(s.outcome), display(s.summary))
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

// transcriptPath keeps the Claude transcript that holds this row's usage.
// Codex transcripts use another format and are not read.
func transcriptPath(e event) string {
	if e.Provider != "claude" {
		return ""
	}
	path := e.Transcript
	if e.Agent != "" {
		path = e.AgentTranscript
		if path == "" && strings.HasSuffix(e.Transcript, ".jsonl") {
			// Claude keeps a subagent's transcript beside the session's.
			path = filepath.Join(strings.TrimSuffix(e.Transcript, ".jsonl"), "subagents", "agent-"+e.Agent+".jsonl")
		}
	}
	if !filepath.IsAbs(path) || filepath.Ext(path) != ".jsonl" {
		return ""
	}
	return filepath.Clean(path)
}

// sample is the usage of one model response.
type sample struct {
	id                 string
	at                 time.Time
	model              string
	in, cached, output int64
}

type transcriptLine struct {
	Sidechain bool      `json:"isSidechain"`
	At        time.Time `json:"timestamp"`
	Message   struct {
		ID    string `json:"id"`
		Model string `json:"model"`
		Usage *struct {
			Input      int64 `json:"input_tokens"`
			CacheWrite int64 `json:"cache_creation_input_tokens"`
			CacheRead  int64 `json:"cache_read_input_tokens"`
			Output     int64 `json:"output_tokens"`
		} `json:"usage"`
	} `json:"message"`
}

type usageEntry struct {
	size    int64
	mod     time.Time
	samples []sample
}

// usageCache spares status --watch from re-reading unchanged transcripts.
var usageCache = map[[2]string]usageEntry{}

// readUsage returns the samples of a transcript, re-reading it only when its
// size or modification time changed.
func readUsage(path string, session bool) ([]sample, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	key := [2]string{path, fmt.Sprint(session)}
	if c, ok := usageCache[key]; ok && c.size == info.Size() && c.mod.Equal(info.ModTime()) {
		return c.samples, nil
	}
	samples, err := parseUsage(path, session)
	if err == nil {
		usageCache[key] = usageEntry{info.Size(), info.ModTime(), samples}
	}
	return samples, err
}

// parseUsage returns one sample per model response in a Claude transcript.
// A response written as several lines counts once, with its last usage.
// A session transcript skips sidechain lines, which subagent rows count.
func parseUsage(path string, session bool) ([]sample, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var samples []sample
	index := map[string]int{}
	reader := bufio.NewReaderSize(f, 1<<16)
	for {
		line, err := reader.ReadBytes('\n')
		// Only lines that carry usage are decoded; the rest are skipped unread.
		if len(line) > 0 && bytes.Contains(line, []byte(`"usage"`)) {
			var t transcriptLine
			if json.Unmarshal(line, &t) == nil && t.Message.Usage != nil && !(session && t.Sidechain) {
				u := t.Message.Usage
				x := sample{id: t.Message.ID, at: t.At, model: t.Message.Model,
					in: u.Input + u.CacheWrite, cached: u.CacheRead, output: u.Output}
				if i, seen := index[t.Message.ID]; seen && t.Message.ID != "" {
					x.at = samples[i].at
					samples[i] = x
				} else {
					index[t.Message.ID] = len(samples)
					samples = append(samples, x)
				}
			}
		}
		if err == io.EOF {
			return samples, nil
		}
		if err != nil {
			return samples, err
		}
	}
}

func lastModel(samples []sample) string {
	for i := len(samples) - 1; i >= 0; i-- {
		if samples[i].model != "" && !strings.HasPrefix(samples[i].model, "<") {
			return samples[i].model
		}
	}
	return ""
}

// sum renders the in, cached and out totals of the samples that keep accepts,
// tab-separated, or dashes when there are none.
func sum(samples []sample, keep func(sample) bool) string {
	var in, cached, output int64
	n := 0
	for _, x := range samples {
		if keep == nil || keep(x) {
			in, cached, output, n = in+x.in, cached+x.cached, output+x.output, n+1
		}
	}
	if n == 0 {
		return "--\t--\t--"
	}
	return compact(in) + "\t" + compact(cached) + "\t" + compact(output)
}

func compact(n int64) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 1_000:
		return fmt.Sprintf("%.1fk", float64(n)/1e3)
	}
	return fmt.Sprint(n)
}
