package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func isolatedWorktree(root string, work func(string, string) error) (runErr error) {
	top, err := deliveryExec(root, "git", "rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}
	repo, err := filepath.EvalSymlinks(strings.TrimSpace(string(top)))
	if err != nil {
		return err
	}
	if relative, err := filepath.Rel(repo, root); err != nil || relative != "." {
		return errors.New("isolated evaluation requires repository root")
	}
	raw, err := deliveryExec(repo, "git", "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return err
	}
	revision := strings.TrimSpace(string(raw))
	if !deliverySHAPattern.MatchString(revision) {
		return errors.New("invalid source commit")
	}
	parent, err := os.MkdirTemp("", "engineering-eval-")
	if err != nil {
		return err
	}
	path := filepath.Join(parent, "workspace")
	if _, err := deliveryExec(repo, "git", "worktree", "add", "--detach", path, revision); err != nil {
		// Preserve any partial checkout and metadata for explicit inspection.
		_ = os.Remove(parent)
		return fmt.Errorf("worktree creation failed at %s: %w", path, err)
	}
	defer func() {
		// Only the disposable path generated above may be discarded.
		if _, err := deliveryExec(repo, "git", "worktree", "remove", "--force", path); err != nil {
			runErr = errors.Join(runErr, fmt.Errorf("worktree cleanup failed at %s: %w", path, err))
			return
		}
		if err := os.Remove(parent); err != nil {
			runErr = errors.Join(runErr, err)
		}
	}()
	return work(path, revision)
}

func evaluateIsolated(ctx context.Context, root string, config evalConfig, runner providerRunner) (result evalResult, err error) {
	err = isolatedWorktree(root, func(path, revision string) error {
		var runErr error
		result, runErr = evaluate(ctx, path, config, runner)
		result.Revision = revision
		return runErr
	})
	if err != nil {
		result.Accepted = false
	}
	return result, err
}
