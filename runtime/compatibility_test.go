package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCompatibilitySignals(t *testing.T) {
	root := t.TempDir()
	for _, path := range []string{"go.mod", "src/Api/Api.csproj", "src/Tests/OrderTests.cs", "README.md", "AGENTS.md", ".github/workflows/ci.yml"} {
		writeCompatibilityFixture(t, filepath.Join(root, path))
	}
	got, err := scanCompatibility(root)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Go || !got.Dotnet || !got.Tests || !got.Docs || !got.Instructions || !got.CI || got.Behavior != "UNVERIFIED" {
		t.Fatalf("unexpected signals: %+v", got)
	}
}

func TestCompatibilityIgnoresGeneratedFiles(t *testing.T) {
	root := t.TempDir()
	writeCompatibilityFixture(t, filepath.Join(root, "obj", "Fake.csproj"))
	writeCompatibilityFixture(t, filepath.Join(root, "vendor", "fake_test.go"))
	got, err := scanCompatibility(root)
	if err != nil || got.Dotnet || got.Tests || got.Go {
		t.Fatalf("unexpected signals: %+v, %v", got, err)
	}
	file := filepath.Join(root, "not-directory")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := scanCompatibility(file); err == nil {
		t.Fatal("accepted non-directory")
	}
}

func writeCompatibilityFixture(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, path, "")
}
