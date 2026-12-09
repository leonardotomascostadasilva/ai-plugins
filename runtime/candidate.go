package main

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// fingerprint covers the project tree, excluding Git metadata and runtime state.
// It is a cooperative snapshot, not isolation against concurrent edits.
func fingerprint(project string) (string, error) {
	return fingerprintExcept(project, nil)
}

func fingerprintExcept(project string, excluded map[string]bool) (string, error) {
	root, err := filepath.Abs(project)
	if err != nil {
		return "", err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	digest := sha256.New()
	visit := func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == root {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(relative)
		if excluded[name] && !entry.IsDir() {
			return nil
		}
		if name == ".git" || name == ".engineering" || strings.HasPrefix(name, ".engineering/") {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		var content [32]byte
		kind := "file"
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			kind = "link"
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			content = sha256.Sum256([]byte(target))
		case info.Mode().IsRegular():
			file, err := os.Open(path)
			if err != nil {
				return err
			}
			h := sha256.New()
			_, copyErr := io.Copy(h, file)
			closeErr := file.Close()
			if err := errors.Join(copyErr, closeErr); err != nil {
				return err
			}
			copy(content[:], h.Sum(nil))
		default:
			return fmt.Errorf("unsupported candidate file: %s", name)
		}
		for _, field := range []string{name, kind, fmt.Sprintf("%o", info.Mode().Perm()&0111)} {
			var size [8]byte
			binary.BigEndian.PutUint64(size[:], uint64(len(field)))
			_, _ = digest.Write(size[:])
			_, _ = io.WriteString(digest, field)
		}
		_, _ = digest.Write(content[:])
		return nil
	}
	if _, statErr := os.Lstat(filepath.Join(root, ".git")); statErr == nil {
		paths, listErr := gitSourceFiles(root)
		if listErr != nil {
			return "", listErr
		}
		for _, name := range paths {
			path := filepath.Join(root, filepath.FromSlash(name))
			info, statErr := os.Lstat(path)
			if os.IsNotExist(statErr) {
				continue
			}
			if statErr != nil {
				return "", statErr
			}
			parent, resolveErr := filepath.EvalSymlinks(filepath.Dir(path))
			if resolveErr != nil || parent != filepath.Dir(path) || info.IsDir() {
				return "", fmt.Errorf("unsupported candidate path: %s", name)
			}
			if err := visit(path, fs.FileInfoToDirEntry(info), nil); err != nil {
				return "", err
			}
		}
	} else if os.IsNotExist(statErr) {
		err = filepath.WalkDir(root, visit)
	} else {
		return "", statErr
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("sha256:%x", digest.Sum(nil)), nil
}

func candidateCurrent(project string, state State) (bool, error) {
	if state.CandidateFingerprint == "" || state.Candidate == nil {
		return false, nil
	}
	if !strings.HasPrefix(state.CandidateFingerprint, "sha256:") {
		return false, errors.New("invalid candidate fingerprint")
	}
	current, err := fingerprint(project)
	return current == state.CandidateFingerprint, err
}
