package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestRepositoryValidation(t *testing.T) {
	if err := validateRepository(".."); err != nil {
		t.Fatal(err)
	}
}

func TestInstallerPreservesUserChanges(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(t.TempDir(), "engineering")
	writeFixture(t, binary, "binary fixture")

	if err := installFrom("..", root, binary); err != nil {
		t.Fatal(err)
	}
	if err := installFrom("..", root, binary); err != nil {
		t.Fatal(err)
	}

	config := filepath.Join(root, ".codex", "agents", "maestro-agent.toml")
	writeFixture(t, config, "user configuration")

	if err := installFrom("..", root, binary); err == nil {
		t.Fatal("installer overwrote user configuration")
	}
	data, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "user configuration" {
		t.Fatal("user configuration changed")
	}
}

func TestInstallerUpgradesOwnedFiles(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(t.TempDir(), "engineering")
	writeFixture(t, binary, "first binary")

	if err := installFrom("..", root, binary); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, binary, "second binary")
	if err := installFrom("..", root, binary); err != nil {
		t.Fatal(err)
	}
}

func TestInstallerIncludesPstack(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(t.TempDir(), "engineering")
	writeFixture(t, binary, "binary fixture")
	if err := installFrom("..", root, binary); err != nil {
		t.Fatal(err)
	}
	sources, err := pstackInstallSources("..")
	if err != nil {
		t.Fatal(err)
	}
	for dest, source := range sources {
		want, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, filepath.FromSlash(dest))
		got, err := os.ReadFile(path)
		if err != nil || string(want) != string(got) {
			t.Fatalf("installed component drift: %s: %v", dest, err)
		}
		if filepath.Ext(path) == ".sh" && runtime.GOOS != "windows" {
			info, err := os.Stat(path)
			if err != nil || info.Mode().Perm()&0100 == 0 {
				t.Fatalf("script is not executable: %s: %v", path, err)
			}
		}
	}
	runtimeFile := "engineering"
	if runtime.GOOS == "windows" {
		runtimeFile += ".exe"
	}
	bin := filepath.Join(root, ".agents", "skills", "maestro-mode", runtimeFile)
	if data, err := os.ReadFile(bin); err != nil || string(data) != "binary fixture" {
		t.Fatalf("missing Pstack runtime: %v", err)
	}
	if len(sources) < 80 {
		t.Fatalf("incomplete pstack installation: %d files", len(sources))
	}
}
