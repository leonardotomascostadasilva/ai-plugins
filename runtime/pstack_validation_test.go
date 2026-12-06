package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPstackGitBlobIdentity(t *testing.T) {
	if got := gitBlobID(nil); got != "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391" {
		t.Fatalf("unexpected empty Git blob: %s", got)
	}
}

func TestPstackInventoryRejectsMissingOrInvalid(t *testing.T) {
	root := t.TempDir()
	plugin := filepath.Join(root, "plugins", "pstack")
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := validatePstack(root, plugin); err == nil {
		t.Fatal("accepted absent inventory")
	}
	writeFixture(t, filepath.Join(root, "docs", "pstack-upstream-inventory.tsv"), "path\tupstream_git_blob\tport_status\tactive_git_blob\n")
	if err := validatePstack(root, plugin); err == nil {
		t.Fatal("accepted incomplete inventory")
	}
	if err := validatePstack(root, filepath.Join(root, "wrong")); err == nil {
		t.Fatal("accepted wrong plugin root")
	}
}
