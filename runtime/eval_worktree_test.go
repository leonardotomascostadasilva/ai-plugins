package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsolatedWorktree(t *testing.T) {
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
	file := filepath.Join(root, "original.txt")
	if err := os.WriteFile(file, []byte("committed"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "original.txt")
	git("commit", "-m", "fixture")
	head := git("rev-parse", "HEAD")
	if err := os.WriteFile(file, []byte("uncommitted"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, fail := range []bool{false, true} {
		var workspace string
		err := isolatedWorktree(root, func(path, revision string) error {
			workspace = path
			if revision != head {
				t.Fatal("wrong revision")
			}
			target := filepath.Join(path, "original.txt")
			data, err := os.ReadFile(target)
			if err != nil || string(data) != "committed" {
				t.Fatalf("not a fresh committed fixture: %q %v", data, err)
			}
			if err := os.WriteFile(target, []byte("agent edit"), 0600); err != nil {
				return err
			}
			if fail {
				return errors.New("evaluation failure")
			}
			return nil
		})
		if (err != nil) != fail || workspace == "" {
			t.Fatalf("unexpected result: %v", err)
		}
		if _, err := os.Stat(workspace); !os.IsNotExist(err) {
			t.Fatal("disposable worktree not removed")
		}
		data, err := os.ReadFile(file)
		if err != nil || string(data) != "uncommitted" || git("rev-parse", "HEAD") != head {
			t.Fatal("original checkout changed")
		}
		if strings.Count(git("worktree", "list", "--porcelain"), "worktree ") != 1 {
			t.Fatal("unexpected retained worktree")
		}
	}
}
