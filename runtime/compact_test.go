package main

import (
	"strings"
	"testing"
)

func TestDiagnosticSinkDeduplicatesAndBounds(t *testing.T) {
	s := newDiagnosticSink()
	line := "C:\\src\\Merchant.cs(12,4): error ENG0001: await the task [C:\\src\\App.csproj]\r\n"
	for i := 0; i < 100; i++ {
		_, _ = s.Write([]byte(line[:20]))
		_, _ = s.Write([]byte(line[20:]))
	}
	_, _ = s.Write([]byte("merchant.go:17: undefined: x"))
	s.finishLine()
	if len(s.lines) != 2 || strings.Contains(s.lines[0], ".csproj]") {
		t.Fatalf("unexpected diagnostics: %v", s.lines)
	}
	for i := 0; i < 100; i++ {
		_, _ = s.Write([]byte("error CA2016: " + strings.Repeat("x", i+1000) + "\n"))
	}
	if len(s.lines) != diagnosticLimit || !s.truncated || len(s.seen) > diagnosticLimit {
		t.Fatal("diagnostics not bounded")
	}
}

func TestDiagnosticSinkLongLine(t *testing.T) {
	s := newDiagnosticSink()
	_, _ = s.Write([]byte(strings.Repeat("a", scanLineLimit*4)))
	s.finishLine()
	if !s.truncated || len(s.lines) != 0 || cap(s.line) > scanLineLimit*2 {
		t.Fatal("long line not bounded")
	}
}
