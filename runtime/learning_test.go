package main

import (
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
