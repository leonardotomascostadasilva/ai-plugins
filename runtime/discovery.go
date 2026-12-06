package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type discoveryResult struct {
	Items     []string `json:"items"`
	Truncated bool     `json:"truncated,omitempty"`
}

func discoveryRoot(project string) (string, error) {
	root, err := filepath.Abs(project)
	if err != nil {
		return "", err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(filepath.Join(root, ".git")); err != nil {
		return "", errors.New("discovery requires Git worktree root")
	}
	return root, nil
}

func listSources(project, prefix string) (discoveryResult, error) {
	root, err := discoveryRoot(project)
	if err != nil {
		return discoveryResult{}, err
	}
	paths, err := gitSourceFiles(root)
	if err != nil {
		return discoveryResult{}, err
	}
	result := discoveryResult{Items: []string{}}
	for _, name := range paths {
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		if len(result.Items) == 100 {
			result.Truncated = true
			break
		}
		result.Items = append(result.Items, boundedText(name, 256))
	}
	return result, nil
}

type discoveryBuffer struct {
	data      []byte
	truncated bool
}

func (b *discoveryBuffer) Write(data []byte) (int, error) {
	room := 16384 - len(b.data)
	size := len(data)
	n := size
	if n > room {
		b.truncated = true
		data = data[:room]
	}
	b.data = append(b.data, data...)
	return size, nil
}

func searchSources(project, query string) (discoveryResult, error) {
	if !nonempty(query) || len(query) > 256 || strings.ContainsAny(query, "\r\n\x00") {
		return discoveryResult{}, errors.New("literal query must be 1-256 bytes on one line")
	}
	root, err := discoveryRoot(project)
	if err != nil {
		return discoveryResult{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-C", root, "grep", "--untracked", "--exclude-standard", "-n", "-I", "-F", "-e", query, "--", ".", ":(exclude).engineering", ":(exclude).engineering/**")
	cmd.Env = append(os.Environ(), "GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=")
	var buffer discoveryBuffer
	cmd.Stdout = &buffer
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if ctx.Err() != nil || !errors.As(err, &exit) || exit.ExitCode() != 1 {
			return discoveryResult{}, err
		}
	}
	result := discoveryResult{Items: []string{}, Truncated: buffer.truncated}
	for _, line := range strings.Split(strings.ToValidUTF8(string(buffer.data), "\uFFFD"), "\n") {
		if line == "" {
			continue
		}
		if len(result.Items) == 20 {
			result.Truncated = true
			break
		}
		if len(line) > 512 {
			result.Truncated = true
		}
		result.Items = append(result.Items, boundedText(line, 512))
	}
	return result, nil
}

func indexCommand(args []string) error {
	if len(args) < 1 || len(args) > 2 {
		return errors.New("usage: engineering index PROJECT [PREFIX]")
	}
	prefix := ""
	if len(args) == 2 {
		prefix = args[1]
	}
	result, err := listSources(args[0], prefix)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}

func searchCommand(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: engineering search PROJECT LITERAL")
	}
	result, err := searchSources(args[0], args[1])
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}
