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

	config := filepath.Join(root, ".codex", "agents", "poteto-agent.toml")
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
	if len(sources) < 80 {
		t.Fatalf("incomplete pstack installation: %d files", len(sources))
	}
}

func TestInstallerMigratesOnlyOwnedLegacyFiles(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(t.TempDir(), "engineering")
	writeFixture(t, binary, "binary fixture")
	const legacy = ".agents/skills/fstack/SKILL.md"
	const manifest = ".agents/skills/engineering-mode/.installed.json"
	for _, rel := range []string{legacy, manifest, ".codex/config.toml"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0755); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(root, legacy)
	config := filepath.Join(root, ".codex/config.toml")
	writeFixture(t, config, "personal config")
	writeFixture(t, path, "legacy router")
	if err := save(filepath.Join(root, manifest), map[string]string{legacy: hash([]byte("legacy router"))}); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, path, "user edited router")
	if err := installFrom("..", root, binary); err == nil {
		t.Fatal("modified old skill removed")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "user edited router" {
		t.Fatal("modified old skill was not preserved")
	}
	if _, err := os.Stat(filepath.Join(root, ".agents/skills/poteto-mode/SKILL.md")); !os.IsNotExist(err) {
		t.Fatalf("partial install after refusal: %v", err)
	}
	writeFixture(t, path, "legacy router")
	if err := installFrom("..", root, binary); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("obsolete managed skill remains: %v", err)
	}
	if data, err := os.ReadFile(config); err != nil || string(data) != "personal config" {
		t.Fatal("unmanaged project config changed")
	}
	if err := installFrom("..", root, binary); err != nil {
		t.Fatal(err)
	}
}
