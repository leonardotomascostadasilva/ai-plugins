package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func newEvalEvidenceDir(root, target string) (string, error) {
	absolute, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(absolute))
	if err != nil {
		return "", err
	}
	path := filepath.Join(parent, filepath.Base(absolute))
	relative, err := filepath.Rel(root, path)
	if err == nil && (relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(os.PathSeparator)))) {
		return "", errors.New("evidence directory must be outside the repository")
	}
	if err := os.Mkdir(path, 0700); err != nil {
		return "", err
	}
	return path, nil
}

func writeEvalEvidence(dir, name string, data []byte) error {
	file, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(data)
	return errors.Join(writeErr, file.Close())
}

func captureEvalGit(root, dir, name string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=")
	var output providerOutput
	cmd.Stdout = &output
	if err := cmd.Run(); err != nil {
		return err
	}
	if output.overflow {
		return errors.New("Git evidence exceeds capture limit")
	}
	return writeEvalEvidence(dir, name, output.buffer.Bytes())
}

func evaluateWithEvidence(ctx context.Context, root string, config evalConfig, target string, runner providerRunner) (result evalResult, runErr error) {
	dir, err := newEvalEvidenceDir(root, target)
	if err != nil {
		return result, err
	}
	attempt := 0
	wrapped := func(ctx context.Context, request providerRequest) (providerResult, error) {
		attempt++
		name := fmt.Sprintf("provider-%02d.json", attempt)
		request.Capture = func(data []byte) error {
			return writeEvalEvidence(dir, name, data)
		}
		return runner(ctx, request)
	}
	runErr = isolatedWorktree(root, func(path, revision string) error {
		var evalErr error
		result, evalErr = evaluate(ctx, path, config, wrapped)
		result.Revision = revision
		diffErr := captureEvalGit(path, dir, "tracked.diff", "diff", "--no-ext-diff", "--no-textconv", "--binary", revision, "--")
		statusErr := captureEvalGit(path, dir, "status.z", "status", "--porcelain=v1", "-z", "--untracked-files=all")
		headErr := captureEvalGit(path, dir, "final-head.txt", "rev-parse", "HEAD")
		return errors.Join(evalErr, diffErr, statusErr, headErr)
	})
	if runErr != nil {
		result.Accepted = false
	}
	data, err := json.MarshalIndent(result, "", "  ")
	if err == nil {
		err = writeEvalEvidence(dir, "result.json", data)
	}
	if err != nil {
		result.Accepted = false
	}
	return result, errors.Join(runErr, err)
}
