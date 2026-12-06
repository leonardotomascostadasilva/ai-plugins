package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

type installFile struct {
	path         string
	data         []byte
	mode         os.FileMode
	original     []byte
	originalMode os.FileMode
	existed      bool
	remove       bool
}

func confined(root, relative string) (string, error) {
	path := root
	for _, part := range strings.Split(filepath.ToSlash(relative), "/") {
		if part == "" || part == "." || part == ".." {
			return "", errors.New("invalid installation path")
		}
		path = filepath.Join(path, part)
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("installation path contains a symlink")
		}
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil {
			return "", err
		}
		rel, err := filepath.Rel(root, resolved)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			return "", errors.New("installation path escapes project")
		}
	}
	return path, nil
}

func installCodex(repository, project string) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	return installFrom(repository, project, executable)
}

func installFrom(repository, project, executable string) error {
	root, err := filepath.Abs(project)
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}

	lock, err := acquireNamedLock(root, ".engineering-install.lock")
	if err != nil {
		return err
	}
	defer lock()

	const skill = ".agents/skills/engineering-mode/"
	manifestPath, err := confined(root, skill+".installed.json")
	if err != nil {
		return err
	}
	previous := map[string]string{}
	if err := readJSON(manifestPath, &previous); err != nil && !os.IsNotExist(err) {
		return err
	}

	sources, err := pstackInstallSources(repository)
	if err != nil {
		return err
	}

	binary := "engineering"
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	sources[skill+binary] = executable

	keys := make([]string, 0, len(sources))
	for key := range sources {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var files []installFile
	next := map[string]string{}
	for _, key := range keys {
		path, err := confined(root, key)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(sources[key])
		if err != nil {
			return err
		}
		current, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if err == nil && !bytes.Equal(current, data) && previous[key] != hash(current) {
			return fmt.Errorf("refusing to overwrite: %s", path)
		}
		mode := os.FileMode(0644)
		if key == skill+binary || strings.HasSuffix(key, ".sh") {
			mode = 0755
		}
		originalMode := mode
		if err == nil {
			info, statErr := os.Stat(path)
			if statErr != nil {
				return statErr
			}
			originalMode = info.Mode().Perm()
		}
		files = append(files, installFile{path: path, data: data, mode: mode, original: current, originalMode: originalMode, existed: err == nil})
		next[key] = hash(data)
	}
	// Retire only unchanged files owned by the previous installer.
	var retired []string
	for key := range previous {
		if _, present := next[key]; !present {
			retired = append(retired, key)
		}
	}
	sort.Strings(retired)
	for _, key := range retired {
		if !legacyInstallPath(key) {
			return fmt.Errorf("unknown retired managed path: %s", key)
		}
		path, err := confined(root, key)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if previous[key] != hash(data) {
			return fmt.Errorf("refusing to remove modified legacy file: %s", path)
		}
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		files = append(files, installFile{path: path, original: data, originalMode: info.Mode().Perm(), existed: true, remove: true})
	}

	var applied []installFile
	rollback := func(cause error) error {
		for i := len(applied) - 1; i >= 0; i-- {
			file := applied[i]
			var err error
			if file.existed {
				err = writeAtomic(file.path, file.original, file.originalMode)
			} else {
				err = os.Remove(file.path)
			}
			if err != nil {
				cause = errors.Join(cause, fmt.Errorf("rollback %s: %w", file.path, err))
			}
		}
		return cause
	}
	for _, file := range files {
		if file.remove {
			if err := os.Remove(file.path); err != nil {
				return rollback(err)
			}
			applied = append(applied, file)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(file.path), 0755); err != nil {
			return rollback(err)
		}
		if file.existed && bytes.Equal(file.original, file.data) && (runtime.GOOS == "windows" || file.originalMode == file.mode) {
			continue
		}
		if err := writeAtomic(file.path, file.data, file.mode); err != nil {
			return rollback(err)
		}
		applied = append(applied, file)
	}
	if err := save(manifestPath, next); err != nil {
		return rollback(err)
	}
	fmt.Printf("%d files installed or already present\n", len(files))
	return nil
}

func writeAtomic(path string, data []byte, mode os.FileMode) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".install-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	if err := file.Chmod(mode); err != nil {
		_ = file.Close()
		return err
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return replaceFile(file.Name(), path)
}
