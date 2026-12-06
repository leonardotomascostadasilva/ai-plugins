package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Only copied test binaries act as local subprocess fixtures. They never call a provider.
func init() {
	if os.Getenv("ENGINEERING_TEST_PROCESS") != "1" {
		return
	}
	path, err := os.Executable()
	if err != nil {
		return
	}
	name := strings.TrimSuffix(filepath.Base(path), ".exe")
	if name == "codex" || name == "claude" {
		testProviderProcess(name)
		os.Exit(0)
	}
	if name != "gh" {
		return
	}
	args := os.Args[1:]
	if len(args) < 2 || args[0] != "pr" {
		os.Exit(99)
	}
	switch args[1] {
	case "list":
		if os.Getenv("TEST_GH_LIST_FAIL") == "1" {
			os.Exit(2)
		}
		data := os.Getenv("TEST_GH_PRS")
		marker := os.Getenv("TEST_GH_MARKER")
		if marker != "" {
			if _, err := os.Stat(marker); err == nil {
				data = os.Getenv("TEST_GH_AFTER")
			}
		}
		fmt.Print(data)
	case "checks":
		if marker := os.Getenv("TEST_GH_MARKER"); marker != "" {
			if err := os.WriteFile(marker, nil, 0600); err != nil {
				os.Exit(99)
			}
		}
		fmt.Print(os.Getenv("TEST_GH_CHECKS"))
		switch os.Getenv("TEST_GH_EXIT") {
		case "1":
			os.Exit(1)
		case "8":
			os.Exit(8)
		case "2":
			os.Exit(2)
		}
	default:
		os.Exit(99)
	}
	os.Exit(0)
}

func installTestProcess(t *testing.T, name string) {
	t.Helper()
	source, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	target := filepath.Join(bin, name)
	input, err := os.Open(source)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	output, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
	if err != nil {
		t.Fatal(err)
	}
	_, copyErr := io.Copy(output, input)
	closeErr := output.Close()
	if copyErr != nil || closeErr != nil {
		t.Fatalf("copy subprocess fixture: %v %v", copyErr, closeErr)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("ENGINEERING_TEST_PROCESS", "1")
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	found, err := exec.LookPath(name)
	if err != nil || found != target {
		t.Fatalf("test executable not selected: %q %v", found, err)
	}
}

func testGitRepository(t *testing.T) (string, string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) string {
		t.Helper()
		out, err := deliveryExec(root, "git", args...)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-b", "main")
	git("config", "user.name", "Test")
	git("config", "user.email", "test@example.invalid")
	git("config", "commit.gpgsign", "false")
	writeFixture(t, filepath.Join(root, ".gitignore"), ".engineering/\n")
	writeFixture(t, filepath.Join(root, "source.txt"), "fixture")
	git("add", ".gitignore", "source.txt")
	git("commit", "-m", "fixture")
	return root, git("rev-parse", "HEAD")
}

func testProviderProcess(name string) {
	switch os.Getenv("TEST_PROVIDER_MODE") {
	case "exit":
		os.Exit(3)
	case "slow":
		time.Sleep(10 * time.Second)
	case "overflow":
		fmt.Print(strings.Repeat("x", providerOutputLimit+1))
	case "invalid":
		fmt.Print("not JSON")
	case "success":
		if len(os.Args) < 3 || os.Args[len(os.Args)-2] != "--" {
			os.Exit(99)
		}
		if name == "codex" {
			fmt.Println(`{"type":"turn.completed","usage":{"input_tokens":10,"output_tokens":5}}`)
		} else {
			fmt.Println(`{"type":"result","subtype":"success","usage":{"input_tokens":10,"output_tokens":5,"cache_read_input_tokens":2,"cache_creation_input_tokens":3}}`)
		}
	default:
		os.Exit(99)
	}
}
