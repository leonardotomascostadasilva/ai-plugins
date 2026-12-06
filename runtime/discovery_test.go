package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalDiscovery(t *testing.T) {
	root := t.TempDir()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	if output, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("%s: %v", output, err)
	}
	writeFixture(t, filepath.Join(root, ".gitignore"), "ignored.txt\n")
	writeFixture(t, filepath.Join(root, "source.cs"), "needle")
	writeFixture(t, filepath.Join(root, "ignored.txt"), "needle")
	if err := os.Mkdir(filepath.Join(root, ".engineering"), 0700); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(root, ".engineering", "secret"), "needle")
	result, err := searchSources(root, "needle")
	if err != nil || len(result.Items) != 1 || !strings.Contains(result.Items[0], "source.cs:1:") {
		t.Fatalf("unexpected search: %+v %v", result, err)
	}
	paths, err := listSources(root, "source")
	if err != nil || len(paths.Items) != 1 || paths.Items[0] != "source.cs" {
		t.Fatalf("unexpected paths: %+v %v", paths, err)
	}
}

func TestDiscoveryBufferDiscardsOverflowWithoutShortWrite(t *testing.T) {
	var buffer discoveryBuffer
	data := make([]byte, 20000)
	n, err := buffer.Write(data)
	if err != nil || n != len(data) || !buffer.truncated || len(buffer.data) != 16384 {
		t.Fatalf("unexpected result: n=%d err=%v buffered=%d truncated=%v", n, err, len(buffer.data), buffer.truncated)
	}
}
