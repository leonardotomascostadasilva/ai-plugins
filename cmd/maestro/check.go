package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// A check is one acceptance criterion written as a command and the outcome
// it must have. A list of them is the task's contract: check runs it and
// gives the verdict, so the agent reasons only about the checks still open.
type check struct {
	ID       string
	Run      string
	Exit     int
	Contains []string
	Absent   []string
	Timeout  time.Duration
}

const (
	defaultTimeout = 5 * time.Minute
	shownPerCheck  = 30 // digest lines printed for each open check
)

var checkID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// parseChecks reads checks from the Markdown code blocks tagged checks, or,
// when the file has no code block at all, from the whole file. A check is a group of "key: value"
// lines; a blank line ends it. Unknown keys and duplicate ids are errors, so
// a typo cannot silently drop an expectation.
func parseChecks(r io.Reader) ([]check, error) {
	var lines []string
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		lines = append(lines, strings.TrimRight(scanner.Text(), "\r"))
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	body, err := checksBody(lines)
	if err != nil {
		return nil, err
	}

	var checks []check
	seen := map[string]bool{}
	var current *check
	finish := func() error {
		if current == nil {
			return nil
		}
		c := *current
		current = nil
		switch {
		case c.ID == "":
			return fmt.Errorf("a check has no id (run: %q)", c.Run)
		case c.Run == "":
			return fmt.Errorf("check %s has no run", c.ID)
		}
		checks = append(checks, c)
		return nil
	}
	for _, line := range body {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			if err := finish(); err != nil {
				return nil, err
			}
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		key, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			return nil, fmt.Errorf("line %q is not key: value", trimmed)
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if current == nil {
			current = &check{Timeout: defaultTimeout}
		}
		switch key {
		case "id":
			if !checkID.MatchString(value) {
				return nil, fmt.Errorf("id %q: use lowercase letters, digits and hyphens", value)
			}
			if current.ID != "" || seen[value] {
				return nil, fmt.Errorf("id %q is repeated", value)
			}
			seen[value] = true
			current.ID = value
		case "run":
			if current.Run != "" {
				return nil, fmt.Errorf("check %s has two runs", current.ID)
			}
			current.Run = value
		case "exit":
			code, err := strconv.Atoi(value)
			if err != nil || code < 0 || code > 255 {
				return nil, fmt.Errorf("check %s: exit %q is not a code from 0 to 255", current.ID, value)
			}
			current.Exit = code
		case "contains", "absent":
			if value == "" {
				return nil, fmt.Errorf("check %s: %s needs text", current.ID, key)
			}
			if key == "contains" {
				current.Contains = append(current.Contains, value)
			} else {
				current.Absent = append(current.Absent, value)
			}
		case "timeout":
			seconds, err := strconv.Atoi(value)
			if err != nil || seconds <= 0 {
				return nil, fmt.Errorf("check %s: timeout %q is not a positive number of seconds", current.ID, value)
			}
			current.Timeout = time.Duration(seconds) * time.Second
		default:
			return nil, fmt.Errorf("unknown key %q: use id, run, exit, contains, absent or timeout", key)
		}
	}
	if err := finish(); err != nil {
		return nil, err
	}
	if len(checks) == 0 {
		return nil, errors.New("no checks found")
	}
	return checks, nil
}

// fence reports whether a line opens or closes a Markdown code block: up to
// three spaces, then three or more backticks or tildes, then an info string.
func fence(line string) (marker, info string, ok bool) {
	indent := len(line) - len(strings.TrimLeft(line, " "))
	if indent > 3 {
		return "", "", false
	}
	rest := line[indent:]
	for _, c := range []byte{'`', '~'} {
		n := 0
		for n < len(rest) && rest[n] == c {
			n++
		}
		if n >= 3 {
			return rest[:n], strings.TrimSpace(rest[n:]), true
		}
	}
	return "", "", false
}

// checksBody returns the lines of every checks block, each block starting a
// new record. A block closes only on a bare fence of the same character, at
// least as long as its opener, as in CommonMark, so a checks block quoted
// inside another code block stays text. A file without any code block is all
// checks.
func checksBody(lines []string) ([]string, error) {
	var body []string
	markdown, open, inChecks := false, "", false
	for _, line := range lines {
		marker, info, isFence := fence(line)
		switch {
		case open == "" && isFence:
			markdown, open = true, marker
			if fields := strings.Fields(info); len(fields) > 0 && fields[0] == "checks" {
				inChecks = true
				body = append(body, "")
			}
		case open != "" && isFence && info == "" && marker[0] == open[0] && len(marker) >= len(open):
			open, inChecks = "", false
		case inChecks:
			body = append(body, line)
		}
	}
	if open != "" {
		if inChecks {
			return nil, errors.New("a checks block is not closed")
		}
		return nil, errors.New("a code block is not closed")
	}
	if !markdown {
		return lines, nil
	}
	return body, nil
}

// fingerprint identifies a list of checks by what they demand, not by how
// the file is laid out: comments, blank lines and the prose around a block
// do not change it.
func fingerprint(checks []check) string {
	h := sha256.New()
	for _, c := range checks {
		fmt.Fprintf(h, "id\x00%s\x00run\x00%s\x00exit\x00%d\x00timeout\x00%d\x00", c.ID, c.Run, c.Exit, c.Timeout/time.Second)
		for _, s := range c.Contains {
			fmt.Fprintf(h, "contains\x00%s\x00", s)
		}
		for _, s := range c.Absent {
			fmt.Fprintf(h, "absent\x00%s\x00", s)
		}
		h.Write([]byte{'\n'})
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// approved reports whether a fingerprint is in the approval record.
func approved(record, fp string) (bool, error) {
	data, err := os.ReadFile(record)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == fp {
			return true, nil
		}
	}
	return false, nil
}

func approve(record, fp string) error {
	if ok, err := approved(record, fp); err != nil || ok {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(record), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(record, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(f, fp); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// checkOptions are the arguments of maestro check.
type checkOptions struct {
	File    string
	Only    string
	Approve bool
}

func parseCheckArgs(args []string) (checkOptions, error) {
	var o checkOptions
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; {
		case arg == "--approve":
			o.Approve = true
		case arg == "--only":
			if i+1 >= len(args) {
				return o, errors.New("--only needs an id prefix")
			}
			i++
			o.Only = args[i]
		case strings.HasPrefix(arg, "-"):
			return o, fmt.Errorf("unknown option %s", arg)
		case o.File != "":
			return o, errors.New("give one checks file")
		default:
			o.File = arg
		}
	}
	if o.File == "" {
		return o, errors.New("give a checks file")
	}
	if o.Approve && o.Only != "" {
		return o, errors.New("--approve covers the whole file, not --only")
	}
	return o, nil
}

// Exit codes of maestro check.
const (
	checkPass       = 0
	checkOpen       = 1
	checkBadCall    = 2
	checkUnapproved = 3
)

// runChecks is maestro check. With Approve it records the file's fingerprint
// and runs nothing. Otherwise it refuses to give a verdict on checks nobody
// approved, runs the rest in file order, and prints one line when all pass,
// or each open check with the reason and a digest of its output.
func runChecks(out io.Writer, o checkOptions, record, root, logDir string, now func() time.Time) int {
	f, err := os.Open(o.File)
	if err != nil {
		fmt.Fprintln(out, "maestro check:", err)
		return checkBadCall
	}
	checks, err := parseChecks(f)
	f.Close()
	if err != nil {
		fmt.Fprintf(out, "maestro check: %s: %v\n", o.File, err)
		return checkBadCall
	}
	fp := fingerprint(checks)
	if o.Approve {
		if err := approve(record, fp); err != nil {
			fmt.Fprintln(out, "maestro check:", err)
			return checkBadCall
		}
		noun := "checks"
		if len(checks) == 1 {
			noun = "check"
		}
		fmt.Fprintf(out, "maestro check: approved %d %s, fingerprint %s\n", len(checks), noun, fp)
		return checkPass
	}
	ok, err := approved(record, fp)
	if err != nil {
		fmt.Fprintln(out, "maestro check:", err)
		return checkBadCall
	}
	if !ok {
		fmt.Fprintf(out, "maestro check: checks %s are not approved; no verdict. Show them to the user, and after their approval run: maestro check --approve %s\n", fp, o.File)
		return checkUnapproved
	}
	var selected []check
	for _, c := range checks {
		if strings.HasPrefix(c.ID, o.Only) {
			selected = append(selected, c)
		}
	}
	if len(selected) == 0 {
		fmt.Fprintf(out, "maestro check: no check id starts with %q\n", o.Only)
		return checkBadCall
	}
	// Checks keep their own logs, so a long file never evicts maestro run's.
	logDir = filepath.Join(logDir, "checks")
	if err := os.MkdirAll(logDir, 0o700); err != nil {
		fmt.Fprintln(out, "maestro check:", err)
		return checkBadCall
	}
	prune(logDir, max(keepLogs-len(selected), 0))
	var open []string
	for _, c := range selected {
		reasons, path, lines, err := runCheck(c, root, logDir, now)
		if err != nil {
			fmt.Fprintf(out, "maestro check: %s: %v\n", c.ID, err)
			return checkBadCall
		}
		if len(reasons) == 0 {
			continue
		}
		open = append(open, c.ID)
		fmt.Fprintf(out, "open %s: %s\n  run: %s\n  log: %s\n", c.ID, strings.Join(reasons, "; "), c.Run, path)
		shown := digest(lines, false)
		if len(shown) > shownPerCheck {
			shown = append(shown[:shownPerCheck], "  ... (see the log)")
		}
		for _, line := range shown {
			fmt.Fprintln(out, "  |", line)
		}
	}
	scope := ""
	if o.Only != "" {
		scope = fmt.Sprintf(" (only %q)", o.Only)
	}
	if len(open) == 0 {
		fmt.Fprintf(out, "maestro check: %d of %d pass%s; checks %s\n", len(selected), len(selected), scope, fp)
		return checkPass
	}
	fmt.Fprintf(out, "maestro check: %d of %d open%s: %s; checks %s\n", len(open), len(selected), scope, strings.Join(open, " "), fp)
	return checkOpen
}

// runCheck runs one check through sh from root, keeps its output in a log,
// and returns why it is open, if it is. Whatever the check left running is
// stopped with it.
func runCheck(c check, root, logDir string, now func() time.Time) (reasons []string, path string, lines []string, err error) {
	log, err := os.CreateTemp(logDir, fmt.Sprintf("%s-check-%s-*.log", now().UTC().Format("20060102T150405.000"), c.ID))
	if err != nil {
		return nil, "", nil, err
	}
	path = log.Name()
	ctx, cancel := context.WithTimeout(context.Background(), c.Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", c.Run)
	cmd.Dir = root
	cmd.Stdout, cmd.Stderr = log, log
	ownGroup(cmd)
	cmd.Cancel = func() error {
		killGroup(cmd)
		return nil
	}
	code := 0
	runErr := cmd.Run()
	killGroup(cmd)
	if runErr != nil {
		var exit *exec.ExitError
		switch {
		case ctx.Err() != nil:
			code = -1
		case errors.As(runErr, &exit):
			code = exit.ExitCode()
		default:
			fmt.Fprintf(log, "maestro check: %v\n", runErr)
			code = 127
		}
	}
	if err := log.Close(); err != nil {
		return nil, path, nil, err
	}
	lines, err = readLines(path)
	if err != nil {
		return nil, path, nil, err
	}
	// Expectations match the whole output, uncut, without colour codes.
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, path, nil, err
	}
	output := strings.ReplaceAll(ansi.ReplaceAllString(string(raw), ""), "\r\n", "\n")
	switch {
	case code == -1:
		reasons = append(reasons, fmt.Sprintf("timed out after %s", c.Timeout))
	case code != c.Exit:
		reasons = append(reasons, fmt.Sprintf("exit %d, want %d", code, c.Exit))
	}
	for _, s := range c.Contains {
		if !strings.Contains(output, s) {
			reasons = append(reasons, fmt.Sprintf("missing %q", s))
		}
	}
	for _, s := range c.Absent {
		if strings.Contains(output, s) {
			reasons = append(reasons, fmt.Sprintf("unwanted %q", s))
		}
	}
	return reasons, path, lines, nil
}

// approvalRecord is where approved fingerprints are kept: in the repository's
// common git directory, so approvals never show up as changes and every
// worktree of the clone sees the same ones.
func approvalRecord() (string, error) {
	out, err := exec.Command("git", "rev-parse", "--path-format=absolute", "--git-common-dir").Output()
	dir := strings.TrimSpace(string(out))
	if err != nil || dir == "" {
		return "", errors.New("no git directory found: run maestro check inside a git repository, with git 2.31 or later; approvals are kept there")
	}
	return filepath.Join(dir, "maestro-approved-checks"), nil
}

// repoRoot is where checks run: the top of the working tree, so a check's
// relative paths mean the same from any subdirectory.
func repoRoot() string {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
