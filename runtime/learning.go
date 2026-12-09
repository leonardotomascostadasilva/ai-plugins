package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type learningIdentity struct {
	SHA256 string `json:"sha256"`
}

type learningIndex struct {
	Version   int                `json:"version"`
	Processed []learningIdentity `json:"processed"`
}

type learningReview struct {
	Agents  string             `json:"agents_sha256"`
	Sources []learningIdentity `json:"sources"`
	Pending []learningIdentity `json:"pending"`
}

func learningDigest(root, relative string, absent bool) (string, error) {
	if filepath.IsAbs(relative) || filepath.VolumeName(relative) != "" || relative == "." || relative == "" {
		return "", errors.New("workspace-relative file required")
	}
	// Canonicalize the trusted workspace root before checking its descendants.
	// macOS temporary directories commonly have a /var -> /private/var alias.
	root, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	path := filepath.Join(root, relative)
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", errors.New("learning source escapes workspace")
	}
	resolved, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil || resolved != filepath.Dir(path) {
		return "", errors.New("learning source parent must not be a symlink")
	}
	info, err := os.Lstat(path)
	if absent && os.IsNotExist(err) {
		return "absent", nil
	}
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() > 4<<20 {
		return "", errors.New("learning source must be a bounded regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, (4<<20)+1))
	if err != nil || len(data) > 4<<20 {
		return "", errors.New("learning source too large or unreadable")
	}
	return hash(data), nil
}

func loadLearningIndex(path string) (learningIndex, error) {
	index := learningIndex{Version: 1, Processed: []learningIdentity{}}
	if err := gardenRead(path, &index); err != nil && !os.IsNotExist(err) {
		return index, err
	}
	if index.Version != 1 || index.Processed == nil || len(index.Processed) > 4096 {
		return index, errors.New("invalid learning index")
	}
	seen := make(map[string]bool)
	for _, item := range index.Processed {
		if !checksHashPattern.MatchString(item.SHA256) || seen[item.SHA256] {
			return index, errors.New("invalid or duplicate learning identity")
		}
		seen[item.SHA256] = true
	}
	return index, nil
}

func inspectLearning(root string, index learningIndex, sources []string) (learningReview, error) {
	out := learningReview{Sources: []learningIdentity{}, Pending: []learningIdentity{}}
	if len(sources) == 0 || len(sources) > 32 {
		return out, errors.New("one to 32 explicit sources required")
	}
	var err error
	out.Agents, err = learningDigest(root, "AGENTS.md", true)
	if err != nil {
		return out, err
	}
	seen, processed := make(map[string]bool), make(map[string]bool)
	for _, item := range index.Processed {
		processed[item.SHA256] = true
	}
	for _, source := range sources {
		digest, err := learningDigest(root, source, false)
		if err != nil {
			return out, err
		}
		if seen[digest] {
			continue
		}
		seen[digest] = true
		item := learningIdentity{SHA256: digest}
		out.Sources = append(out.Sources, item)
		if !processed[digest] {
			out.Pending = append(out.Pending, item)
		}
	}
	sort.Slice(out.Sources, func(i, j int) bool { return out.Sources[i].SHA256 < out.Sources[j].SHA256 })
	sort.Slice(out.Pending, func(i, j int) bool { return out.Pending[i].SHA256 < out.Pending[j].SHA256 })
	return out, nil
}

func learningCommand(args []string) error {
	if len(args) < 3 || (args[1] != "inspect" && args[1] != "record") {
		return errors.New("usage: engineering learning PROJECT inspect SOURCE... | record REVIEW_SHA256 --confirm SOURCE...")
	}
	root, err := discoveryRoot(args[0])
	if err != nil {
		return err
	}
	dir := root
	for _, part := range []string{".pstack", "learning"} {
		dir = filepath.Join(dir, part)
		if args[1] == "record" {
			if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
				return err
			}
		}
		info, err := os.Lstat(dir)
		if args[1] == "inspect" && os.IsNotExist(err) {
			continue
		}
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return errors.New("invalid learning state directory")
		}
	}
	sources := args[2:]
	if args[1] == "record" {
		if len(args) < 5 || args[3] != "--confirm" || !checksHashPattern.MatchString(args[2]) {
			return errors.New("approved review digest and explicit confirmation required")
		}
		sources = args[4:]
		unlock, err := acquireNamedLock(dir, ".lock")
		if err != nil {
			return err
		}
		defer unlock()
	}
	path := filepath.Join(dir, "index.json")
	index, err := loadLearningIndex(path)
	if err != nil {
		return err
	}
	review, err := inspectLearning(root, index, sources)
	if err != nil {
		return err
	}
	data, err := json.Marshal(review)
	if err != nil {
		return err
	}
	digest := hash(data)
	if args[1] == "record" {
		if digest != args[2] {
			return errors.New("learning review changed; inspect and approve again")
		}
		if len(index.Processed)+len(review.Pending) > 4096 {
			return errors.New("learning index capacity exceeded")
		}
		index.Processed = append(index.Processed, review.Pending...)
		if err := save(path, index); err != nil {
			return err
		}
	}
	return json.NewEncoder(os.Stdout).Encode(struct {
		learningReview
		Digest string `json:"review_sha256"`
	}{review, digest})
}
