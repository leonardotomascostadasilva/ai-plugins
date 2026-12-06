package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCLIDispatch(t *testing.T) {
	root := t.TempDir()
	spec := filepath.Join(root, "spec.md")
	writeFixture(t, spec, "Approved fixture")
	for _, args := range [][]string{
		{"--help"},
		{"--version"},
		{"route", "--risk", "simple"},
		{"route", "--risk", "high", "--read-only"},
		{"run", root, "cli", "init", "--file", spec},
		{"run", root, "cli", "status"},
		{"run", root, "cli", "approve", "--confirm"},
		{"run", root, "cli", "status"},
	} {
		if err := run(args); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	for _, args := range [][]string{
		nil,
		{"run", root, "cli", "unknown"},
		{"run", root, "cli", "status", "--unknown"},
		{"run", root, "cli", "status", "extra"},
		{"validate"},
		{"install"},
		{"route", "--risk", "invalid"},
		{"route", "extra"},
		{"delivery"},
		{"verify"},
		{"eval"},
		{"autopilot"},
	} {
		if err := run(args); err == nil {
			t.Fatalf("invalid command accepted: %v", args)
		}
	}
}

func cliCheckConfig(t *testing.T, mode string) CheckConfig {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return CheckConfig{Checks: []Check{{Name: "fixture", Argv: []string{exe, "-test.run=^TestCheckProcess$", "--", mode}}}}
}

func writeCLIConfig(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "config.json")
	writeFixture(t, path, string(data))
	return path
}

func TestCLIVerify(t *testing.T) {
	root := t.TempDir()
	for _, mode := range []string{"pass", "fail"} {
		config := writeCLIConfig(t, cliCheckConfig(t, mode))
		if err := run([]string{"verify", config, "--cwd", root}); err == nil {
			t.Fatal("verification without consent accepted")
		}
		for _, flags := range [][]string{nil, {"--compact"}} {
			args := append([]string{"verify", config, "--cwd", root, "--execute"}, flags...)
			if err := run(args); (err == nil) != (mode == "pass") {
				t.Fatalf("%s %v: %v", mode, flags, err)
			}
		}
	}
}

func TestCLIEval(t *testing.T) {
	installTestProcess(t, "codex")
	t.Setenv("TEST_PROVIDER_MODE", "success")
	root, head := testGitRepository(t)
	config := evalConfig{
		Scenario: "cli", Variant: "baseline", Provider: "codex", Model: "test-model",
		Prompt: "fixture", TimeoutSeconds: 10, MaxAttempts: 1, TokenBudget: 100,
		Protected: []string{"source.txt"}, Checks: cliCheckConfig(t, "pass"),
	}
	path := writeCLIConfig(t, config)
	if err := run([]string{"eval", path, "--cwd", root}); err == nil {
		t.Fatal("evaluation without consent accepted")
	}
	for _, flags := range [][]string{nil, {"--isolated"}} {
		args := append([]string{"eval", path, "--cwd", root, "--execute"}, flags...)
		if err := run(args); err != nil {
			t.Fatalf("eval %v: %v", flags, err)
		}
	}
	config.Checks = cliCheckConfig(t, "fail")
	if err := run([]string{"eval", writeCLIConfig(t, config), "--cwd", root, "--execute", "--isolated"}); err == nil {
		t.Fatal("failed isolated evaluation accepted")
	}
	out, err := deliveryExec(root, "git", "rev-parse", "HEAD")
	if err != nil || string(out) != head+"\n" {
		t.Fatalf("original revision changed: %q %v", out, err)
	}
	out, err = deliveryExec(root, "git", "status", "--porcelain")
	if err != nil || len(out) != 0 {
		t.Fatalf("original checkout modified: %q %v", out, err)
	}
}

func TestCLIAutopilot(t *testing.T) {
	installTestProcess(t, "codex")
	t.Setenv("TEST_PROVIDER_MODE", "success")
	root, data := autopilotFixture(t, "pass", 100)
	path := filepath.Join(t.TempDir(), "autopilot.json")
	writeFixture(t, path, string(data))
	args := []string{"autopilot", root, "test", path}
	if err := run(args); err == nil {
		t.Fatal("autopilot without consent accepted")
	}
	if err := run(append(args, "--execute")); err != nil {
		t.Fatal(err)
	}
	status, err := execute(root, "test", "status", Options{})
	if err != nil || status.ReadyForReview || len(status.Tasks) != 2 {
		t.Fatalf("unexpected status: %+v %v", status, err)
	}
	for _, task := range status.Tasks {
		if task.Status != TaskPassed {
			t.Fatalf("unfinished task: %+v", task)
		}
	}
}

func TestCLIReports(t *testing.T) {
	root := t.TempDir()
	trx := filepath.Join(root, "results.trx")
	writeFixture(t, trx, `<TestRun><Results><UnitTestResult testName="fixture" outcome="Passed"/></Results></TestRun>`)
	if err := run([]string{"trx", trx}); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, trx, `<TestRun><Results><UnitTestResult testName="fixture" outcome="Failed"/></Results></TestRun>`)
	if err := run([]string{"trx", trx}); err == nil {
		t.Fatal("failed TRX accepted")
	}
	path := writeCLIConfig(t, []usageObservation{{ID: "1", Provider: "codex", Model: "test", Scenario: "fixture", Variant: "baseline", Accepted: true}})
	if err := run([]string{"metrics", path}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"metrics", filepath.Join(root, "missing.json")}); err == nil {
		t.Fatal("missing metrics accepted")
	}
}
