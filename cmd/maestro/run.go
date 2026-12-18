package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
)

// run executes a command with its output saved to a log file and prints a
// compact digest: on success the summary lines, on failure the error lines
// with a little context, the summary and the tail. The full output stays in
// the log, whose path the digest names. It returns the command's exit code.
func run(out io.Writer, logDir string, args []string, now func() time.Time) int {
	if len(args) == 0 {
		fmt.Fprintln(out, "maestro run: no command")
		return 2
	}
	if err := os.MkdirAll(logDir, 0o700); err != nil {
		fmt.Fprintln(out, "maestro run:", err)
		return 2
	}
	start := now()
	prune(logDir, keepLogs-1)
	// The random suffix keeps parallel runs in the same millisecond apart.
	log, err := os.CreateTemp(logDir, fmt.Sprintf("%s-%s-*.log", start.UTC().Format("20060102T150405.000"), slug(args[0])))
	if err != nil {
		fmt.Fprintln(out, "maestro run:", err)
		return 2
	}
	path := log.Name()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout, cmd.Stderr = log, log
	code := 0
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		switch {
		case errors.As(err, &exit):
			code = exit.ExitCode()
			if status, ok := exit.Sys().(syscall.WaitStatus); ok && status.Signaled() {
				code = 128 + int(status.Signal()) // the shell convention for a signal
			} else if code < 0 {
				code = 1
			}
		case errors.Is(err, fs.ErrPermission):
			fmt.Fprintf(log, "maestro run: %v\n", err)
			code = 126
		default:
			fmt.Fprintf(log, "maestro run: %v\n", err)
			code = 127
		}
	}
	elapsed := now().Sub(start).Round(100 * time.Millisecond)
	if err := log.Close(); err != nil {
		fmt.Fprintln(out, "maestro run:", err)
	}
	lines, err := readLines(path)
	if err != nil {
		fmt.Fprintln(out, "maestro run:", err)
	}
	for _, line := range digest(lines, code == 0) {
		fmt.Fprintln(out, line)
	}
	fmt.Fprintf(out, "maestro run: exit %d in %s; full output (%d lines): %s\n", code, elapsed, len(lines), path)
	return code
}

// runDir is where run keeps its logs: inside the git directory when there is
// one, so logs never show up as changes, else in the system temp directory.
func runDir() string {
	if dir := os.Getenv("MAESTRO_RUN_DIR"); dir != "" {
		return dir
	}
	out, err := exec.Command("git", "rev-parse", "--path-format=absolute", "--git-path", "maestro-runs").Output()
	if err == nil {
		if dir := strings.TrimSpace(string(out)); dir != "" {
			return dir
		}
	}
	return filepath.Join(os.TempDir(), "maestro-runs")
}

var (
	ansi    = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)
	problem = regexp.MustCompile(`(?i)\b(error|errors|fail|failed|failure|failures|failing|exception|panic|fatal|assert\w*|traceback)\b|` +
		// Typed errors (TypeError, NullReferenceException), Go test failures,
		// pytest's E lines and jest's failure bullets.
		`(?-i:\b[A-Z]\w*(Error|Exception)\b)|_test\.go:\d+:|^E\s|●|✗|✘|×`)
	// A count of zero reports no problem: "0 errors", "Failed: 0".
	zero    = regexp.MustCompile(`(?i)(\b0\s+(error|errors|failed|failures|failing)\b|\b(error|errors|failed|failures|failing)\s*[:=]\s*0\b)`)
	summary = regexp.MustCompile(`(?i)\b(passed|failed|skipped|total|tests? run|test result|build succeeded|build failed)\b|\b(warning|error)\(s\)|^(ok|FAIL|PASS)\b`)
)

const (
	problemLines = 80
	contextAfter = 5
	tailLines    = 15
	summaryLines = 10
	shownWidth   = 500  // characters of a line the digest prints
	keptWidth    = 8192 // characters of a line kept for matching
	keepLogs     = 50
)

// digest picks the lines worth reading from a command's output.
func digest(lines []string, ok bool) []string {
	keep := make([]bool, len(lines))
	var summaries []int
	for i, line := range lines {
		if summary.MatchString(line) {
			summaries = append(summaries, i)
		}
	}
	if len(summaries) > summaryLines {
		summaries = summaries[len(summaries)-summaryLines:]
	}
	for _, i := range summaries {
		keep[i] = true
	}
	if ok && len(summaries) == 0 {
		for i := max(0, len(lines)-3); i < len(lines); i++ {
			keep[i] = true
		}
	}
	if !ok {
		shown := 0
		for i, line := range lines {
			if shown >= problemLines {
				break
			}
			if problem.MatchString(line) && !zero.MatchString(line) {
				for j := i; j <= i+contextAfter && j < len(lines); j++ {
					if !keep[j] {
						keep[j] = true
						shown++
					}
				}
			}
		}
		for i := max(0, len(lines)-tailLines); i < len(lines); i++ {
			keep[i] = true
		}
	}
	var picked []string
	gap := false
	for i, line := range lines {
		if !keep[i] {
			gap = true
			continue
		}
		if gap && len(picked) > 0 {
			picked = append(picked, "  ...")
		}
		gap = false
		if len(line) > shownWidth {
			line = strings.ToValidUTF8(line[:shownWidth], "") + " [cut]"
		}
		picked = append(picked, line)
	}
	return picked
}

func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var lines []string
	reader := bufio.NewReader(f)
	for {
		line, err := reader.ReadString('\n')
		if line != "" {
			line = strings.TrimRight(ansi.ReplaceAllString(line, ""), "\r\n")
			if len(line) > keptWidth {
				line = strings.ToValidUTF8(line[:keptWidth], "")
			}
			lines = append(lines, line)
		}
		if err == io.EOF {
			return lines, nil
		}
		if err != nil {
			return lines, err
		}
	}
}

func slug(command string) string {
	base := filepath.Base(command)
	return strings.Map(func(r rune) rune {
		if r == '-' || r == '_' || r == '.' || ('a' <= r && r <= 'z') || ('A' <= r && r <= 'Z') || ('0' <= r && r <= '9') {
			return r
		}
		return '_'
	}, base)
}

// prune keeps the newest keep logs in dir and deletes the rest.
func prune(dir string, keep int) {
	logs, err := filepath.Glob(filepath.Join(dir, "*.log"))
	if err != nil || len(logs) <= keep {
		return
	}
	sort.Strings(logs) // names start with a UTC timestamp
	for _, old := range logs[:len(logs)-keep] {
		_ = os.Remove(old)
	}
}
