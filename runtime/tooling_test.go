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

func TestInstallerIncludesPstack(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(t.TempDir(), "engineering")
	writeFixture(t, binary, "binary fixture")
	if err := installFrom("..", root, binary); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"SKILL.md", "references/principles.md", "references/handoff.md", "playbooks/feature.md", "playbooks/bugfix.md", "playbooks/resume.md"} {
		source, err := os.ReadFile(filepath.Join("..", "plugins", "engineering", "skills", "pstack", filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		installed, err := os.ReadFile(filepath.Join(root, ".agents", "skills", "pstack", filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		if string(source) != string(installed) {
			t.Fatalf("installed component drift: %s", rel)
		}
	}
}
