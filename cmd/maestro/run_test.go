package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDigest(t *testing.T) {
	var lines []string
	for i := 0; i < 100; i++ {
		lines = append(lines, fmt.Sprintf("noise %d", i))
	}
	lines = append(lines, "  0 Error(s)", "  Failed Tests.Retry", "   Assert.Equal() Failure", "   at Tests.cs:line 14", "context gone")
	for i := 0; i < 50; i++ {
		lines = append(lines, fmt.Sprintf("tail %d", i))
	}
	lines = append(lines, "Failed!  - Failed: 1, Passed: 41, Total: 42")

	failed := strings.Join(digest(lines, false), "\n")
	for _, want := range []string{"Failed Tests.Retry", "Assert.Equal() Failure", "at Tests.cs:line 14", "tail 49", "Failed!  - Failed: 1", "  ..."} {
		if !strings.Contains(failed, want) {
			t.Errorf("failure digest lacks %q:\n%s", want, failed)
		}
	}
	for _, unwanted := range []string{"noise 50", "tail 10"} {
		if strings.Contains(failed, unwanted) {
			t.Errorf("failure digest keeps %q:\n%s", unwanted, failed)
		}
	}
	if got := len(digest(lines, false)); got > 30 {
		t.Errorf("failure digest has %d lines", got)
	}

	passed := digest(lines, true)
	if strings.Join(passed, "|") != "  0 Error(s)|  Failed Tests.Retry|  ...|Failed!  - Failed: 1, Passed: 41, Total: 42" {
		t.Errorf("success digest should keep only summaries, got %q", passed)
	}
	if got := digest([]string{"a", "b", "c", "d"}, true); strings.Join(got, ",") != "b,c,d" {
		t.Errorf("success without summaries should keep the tail, got %q", got)
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	clock := time.Unix(1000, 0)
	now := func() time.Time { clock = clock.Add(time.Second); return clock }
	var out bytes.Buffer
	code := run(&out, dir, []string{"sh", "-c", `printf '\033[31mERROR boom\033[0m\nline\n'; echo err >&2; exit 3`}, now)
	if code != 3 {
		t.Fatalf("exit code %d, want 3", code)
	}
	report := out.String()
	if !strings.Contains(report, "ERROR boom") || strings.Contains(report, "\033[") {
		t.Errorf("digest should keep the error without colour codes:\n%s", report)
	}
	if !strings.Contains(report, "maestro run: exit 3 in 1s; full output (3 lines): "+dir) {
		t.Errorf("missing footer:\n%s", report)
	}
	logs, _ := filepath.Glob(filepath.Join(dir, "*-sh-*.log"))
	if len(logs) != 1 {
		t.Fatalf("want one log, got %v", logs)
	}
	if data, _ := os.ReadFile(logs[0]); !strings.Contains(string(data), "err\n") {
		t.Errorf("log should hold stderr too: %q", data)
	}

	out.Reset()
	if code := run(&out, dir, []string{filepath.Join(dir, "missing")}, now); code != 127 {
		t.Errorf("missing command exit %d, want 127", code)
	}
	if code := run(&out, dir, nil, now); code != 2 {
		t.Errorf("empty command exit %d, want 2", code)
	}
}

func TestDigestKeepsTheKeyLine(t *testing.T) {
	pad := func(lines ...string) []string {
		var out []string
		for i := 0; i < 40; i++ {
			out = append(out, fmt.Sprintf("noise %d", i))
		}
		out = append(out, lines...)
		for i := 0; i < 40; i++ {
			out = append(out, fmt.Sprintf("PASS src/other%d.test.js", i))
		}
		return out
	}
	for name, c := range map[string]struct {
		lines []string
		want  string
	}{
		"jest": {pad("FAIL src/sum.test.js", "  ● sum › adds", "", "    expect(received)", "", "    Received: undefined", "",
			"    TypeError: sum is not a function"), "TypeError: sum is not a function"},
		"go":     {pad("--- FAIL: TestAdd (0.00s)", "    a_test.go:12: got 1, want 2"), "a_test.go:12: got 1, want 2"},
		"pytest": {pad("    def test_add():", ">       assert add(1, 1) == 3", "E       assert 2 == 3"), "E       assert 2 == 3"},
		"dotnet": {pad("Program.cs(3,10): error CS1002: ; expected [App.csproj]"), "error CS1002"},
		"csharp": {pad("  System.NullReferenceException : Object reference not set"), "NullReferenceException"},
	} {
		if got := strings.Join(digest(c.lines, false), "\n"); !strings.Contains(got, c.want) {
			t.Errorf("%s digest lacks %q:\n%s", name, c.want, got)
		}
	}
	if got := digest([]string{"Build FAILED.", "    1 Warning(s)", "    2 Error(s)", "x", "y", "z"}, true); strings.Join(got, ",") != "Build FAILED.,    1 Warning(s),    2 Error(s)" {
		t.Errorf("MSBuild counts should be summaries, got %q", got)
	}
	long := strings.Repeat("x", 600) + " error at the end"
	if got := digest([]string{long}, false); len(got) != 1 || !strings.HasSuffix(got[0], " [cut]") {
		t.Errorf("a long error line should match and print cut, got %q", got)
	}
}

func TestRunExitCodesAndLogs(t *testing.T) {
	dir := t.TempDir()
	at := time.Unix(1000, 0)
	still := func() time.Time { return at }
	var out bytes.Buffer
	if code := run(&out, dir, []string{"sh", "-c", "kill -TERM $$"}, still); code != 143 {
		t.Errorf("signal exit %d, want 143", code)
	}
	script := filepath.Join(dir, "not-executable")
	if err := os.WriteFile(script, []byte("echo hi\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := run(&out, dir, []string{script}, still); code != 126 {
		t.Errorf("non-executable exit %d, want 126", code)
	}
	// Runs in the same millisecond keep separate logs, and old logs are pruned.
	for i := 0; i < keepLogs+5; i++ {
		if code := run(&out, dir, []string{"true"}, still); code != 0 {
			t.Fatalf("run %d exit %d", i, code)
		}
	}
	logs, _ := filepath.Glob(filepath.Join(dir, "*.log"))
	if len(logs) != keepLogs {
		t.Errorf("kept %d logs, want %d", len(logs), keepLogs)
	}
}

func TestDigestPrefersRealFailuresOverLogNoise(t *testing.T) {
	var lines []string
	for i := 0; i < 150; i++ {
		lines = append(lines, fmt.Sprintf("test_case_%03d ... ok", i),
			fmt.Sprintf("ERROR:billing:ERROR negative item -1 at index %d", i%3),
			"WARNING:billing:legacy tax table in use; ERROR rate fallback=0.0")
	}
	lines = append(lines, "ERROR: test_crash (tests.test_legacy.TestRounding.test_crash)",
		"Traceback (most recent call last):")
	for i := 0; i < 12; i++ {
		lines = append(lines, `  File "billing/core.py", line 9, in _layer`, "    return _layer(n - 1, v)")
	}
	lines = append(lines, `  File "billing/core.py", line 13, in invoice_total`, "    if it < 0:",
		"TypeError: '<' not supported between instances of 'str' and 'int'")
	for i := 0; i < 30; i++ {
		lines = append(lines, fmt.Sprintf("trailer %d", i))
	}

	got := digest(lines, false)
	text := strings.Join(got, "\n")
	for _, want := range []string{"ERROR: test_crash", "Traceback", "line 13, in invoice_total", "TypeError: '<'", "ERROR negative item"} {
		if !strings.Contains(text, want) {
			t.Errorf("digest lacks %q:\n%s", want, text)
		}
	}
	// Only context lines around a block repeat it; the old digest showed dozens.
	if n := strings.Count(text, "ERROR negative item"); n > 4 {
		t.Errorf("repeated log noise shown %d times:\n%s", n, text)
	}
	if len(got) > 60 {
		t.Errorf("digest has %d lines:\n%s", len(got), text)
	}
}

func TestDigestKeepsEveryRepeatedCompilerError(t *testing.T) {
	var noise []string
	for i := 0; i < 100; i++ {
		noise = append(noise, fmt.Sprintf("WARN retry %d: java.net.ConnectException", i))
	}
	for name, c := range map[string]struct {
		lines []string
		want  []string
	}{
		"cargo": {[]string{"error[E0308]: mismatched types", " --> src/main.rs:3:5", "x", "x", "x", "x", "x",
			"error[E0308]: mismatched types", " --> src/lib.rs:3:5"}, []string{"src/main.rs", "src/lib.rs"}},
		"rust test": {[]string{"thread 'a' panicked at src/lib.rs:4:5:", "assertion `left == right` failed", "  left: 1", " right: 2", "x", "x", "x",
			"thread 'b' panicked at src/lib.rs:9:5:", "assertion `left == right` failed", "  left: 7", " right: 8"}, []string{"left: 1", "left: 7"}},
		"eslint": {[]string{"/app/a.js", "  10:5  error  'x' is not defined  no-undef", "x", "x", "x", "x", "x", "/app/b.js",
			"  10:5  error  'x' is not defined  no-undef"}, []string{"/app/a.js", "/app/b.js"}},
		"javac before noise": {append([]string{"Foo.java:10: error: cannot find symbol"}, noise...), []string{"Foo.java:10: error"}},
	} {
		got := strings.Join(digest(c.lines, false), "\n")
		for _, want := range c.want {
			if !strings.Contains(got, want) {
				t.Errorf("%s digest lacks %q:\n%s", name, want, got)
			}
		}
	}
}
