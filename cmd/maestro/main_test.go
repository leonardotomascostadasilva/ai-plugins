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
		"claude s -- session verify -- 8s ended",
		"claude s a Explore verify -- 4s ended",
		"codex s a reviewer verify test-model 7s open",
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
	for _, want := range []string{"codex s a -- -- -- -- ended", "codex s b -- -- -- -- unknown", "Observed wall-clock span: 2s"} {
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
	for _, want := range []string{"codex s -- session -- -- 5s open", "codex s a -- -- -- 4s open"} {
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
		"claude s -- session -- -- 20s open",
		"claude s a Explore implement -- 1s ended",
		"claude s r reviewer review -- 2s open",
		"STAGE ELAPSED RESULT SUMMARY refine 3s -- -- implement 5s -- -- verify 3s fail 2 tests failing implement 3s -- -- verify 2s pass -- review 3s -- --",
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
