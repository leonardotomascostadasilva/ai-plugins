package main

import (
	"path/filepath"
	"testing"
)

func TestFormatCheckTargets(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, filepath.Join(root, "main.go"), "package main")
	writeFixture(t, filepath.Join(root, "App.slnx"), "<Solution/>")
	check, err := formatCheck(root, "go", "main.go")
	if err != nil || len(check.Argv) != 3 || check.Argv[0] != "gofmt" {
		t.Fatalf("unexpected Go command: %+v %v", check, err)
	}
	check, err = formatCheck(root, "csharp", "App.slnx")
	if err != nil || check.Argv[len(check.Argv)-1] != "--no-restore" {
		t.Fatalf("unexpected C# command: %+v %v", check, err)
	}
	for _, name := range []string{"../escape.go", "missing.go", "App.slnx"} {
		if _, err := formatCheck(root, "go", name); err == nil {
			t.Fatalf("accepted invalid target %s", name)
		}
	}
	if err := fixCommand([]string{root, "run", "--language", "go", "--file", "main.go"}); err == nil {
		t.Fatal("unconfirmed formatting accepted")
	}
}
