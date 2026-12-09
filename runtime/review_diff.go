package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func prepareReviewDiff(parent context.Context, root, run, spec string) (string, string, error) {
	var base string
	for _, line := range strings.Split(spec, "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "Review-Base:"); ok {
			value = strings.TrimSpace(value)
			if base != "" || !gitOIDPattern.MatchString(value) {
				return "", "", errors.New("Review-Base requires a unique full Git commit ID")
			}
			base = value
		}
	}
	plan, err := specDigestField(spec, "Plan-SHA256")
	if err != nil {
		return "", "", err
	}
	if base == "" {
		if plan != "" {
			return "", "", errors.New("approved Review-Base is required to review the planned candidate")
		}
		return "", "", nil
	}
	if _, err := discoveryRoot(root); err != nil {
		return "", "", err
	}
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	revision, err := reviewGitOutput(ctx, root, "rev-parse", "--verify", base+"^{commit}")
	if err != nil || strings.TrimSpace(string(revision)) != base {
		return "", "", errors.New("Review-Base must identify a local Git commit")
	}
	diff, err := reviewGitOutput(ctx, root, "diff", "--no-ext-diff", "--no-textconv", base, "--", ".", ":(exclude).engineering")
	if err != nil {
		return "", "", err
	}
	untracked, err := reviewGitOutput(ctx, root, "ls-files", "-z", "--others", "--exclude-standard", "--", ".", ":(exclude).engineering")
	if err != nil {
		return "", "", err
	}
	if len(diff) == 0 && len(untracked) == 0 {
		return "", "", errors.New("candidate has no source differences against Review-Base")
	}
	var artifact strings.Builder
	fmt.Fprintf(&artifact, "Approved base %s\n\nTracked file diff\n", base)
	artifact.Write(diff)
	artifact.WriteString("\nNew files to inspect in the project\n")
	for _, name := range strings.Split(string(untracked), "\x00") {
		if name != "" {
			fmt.Fprintf(&artifact, "%q\n", name)
		}
	}
	path := filepath.Join(run, "review-diff.txt")
	data := []byte(artifact.String())
	if err := writeAtomic(path, data, 0600); err != nil {
		return "", "", err
	}
	return path, hash(data), nil
}

func reviewGitOutput(ctx context.Context, root string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=")
	cmd.WaitDelay = 2 * time.Second
	var output providerOutput
	cmd.Stdout = &output
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("unable to read local Git %s: %w", args[0], err)
	}
	if output.overflow {
		return nil, errors.New("candidate review artifact exceeds the output limit")
	}
	return output.buffer.Bytes(), nil
}
