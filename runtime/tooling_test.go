package main

import (
	"os"
	"path/filepath"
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

	config := filepath.Join(root, ".codex", "config.toml")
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
