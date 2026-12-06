package main

import (
	"io"
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func TestCoverageGate(t *testing.T) {
	for _, tc := range []struct {
		name, report string
		minimum      float64
		ok           bool
	}{
		{"equal", "total: (statements) 62.3%\n", 62.3, true},
		{"higher", "file.go:1 foo 100.0%\ntotal: (statements) 80.0%\n", 62.3, true},
		{"regression", "total: (statements) 62.2%\n", 62.3, false},
		{"missing", "file.go:1 foo 100.0%\n", 62.3, false},
		{"duplicate", "total: (statements) 100%\ntotal: (statements) 0%\n", 62.3, false},
		{"nan", "total: (statements) NaN%\n", 62.3, false},
		{"range", "total: (statements) 101%\n", 62.3, false},
		{"invalid minimum", "total: (statements) 100%\n", math.NaN(), false},
		{"malformed", "total: 80%\n", 62.3, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := checkCoverage(strings.NewReader(tc.report), tc.minimum); (err == nil) != tc.ok {
				t.Fatalf("coverage gate error=%v want success=%v", err, tc.ok)
			}
		})
	}
}

func TestCoverageGateArguments(t *testing.T) {
	for _, args := range [][]string{
		nil,
		{"-profile", "unused", "-min", "101"},
		{"-profile", "unused", "extra"},
		{"-profile", filepath.Join(t.TempDir(), "missing.out")},
	} {
		if err := run(args, io.Discard); err == nil {
			t.Fatalf("invalid arguments accepted: %v", args)
		}
	}
}
