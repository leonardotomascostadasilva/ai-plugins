package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestLifecycle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "events.jsonl")
	start := time.Unix(1000, 0)
	for _, fixture := range []struct {
		provider string
		offset   time.Duration
		payload  string
	}{
		{"claude", 0, `{"hook_event_name":"SessionStart","session_id":"s","prompt":"private prompt"}`},
		{"claude", time.Second, `{"hook_event_name":"SubagentStart","session_id":"s","agent_id":"a","agent_type":"Explore"}`},
		{"claude", 2 * time.Second, `{"hook_event_name":"SubagentStart","session_id":"s","agent_id":"a","agent_type":"Explore"}`},
		{"codex", 3 * time.Second, `{"hook_event_name":"SubagentStart","session_id":"s","agent_id":"a","agent_type":"reviewer","model":"test-model"}`},
		{"claude", 5 * time.Second, `{"hook_event_name":"SubagentStop","session_id":"s","agent_id":"a","last_assistant_message":"private output"}`},
		{"claude", 8 * time.Second, `{"hook_event_name":"SessionEnd","session_id":"s"}`},
	} {
		if err := record(path, fixture.provider, "verify", strings.NewReader(fixture.payload), start.Add(fixture.offset)); err != nil {
			t.Fatal(err)
		}
	}
	log, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(log, []byte("private")) {
		t.Fatalf("private content was logged: %s", log)
	}
	var out bytes.Buffer
	if err := status(&out, bytes.NewReader(log), start.Add(10*time.Second)); err != nil {
		t.Fatal(err)
	}
	report := strings.Join(strings.Fields(out.String()), " ")
	for _, want := range []string{
		"claude s -- session verify -- 8s -- -- -- ended",
		"claude s a Explore verify -- 4s -- -- -- ended",
		"codex s a reviewer verify test-model 7s -- -- -- open",
		"Observed wall-clock span: 10s",
	} {
		if strings.Count(report, want) != 1 {
			t.Errorf("wanted one %q in %s", want, report)
		}
	}
}

func TestMissingEvents(t *testing.T) {
	log := strings.NewReader(`
{"provider":"codex","session_id":"s","agent_id":"a","hook_event_name":"SubagentStop","at":"2026-06-01T00:00:01Z"}
{"provider":"codex","session_id":"s","agent_id":"b","hook_event_name":"SubagentStart","at":"2026-06-01T00:00:00Z"}
{"provider":"codex","session_id":"s","hook_event_name":"SessionEnd","at":"2026-06-01T00:00:02Z"}
`)
	var out bytes.Buffer
	if err := status(&out, log, time.Date(2026, 6, 1, 0, 0, 10, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	report := strings.Join(strings.Fields(out.String()), " ")
	for _, want := range []string{"codex s a -- -- -- -- -- -- -- ended", "codex s b -- -- -- -- -- -- -- unknown", "Observed wall-clock span: 2s"} {
		if !strings.Contains(report, want) {
			t.Errorf("missing %q in %s", want, report)
		}
	}
}

func TestInvalidEventsAndIO(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "events.jsonl")
	if err := record(path, "claude", "", strings.NewReader(`{"hook_event_name":"SessionStart","session_id":"s"}`), time.Now()); !os.IsNotExist(err) {
		t.Fatalf("expected missing directory error, got %v", err)
	}
	for _, payload := range []string{"?", "{}", `{"hook_event_name":"SubagentStart","session_id":"s"}`} {
		if err := record(path, "claude", "", strings.NewReader(payload), time.Now()); err == nil || os.IsNotExist(err) {
			t.Errorf("expected payload rejection for %q, got %v", payload, err)
		}
	}
	if err := status(&bytes.Buffer{}, strings.NewReader("{"), time.Now()); err == nil {
		t.Error("corrupt log was accepted")
	}
}

func TestConcurrentAppend(t *testing.T) {
	path := filepath.Join(t.TempDir(), "events.jsonl")
	now := time.Now()
	var writers sync.WaitGroup
	for i := 0; i < 40; i++ {
		writers.Add(1)
		go func(id int) {
			defer writers.Done()
			input := strings.NewReader(fmt.Sprintf(`{"hook_event_name":"SessionStart","session_id":"session-%d"}`, id))
			if err := record(path, "codex", "", input, now); err != nil {
				t.Error(err)
			}
		}(i)
	}
	writers.Wait()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var out bytes.Buffer
	if err := status(&out, file, now); err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(out.String(), "session-"); got != 40 {
		t.Fatalf("reported %d of 40 sessions", got)
	}
}

func TestResumedSession(t *testing.T) {
	log := strings.NewReader(`
{"provider":"codex","session_id":"s","hook_event_name":"SessionStart","at":"2026-06-01T00:00:00Z"}
{"provider":"codex","session_id":"s","hook_event_name":"SessionEnd","at":"2026-06-01T00:00:02Z"}
{"provider":"codex","session_id":"s","hook_event_name":"SessionStart","source":"resume","at":"2026-06-01T00:00:05Z"}
{"provider":"codex","session_id":"s","agent_id":"a","hook_event_name":"SubagentStart","at":"2026-06-01T00:00:06Z"}
`)
	var out bytes.Buffer
	if err := status(&out, log, time.Date(2026, 6, 1, 0, 0, 10, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	report := strings.Join(strings.Fields(out.String()), " ")
	for _, want := range []string{"codex s -- session -- -- 5s -- -- -- open", "codex s a -- -- -- 4s -- -- -- open"} {
		if !strings.Contains(report, want) {
			t.Errorf("missing %q in %s", want, report)
		}
	}
}

func TestStages(t *testing.T) {
	path := filepath.Join(t.TempDir(), "events.jsonl")
	start := time.Unix(1000, 0)
	for _, fixture := range []struct {
		offset time.Duration
		kind   string
		args   []string
	}{
		{time.Second, "stage", []string{"refine"}},
		{4 * time.Second, "stage", []string{"implement"}},
		{9 * time.Second, "stage", []string{"verify"}},
		{10 * time.Second, "result", []string{"fail", "2", "tests", "failing"}},
		{12 * time.Second, "stage", []string{"implement"}},
		{15 * time.Second, "stage", []string{"verify"}},
		{16 * time.Second, "result", []string{"pass"}},
		{17 * time.Second, "stage", []string{"review"}},
	} {
		e, err := markEvent(fixture.kind, fixture.args, start.Add(fixture.offset))
		if err != nil {
			t.Fatal(err)
		}
		if err := appendEvent(path, e); err != nil {
			t.Fatal(err)
		}
	}
	for _, fixture := range []struct {
		offset  time.Duration
		payload string
	}{
		{0, `{"hook_event_name":"SessionStart","session_id":"s"}`},
		{5 * time.Second, `{"hook_event_name":"SubagentStart","session_id":"s","agent_id":"a","agent_type":"Explore"}`},
		{6 * time.Second, `{"hook_event_name":"SubagentStop","session_id":"s","agent_id":"a"}`},
		{18 * time.Second, `{"hook_event_name":"SubagentStart","session_id":"s","agent_id":"r","agent_type":"reviewer"}`},
	} {
		if err := record(path, "claude", "", strings.NewReader(fixture.payload), start.Add(fixture.offset)); err != nil {
			t.Fatal(err)
		}
	}
	log, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := status(&out, bytes.NewReader(log), start.Add(20*time.Second)); err != nil {
		t.Fatal(err)
	}
	report := strings.Join(strings.Fields(out.String()), " ")
	for _, want := range []string{
		"claude s -- session -- -- 20s -- -- -- open",
		"claude s a Explore implement -- 1s -- -- -- ended",
		"claude s r reviewer review -- 2s -- -- -- open",
		"STAGE ELAPSED IN CACHED OUT RESULT SUMMARY refine 3s -- -- -- -- -- implement 5s -- -- -- -- -- verify 3s -- -- -- fail 2 tests failing implement 3s -- -- -- -- -- verify 2s -- -- -- pass -- review 3s -- -- -- -- --",
		"Current stage: review",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("missing %q in %s", want, report)
		}
	}
}

func TestInvalidMarks(t *testing.T) {
	for _, args := range [][]string{{"stage"}, {"stage", "a", "b"}, {"result", "maybe"}, {"stage", strings.Repeat("x", 41)}} {
		if _, err := markEvent(args[0], args[1:], time.Now()); err == nil {
			t.Errorf("accepted %q", args)
		}
	}
	path := filepath.Join(t.TempDir(), "e.jsonl")
	forged := `{"hook_event_name":"Stage","session_id":"s","stage":"x"}`
	if err := record(path, "claude", "", strings.NewReader(forged), time.Now()); err == nil {
		t.Error("hook payload forged a stage mark")
	}
	smuggled := `{"hook_event_name":"SessionStart","session_id":"s","outcome":"pass","summary":"private summary"}`
	if err := record(path, "claude", "", strings.NewReader(smuggled), time.Now()); err != nil {
		t.Fatal(err)
	}
	if log, _ := os.ReadFile(path); bytes.Contains(log, []byte("private")) || bytes.Contains(log, []byte("outcome")) {
		t.Errorf("hook payload carried result fields: %s", log)
	}
	e, err := markEvent("result", []string{"pass", strings.Repeat("é", 200)}, time.Now())
	if err != nil || len([]rune(e.Summary)) != 120 {
		t.Errorf("summary not truncated: %v %d", err, len([]rune(e.Summary)))
	}
}

func TestTokenUsage(t *testing.T) {
	dir := t.TempDir()
	session := filepath.Join(dir, "s.jsonl")
	agent := filepath.Join(dir, "s", "subagents", "agent-r.jsonl")
	if err := os.MkdirAll(filepath.Dir(agent), 0o700); err != nil {
		t.Fatal(err)
	}
	line := func(at, id, model string, sidechain bool, in, write, read, out int) string {
		return fmt.Sprintf(`{"type":"assistant","isSidechain":%t,"timestamp":"2026-06-01T00:00:%sZ","message":{"id":%q,"model":%q,"content":[{"type":"text","text":"private reply"}],"usage":{"input_tokens":%d,"cache_creation_input_tokens":%d,"cache_read_input_tokens":%d,"output_tokens":%d}}}`,
			sidechain, at, id, model, in, write, read, out) + "\n"
	}
	transcript := `{"type":"user","timestamp":"2026-06-01T00:00:00Z","message":{"content":"private prompt"}}` + "\n" +
		// One response split over two lines counts once, with its last usage.
		line("01", "m1", "claude-opus", false, 10, 990, 0, 5) +
		line("01", "m1", "claude-opus", false, 10, 990, 0, 500) +
		// Sidechain lines belong to the subagent's own row.
		line("02", "x", "claude-opus", true, 7000, 0, 0, 7000) +
		line("11", "m2", "claude-opus", false, 1, 0, 2000, 300) +
		"{not json\n"
	if err := os.WriteFile(session, []byte(transcript), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(agent, []byte(line("12", "a1", "claude-sonnet", true, 2, 0, 3000, 40)), 0o600); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, "events.jsonl")
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	hook := func(provider, payload string, offset time.Duration) {
		t.Helper()
		if err := record(path, provider, "", strings.NewReader(payload), start.Add(offset)); err != nil {
			t.Fatal(err)
		}
	}
	mark := func(kind string, args []string, offset time.Duration) {
		t.Helper()
		e, err := markEvent(kind, args, start.Add(offset))
		if err != nil {
			t.Fatal(err)
		}
		if err := appendEvent(path, e); err != nil {
			t.Fatal(err)
		}
	}
	mark("stage", []string{"implement"}, 0)
	hook("claude", fmt.Sprintf(`{"hook_event_name":"SessionStart","session_id":"s","transcript_path":%q}`, session), 0)
	mark("stage", []string{"review"}, 10*time.Second)
	hook("claude", fmt.Sprintf(`{"hook_event_name":"SubagentStart","session_id":"s","agent_id":"r","agent_type":"reviewer","transcript_path":%q}`, session), 11*time.Second)
	hook("claude", fmt.Sprintf(`{"hook_event_name":"SubagentStop","session_id":"s","agent_id":"r","transcript_path":%q}`, session), 13*time.Second)
	// A session that shares the transcript, as after /clear, counts nothing twice.
	hook("claude", fmt.Sprintf(`{"hook_event_name":"SessionStart","session_id":"s2","transcript_path":%q}`, session), 14*time.Second)
	// Relative paths and Codex transcripts are not kept.
	hook("claude", `{"hook_event_name":"SubagentStart","session_id":"s","agent_id":"q","transcript_path":"s.jsonl"}`, 14*time.Second)
	hook("codex", fmt.Sprintf(`{"hook_event_name":"SessionStart","session_id":"c","transcript_path":%q}`, session), 14*time.Second)

	log, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(log, []byte("private")) || bytes.Count(log, []byte(`"transcript_path"`)) != 4 {
		t.Fatalf("unexpected log: %s", log)
	}
	var out bytes.Buffer
	if err := status(&out, bytes.NewReader(log), start.Add(20*time.Second)); err != nil {
		t.Fatal(err)
	}
	report := strings.Join(strings.Fields(out.String()), " ")
	for _, want := range []string{
		"claude s -- session implement claude-opus 20s 1.0k 2.0k 800 open",
		"claude s r reviewer review claude-sonnet 2s 2 3.0k 40 ended",
		"claude s q -- review -- 6s -- -- -- open",
		"claude s2 -- session review -- 6s -- -- -- open",
		"codex c -- session review -- 6s -- -- -- open",
		"Observed tokens (in, cached, out): 1.0k, 5.0k, 840",
		"implement 10s 1.0k 0 500 -- --",
		"review 10s 3 5.0k 340 -- --",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("missing %q in %s", want, report)
		}
	}
}
