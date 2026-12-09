package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLearningIncremental(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, filepath.Join(root, "source.txt"), "first")
	index := learningIndex{Version: 1, Processed: []learningIdentity{}}
	review, err := inspectLearning(root, index, []string{"source.txt", "source.txt"})
	if err != nil || len(review.Pending) != 1 || review.Agents != "absent" {
		t.Fatalf("unexpected review: %+v %v", review, err)
	}
	index.Processed = append(index.Processed, review.Pending...)
	path := filepath.Join(root, "index.json")
	if err := save(path, index); err != nil {
		t.Fatal(err)
	}
	index, err = loadLearningIndex(path)
	if err != nil {
		t.Fatal(err)
	}
	review, err = inspectLearning(root, index, []string{"source.txt"})
	if err != nil || len(review.Pending) != 0 {
		t.Fatalf("unchanged source: %+v %v", review, err)
	}
	writeFixture(t, filepath.Join(root, "source.txt"), "second")
	review, err = inspectLearning(root, index, []string{"source.txt"})
	if err != nil || len(review.Pending) != 1 {
		t.Fatalf("changed source: %+v %v", review, err)
	}
	if _, err := inspectLearning(root, index, []string{"../outside"}); err == nil {
		t.Fatal("escape accepted")
	}
	if err := os.WriteFile(path, []byte(`{"version":2,"processed":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadLearningIndex(path); err == nil {
		t.Fatal("invalid index accepted")
	}
}

func TestLearningRootAlias(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, filepath.Join(root, "source.txt"), "content")
	alias := filepath.Join(t.TempDir(), "workspace")
	if err := os.Symlink(root, alias); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	digest, err := learningDigest(alias, "source.txt", false)
	if err != nil || digest != hash([]byte("content")) {
		t.Fatalf("workspace alias rejected: %s %v", digest, err)
	}
	outside := t.TempDir()
	writeFixture(t, filepath.Join(outside, "secret.txt"), "secret")
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}
	if _, err := learningDigest(alias, filepath.Join("escape", "secret.txt"), false); err == nil {
		t.Fatal("symlink escape accepted")
	}
	if err := os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(root, "link.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := learningDigest(alias, "link.txt", false); err == nil {
		t.Fatal("file symlink accepted")
	}
}

func TestLearningCommandLifecycle(t *testing.T) {
	root, _ := testGitRepository(t)
	source := "source.txt"
	path := filepath.Join(root, ".pstack", "learning", "index.json")
	if err := learningCommand([]string{root, "inspect", source}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("inspection wrote index")
	}
	index, err := loadLearningIndex(path)
	if err != nil {
		t.Fatal(err)
	}
	review, err := inspectLearning(root, index, []string{source})
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(review)
	if err != nil {
		t.Fatal(err)
	}
	digest := hash(data)
	if err := learningCommand([]string{root, "record", digest, "--confirm", source}); err != nil {
		t.Fatal(err)
	}
	index, err = loadLearningIndex(path)
	if err != nil || len(index.Processed) != 1 {
		t.Fatalf("index not persisted: %+v %v", index, err)
	}
	if err := learningCommand([]string{root, "record", digest, "--confirm", source}); err == nil {
		t.Fatal("stale review accepted")
	}
	review, err = inspectLearning(root, index, []string{source})
	if err != nil || len(review.Pending) != 0 {
		t.Fatalf("unchanged source reprocessed: %+v %v", review, err)
	}
}
