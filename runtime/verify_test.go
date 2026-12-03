package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestCheckProcess(t *testing.T) {
	for i, arg := range os.Args {
		if arg != "--" || i+1 >= len(os.Args) {
			continue
		}
		switch os.Args[i+1] {
		case "pass":
			os.Exit(0)
		case "fail":
			os.Exit(3)
		case "slow":
			time.Sleep(5 * time.Second)
			os.Exit(0)
		}
	}
}

func TestVerificationResults(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	config := CheckConfig{Checks: []Check{
		{Name: "pass", Argv: []string{executable, "-test.run=^TestCheckProcess$", "--", "pass"}},
		{Name: "fail", Argv: []string{executable, "-test.run=^TestCheckProcess$", "--", "fail"}},
		{Name: "missing", Argv: []string{"nonexistent-executable-verify-test"}},
	}}
	results, err := runChecks(config, t.TempDir(), 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for i, expected := range []string{"PASS", "FAIL", "BLOCKED"} {
		if results[i].Status != expected {
			t.Fatalf("check %d: %+v", i, results[i])
		}
	}
	if results[1].ExitCode == nil || *results[1].ExitCode != 3 {
		t.Fatal("missing failure exit code")
	}
	result := runCheck(Check{Name: "slow", Argv: []string{executable, "-test.run=^TestCheckProcess$", "--", "slow"}}, t.TempDir(), 100*time.Millisecond)
	if result.Status != "BLOCKED" || result.Reason != "timeout" {
		t.Fatalf("expected timeout: %+v", result)
	}
}

func TestVerificationRejectsEmptyChecks(t *testing.T) {
	if _, err := runChecks(CheckConfig{}, t.TempDir(), time.Second); err == nil {
		t.Fatal("empty checks accepted")
	}
}

func TestComponentBudgets(t *testing.T) {
	if checkBudget(strings.Repeat("a ", 91), 90, 800) == nil {
		t.Fatal("word budget not enforced")
	}
	if checkBudget(strings.Repeat("a", 801), 90, 800) == nil {
		t.Fatal("character budget not enforced")
	}
	if err := checkBudget("Return evidence.", 90, 800); err != nil {
		t.Fatal(err)
	}
}

func TestCheckOutputBounded(t *testing.T) {
	output := newCheckOutput()
	chunks := []string{strings.Repeat("a", 100000), strings.Repeat("b", 3999), "xyz"}
	for _, chunk := range chunks {
		if n, err := output.Write([]byte(chunk)); err != nil || n != len(chunk) {
			t.Fatalf("write: %d %v", n, err)
		}
		if cap(output.tail) > outputTailLimit {
			t.Fatal("output buffer exceeded limit")
		}
	}
	full := strings.Join(chunks, "")
	if string(output.tail) != full[len(full)-outputTailLimit:] {
		t.Fatal("incorrect output tail")
	}
	if fmt.Sprintf("%x", output.digest.Sum(nil)) != hash([]byte(full)) {
		t.Fatal("incorrect full output hash")
	}
}
