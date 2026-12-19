package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const ticket = "# 01: Reject a zero retry interval\n\n- [ ] `--retry 0` exits 2 with a clear error\n\n" +
	"```checks\n" +
	"# prose and comments do not count\n" +
	"id: retry-zero\n" +
	"run: echo 'retry interval must be positive' >&2; exit 2\n" +
	"exit: 2\n" +
	"contains: retry interval must be positive\n" +
	"\n" +
	"id: retry-positive\n" +
	"run: echo scheduled\n" +
	"absent: panic\n" +
	"```\n"

func TestParseChecks(t *testing.T) {
	checks, err := parseChecks(strings.NewReader(ticket))
	if err != nil {
		t.Fatal(err)
	}
	if len(checks) != 2 || checks[0].ID != "retry-zero" || checks[0].Exit != 2 || checks[0].Contains[0] != "retry interval must be positive" ||
		checks[1].Exit != 0 || checks[1].Absent[0] != "panic" || checks[1].Timeout != defaultTimeout {
		t.Fatalf("got %+v", checks)
	}
	plain, err := parseChecks(strings.NewReader("id: a\nrun: true\ntimeout: 7\n"))
	if err != nil || len(plain) != 1 || plain[0].Timeout != 7*time.Second {
		t.Fatalf("plain file: %+v %v", plain, err)
	}
	for _, bad := range []struct{ text, want string }{
		{"id: a\nrun: true\nexpect: 1\n", "unknown key"},
		{"id: a\nrun: true\n\nid: a\nrun: true\n", "repeated"},
		{"id: a\nid: b\nrun: true\n", "repeated"},
		{"id: Retry_Zero\nrun: true\n", "lowercase"},
		{"id: a\n", "no run"},
		{"run: true\n", "no id"},
		{"id: a\nrun: true\nexit: two\n", "exit"},
		{"id: a\nrun: true\ntimeout: 0\n", "timeout"},
		{"just prose\n", "key: value"},
		{"# only a comment\n", "no checks"},
		{"```checks\nid: a\nrun: true\n", "not closed"},
	} {
		if _, err := parseChecks(strings.NewReader(bad.text)); err == nil || !strings.Contains(err.Error(), bad.want) {
			t.Errorf("%q: got %v, want %q", bad.text, err, bad.want)
		}
	}
}

func TestFingerprint(t *testing.T) {
	a, _ := parseChecks(strings.NewReader(ticket))
	laidOut, _ := parseChecks(strings.NewReader(strings.ReplaceAll(ticket, "# prose and comments do not count\n", "") + "\nmore prose\n"))
	if fingerprint(a) != fingerprint(laidOut) {
		t.Fatal("layout changed the fingerprint")
	}
	weaker, _ := parseChecks(strings.NewReader(strings.Replace(ticket, "contains: retry interval must be positive\n", "", 1)))
	if fingerprint(a) == fingerprint(weaker) {
		t.Fatal("dropping an expectation kept the fingerprint")
	}
}

func TestRunChecks(t *testing.T) {
	dir := t.TempDir()
	record := filepath.Join(dir, "approved")
	logs := filepath.Join(dir, "logs")
	file := filepath.Join(dir, "01.md")
	write := func(text string) {
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	call := func(o checkOptions) (int, string) {
		o.File = file
		var out bytes.Buffer
		code := runChecks(&out, o, record, dir, logs, time.Now)
		return code, out.String()
	}

	touched := filepath.Join(dir, "touched")
	write(ticket + "\n```checks\nid: side-effect\nrun: touch " + touched + "\n```\n")
	if code, out := call(checkOptions{}); code != checkUnapproved || !strings.Contains(out, "not approved") {
		t.Fatalf("unapproved: %d %s", code, out)
	}
	if _, err := os.Stat(touched); err == nil {
		t.Fatal("an unapproved check ran")
	}
	if code, out := call(checkOptions{Approve: true}); code != checkPass || !strings.Contains(out, "approved 3 checks") {
		t.Fatalf("approve: %d %s", code, out)
	}
	code, out := call(checkOptions{})
	if code != checkPass || strings.Count(out, "\n") != 1 || !strings.HasPrefix(out, "maestro check: 3 of 3 pass;") {
		t.Fatalf("pass: %d %q", code, out)
	}

	// Weakening or changing an approved check withholds the verdict again.
	write(strings.Replace(ticket, "exit: 2\n", "", 1))
	if code, out := call(checkOptions{}); code != checkUnapproved {
		t.Fatalf("changed: %d %s", code, out)
	}

	write("id: wrong-exit\nrun: echo FAILED: boom; exit 1\n\n" +
		"id: missing-text\nrun: echo hello\ncontains: goodbye\n\n" +
		"id: unwanted-text\nrun: echo panic: nil map\nabsent: panic\n\n" +
		"id: slow\nrun: sleep 5\ntimeout: 1\n\n" +
		"id: fine\nrun: true\n")
	if code, _ := call(checkOptions{Approve: true}); code != checkPass {
		t.Fatal("approve failed")
	}
	code, out = call(checkOptions{})
	if code != checkOpen {
		t.Fatalf("open: %d %s", code, out)
	}
	for _, want := range []string{
		"open wrong-exit: exit 1, want 0", "  | FAILED: boom",
		`open missing-text: missing "goodbye"`,
		`open unwanted-text: unwanted "panic"`,
		"open slow: timed out after 1s",
		"maestro check: 4 of 5 open: wrong-exit missing-text unwanted-text slow;",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "open fine") {
		t.Errorf("a passing check was listed:\n%s", out)
	}
	if code, out := call(checkOptions{Only: "fi"}); code != checkPass || !strings.Contains(out, `1 of 1 pass (only "fi")`) {
		t.Fatalf("only: %d %s", code, out)
	}
	if code, _ := call(checkOptions{Only: "zzz"}); code != checkBadCall {
		t.Fatal("an empty selection gave a verdict")
	}

	var out2 bytes.Buffer
	if code := runChecks(&out2, checkOptions{File: filepath.Join(dir, "missing.md")}, record, dir, logs, time.Now); code != checkBadCall {
		t.Fatalf("missing file: %d", code)
	}
}

func TestParseCheckArgs(t *testing.T) {
	if o, err := parseCheckArgs([]string{"--only", "retry", "t.md"}); err != nil || o.Only != "retry" || o.File != "t.md" {
		t.Fatalf("%+v %v", o, err)
	}
	for _, bad := range [][]string{{}, {"--only"}, {"a", "b"}, {"--fast", "a"}, {"--approve", "--only", "x", "a"}} {
		if _, err := parseCheckArgs(bad); err == nil {
			t.Errorf("%q: want an error", bad)
		}
	}
}

// The format the skills document must be the one check parses.
func TestDocumentedChecksParse(t *testing.T) {
	var blocks []string
	for _, doc := range []struct {
		path []string
		want int
	}{
		{[]string{"tasks", "tickets.md"}, 3},          // the example and both templates
		{[]string{"setup", "coding-standards.md"}, 1}, // the enforced standards
		{[]string{"implement", "properties.md"}, 1},   // a seeded property test
	} {
		data, err := os.ReadFile(filepath.Join(append([]string{"..", "..", "plugins", "maestro", "skills"}, doc.path...)...))
		if err != nil {
			t.Fatal(err)
		}
		found := strings.Split(string(data), "```checks\n")[1:]
		if len(found) != doc.want {
			t.Fatalf("%v: want %d checks blocks, got %d", doc.path, doc.want, len(found))
		}
		blocks = append(blocks, found...)
	}
	for _, block := range blocks {
		body, _, ok := strings.Cut(block, "```")
		if !ok {
			t.Fatal("an unclosed block")
		}
		if _, err := parseChecks(strings.NewReader(body)); err != nil {
			t.Errorf("%v in:\n%s", err, body)
		}
	}
}

// Regressions found in review.
func TestChecksReviewFindings(t *testing.T) {
	for _, bad := range []struct{ text, want string }{
		{"id: a\nrun: true\ncontains:\n", "needs text"},
		{"id: a\nrun: true\nabsent:   \n", "needs text"},
		{"id: a\nrun: true\nrun: false\n", "two runs"},
		// A checks block quoted inside another code block is text.
		{"````markdown\n```checks\nid: quoted\nrun: true\n```\n````\n", "no checks"},
		{"```go\nfmt.Println()\n", "code block is not closed"},
	} {
		if _, err := parseChecks(strings.NewReader(bad.text)); err == nil || !strings.Contains(err.Error(), bad.want) {
			t.Errorf("%q: got %v, want %q", bad.text, err, bad.want)
		}
	}
	checks, err := parseChecks(strings.NewReader("```checks title\nid: a\nrun: true\n```\n\n~~~checks\nid: b\nrun: true\n~~~\n" +
		"```markdown\n```checks\nid: quoted\nrun: true\n```\n"))
	if err != nil || len(checks) != 2 || checks[0].ID != "a" || checks[1].ID != "b" {
		t.Fatalf("info strings and tildes: %+v %v", checks, err)
	}

	dir := t.TempDir()
	logs := filepath.Join(dir, "logs")
	if err := os.MkdirAll(logs, 0o700); err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("x", 9000)
	for _, c := range []struct {
		check check
		open  string
	}{
		// Text past the cut of a digest line still counts, both ways.
		{check{ID: "far-absent", Run: "printf '" + long + "panic\\n'", Absent: []string{"panic"}}, `unwanted "panic"`},
		{check{ID: "far-contains", Run: "printf '" + long + "ready\\n'", Contains: []string{"ready"}}, ""},
		// Colour codes do not hide text.
		{check{ID: "colour", Run: `printf '\033[32mall green\033[0m\n'`, Contains: []string{"all green"}}, ""},
		// Checks run from the root they are given.
		{check{ID: "root", Run: "pwd", Contains: []string{dir}}, ""},
	} {
		c.check.Timeout = 10 * time.Second
		reasons, _, _, err := runCheck(c.check, dir, logs, time.Now)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(reasons, "; "); got != c.open {
			t.Errorf("%s: got %q, want %q", c.check.ID, got, c.open)
		}
	}
}

func TestCheckStopsWhatItStarted(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("process groups are Unix only")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "logs"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, c := range []check{
		{ID: "left-behind", Run: "sleep 30 & echo $! > " + filepath.Join(dir, "left-behind"), Timeout: 10 * time.Second},
		{ID: "timed-out", Run: "sleep 30 & echo $! > " + filepath.Join(dir, "timed-out") + "; sleep 30", Timeout: time.Second},
	} {
		start := time.Now()
		if _, _, _, err := runCheck(c, dir, filepath.Join(dir, "logs"), time.Now); err != nil {
			t.Fatal(err)
		}
		if elapsed := time.Since(start); elapsed > 5*time.Second {
			t.Fatalf("%s took %s", c.ID, elapsed)
		}
		data, err := os.ReadFile(filepath.Join(dir, c.ID))
		if err != nil {
			t.Fatal(err)
		}
		pid := strings.TrimSpace(string(data))
		deadline := time.Now().Add(2 * time.Second)
		alive := func() bool { // a killed process waiting to be reaped counts as stopped
			stat, err := exec.Command("ps", "-o", "stat=", "-p", pid).Output()
			return err == nil && !strings.HasPrefix(strings.TrimSpace(string(stat)), "Z")
		}
		for alive() {
			if time.Now().After(deadline) {
				t.Fatalf("%s: background process %s is still running", c.ID, pid)
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
}

// Boundaries that mutation testing (gremlins --diff) showed no test pinned.
func TestCheckBoundaries(t *testing.T) {
	for _, c := range []struct {
		text string
		ok   bool
	}{
		{"id: a\nrun: true\nexit: 255\n", true},
		{"id: a\nrun: true\nexit: 256\n", false},
		{"id: a\nrun: true\nexit: -1\n", false},
		{"   ```checks\nid: a\nrun: true\n   ```\n", true},                              // three spaces still open a fence
		{"    ```checks\nid: a\nrun: true\n    ```\n", false},                           // four make it plain text, not a check
		{"```\nid: quoted\nrun: true\n```\n\n```checks\nid: a\nrun: true\n```\n", true}, // a bare fence is not a checks block
		{"id: a\nrun: echo " + strings.Repeat("x", 100*1024) + "\n", true},              // lines past 64 KB
	} {
		checks, err := parseChecks(strings.NewReader(c.text))
		if (err == nil) != c.ok || (c.ok && (len(checks) != 1 || checks[0].ID != "a")) {
			t.Errorf("%.60q: got %+v, %v", c.text, checks, err)
		}
	}

	dir := t.TempDir()
	record := filepath.Join(dir, "approved")
	for range 2 {
		if err := approve(record, "abc"); err != nil {
			t.Fatal(err)
		}
	}
	if data, _ := os.ReadFile(record); string(data) != "abc\n" {
		t.Fatalf("approving twice wrote %q", data)
	}

	// A run keeps at most keepLogs check logs, its own included.
	logs := filepath.Join(dir, "logs")
	if err := os.MkdirAll(filepath.Join(logs, "checks"), 0o700); err != nil {
		t.Fatal(err)
	}
	for i := range keepLogs + 10 {
		if err := os.WriteFile(filepath.Join(logs, "checks", fmt.Sprintf("2000%04d-old.log", i)), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(dir, "c.md")
	if err := os.WriteFile(file, []byte("id: a\nrun: true\n\nid: b\nrun: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	o := checkOptions{File: file}
	checks, _ := parseChecks(strings.NewReader("id: a\nrun: true\n\nid: b\nrun: true\n"))
	if err := approve(record, fingerprint(checks)); err != nil {
		t.Fatal(err)
	}
	if code := runChecks(&bytes.Buffer{}, o, record, dir, logs, time.Now); code != checkPass {
		t.Fatalf("run: %d", code)
	}
	kept, _ := filepath.Glob(filepath.Join(logs, "checks", "*.log"))
	if len(kept) != keepLogs {
		t.Fatalf("kept %d logs, want %d", len(kept), keepLogs)
	}
}

// Each mutation-testing recipe setup offers is a valid check on its own.
func TestDocumentedMutationRecipesParse(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "plugins", "maestro", "skills", "setup", "coding-standards.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(data), "### Mutation testing")
	if !ok {
		t.Fatal("no mutation testing section")
	}
	_, block, _ := strings.Cut(section, "```text\n")
	block, _, _ = strings.Cut(block, "```")
	recipes := strings.Split(strings.TrimSpace(block), "\n\n")
	if len(recipes) != 3 {
		t.Fatalf("want the Go, Rust and Python recipes, got %d", len(recipes))
	}
	// What makes each recipe fail closed: the variable it scopes by and, for
	// mutmut, which exits 0, the statuses it must not print.
	want := []struct {
		env    string
		absent []string
	}{
		{"$MAESTRO_BASE", nil},
		{"$MAESTRO_DIFF", nil},
		{"$MAESTRO_CHANGED", []string{"survived", "no tests"}},
	}
	for i, recipe := range recipes {
		checks, err := parseChecks(strings.NewReader(recipe))
		if err != nil || len(checks) != 1 {
			t.Fatalf("%v in:\n%s", err, recipe)
		}
		c := checks[0]
		if !strings.HasPrefix(c.ID, "t1-partial-") || c.Timeout != 900*time.Second || c.Exit != 0 ||
			!strings.Contains(c.Run, want[i].env) || strings.Join(c.Absent, "|") != strings.Join(want[i].absent, "|") ||
			strings.HasPrefix(strings.TrimSpace(c.Run), "!") {
			t.Errorf("recipe %d: %+v", i, c)
		}
	}
}

// Every property-test recipe fixes its seed and keeps no failure file, so a
// check that runs it gives the same verdict on every run.
func TestDocumentedPropertyRecipesAreSeeded(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "plugins", "maestro", "skills", "implement", "properties.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(data)
	for library, flags := range map[string][]string{
		"| Hypothesis |": {"database=None", "derandomize=True", "--hypothesis-profile="},
		"| fast-check |": {"await fc.assert(", "seed:"},
		"| rapid |":      {"-rapid.seed=", "-rapid.nofailfile", "rand.NewSource("},
		"| proptest |":   {"PROPTEST_RNG_SEED=", "PROPTEST_DISABLE_FAILURE_PERSISTENCE=1"},
	} {
		_, row, ok := strings.Cut(doc, library)
		if !ok {
			t.Fatalf("no %s row", library)
		}
		row, _, _ = strings.Cut(row, "\n")
		for _, flag := range flags {
			if !strings.Contains(row, flag) {
				t.Errorf("%s row lacks %s", library, flag)
			}
		}
	}
	_, block, _ := strings.Cut(doc, "```checks\n")
	for _, flag := range []string{"PROPTEST_RNG_SEED=", "PROPTEST_DISABLE_FAILURE_PERSISTENCE=1"} {
		if !strings.Contains(block, flag) {
			t.Errorf("the example check lacks %s", flag)
		}
	}
}
