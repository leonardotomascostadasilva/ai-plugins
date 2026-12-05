package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const diagnosticLimit = 12
const diagnosticLineLimit = 512
const scanLineLimit = 8192

var diagnosticPattern = regexp.MustCompile(`(?i)(\b(?:error|warning)\s+[A-Z]+[0-9]{3,5}\b|(?:^|\s)[^\s]+\.go:[0-9]+:|^--- FAIL:|^FAIL\s|^\s*Failed\s)`)
var projectSuffix = regexp.MustCompile(`\s+\[[^\[\]]+\.csproj\]$`)

// diagnosticSink scans the complete stream, not only its tail. Memory is bounded.
type diagnosticSink struct {
	line      []byte
	overflow  bool
	lines     []string
	seen      map[string]bool
	truncated bool
}

func newDiagnosticSink() *diagnosticSink {
	return &diagnosticSink{seen: make(map[string]bool)}
}

func (s *diagnosticSink) Write(data []byte) (int, error) {
	for _, b := range data {
		if b == '\n' {
			s.finishLine()
		} else if len(s.line) < scanLineLimit {
			s.line = append(s.line, b)
		} else {
			s.overflow = true
		}
	}
	return len(data), nil
}

func (s *diagnosticSink) finishLine() {
	if s.overflow {
		s.truncated = true
	}
	line := strings.TrimSpace(strings.ToValidUTF8(string(s.line), "\uFFFD"))
	s.line = s.line[:0]
	s.overflow = false
	if !diagnosticPattern.MatchString(line) {
		return
	}
	line = projectSuffix.ReplaceAllString(line, "")
	if s.seen[line] {
		return
	}
	if len(s.lines) >= diagnosticLimit {
		s.truncated = true
		return
	}
	s.seen[line] = true
	if len(line) > diagnosticLineLimit {
		line = strings.ToValidUTF8(line[:diagnosticLineLimit], "\uFFFD") + "…"
		s.truncated = true
	}
	s.lines = append(s.lines, line)
}

type compactResult struct {
	Name        string   `json:"name"`
	Status      string   `json:"status"`
	Diagnostics []string `json:"diagnostics,omitempty"`
	Truncated   bool     `json:"truncated,omitempty"`
	Fallback    string   `json:"fallback,omitempty"`
	Reason      string   `json:"reason,omitempty"`
	Log         string   `json:"log,omitempty"`
}

type compactReport struct {
	Evidence string          `json:"evidence"`
	Checks   []compactResult `json:"checks"`
}

// Logs live in an OS-created private temporary directory, outside the candidate
// tree. The caller owns retention; no log is silently deleted.
func verifyCompact(config CheckConfig, root string, timeout time.Duration, failFast bool) error {
	return verifyCompactTo(config, root, timeout, failFast, os.Stdout)
}

func verifyCompactTo(config CheckConfig, root string, timeout time.Duration, failFast bool, stdout io.Writer) error {
	dir, err := os.MkdirTemp("", "engineering-verify-")
	if err != nil {
		return err
	}
	report := compactReport{Evidence: dir, Checks: make([]compactResult, 0, len(config.Checks))}
	results := make([]CheckResult, 0, len(config.Checks))
	failed := false
	for i, check := range config.Checks {
		if failed && failFast {
			report.Checks = append(report.Checks, compactResult{Name: check.Name, Status: "SKIPPED", Reason: "previous check did not pass"})
			results = append(results, CheckResult{Name: check.Name, Argv: check.Argv, Status: "SKIPPED", Reason: "previous check did not pass"})
			continue
		}
		name := fmt.Sprintf("%03d.log", i+1)
		log, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return fmt.Errorf("evidence %s: %w", dir, err)
		}
		sink := newDiagnosticSink()
		output := newCheckOutput()
		result := runCheckWithOutput(check, root, timeout, output, io.MultiWriter(log, sink))
		sink.finishLine()
		if err := log.Close(); err != nil {
			result.Status = "BLOCKED"
			result.Reason = "cannot close evidence log"
		}
		item := compactResult{Name: check.Name, Status: result.Status, Log: name, Reason: result.Reason}
		if result.Status != "PASS" {
			failed = true
			item.Diagnostics = sink.lines
			item.Truncated = sink.truncated
			if len(sink.lines) == 0 {
				tail := result.OutputTail
				if len(tail) > 512 {
					tail = strings.ToValidUTF8(tail[len(tail)-512:], "\uFFFD")
					item.Truncated = true
				}
				item.Fallback = tail
			}
		}
		results = append(results, result)
		report.Checks = append(report.Checks, item)
	}
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "results.json"), data, 0600); err != nil {
		return fmt.Errorf("evidence %s: %w", dir, err)
	}
	if err := json.NewEncoder(stdout).Encode(report); err != nil {
		return err
	}
	if failed {
		return errors.New("verification did not pass")
	}
	return nil
}
