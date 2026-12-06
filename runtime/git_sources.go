package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Only use at a Git worktree root; fail closed if Git cannot enumerate it.
func gitSourceFiles(root string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", ".")
	cmd.Env = append(os.Environ(), "GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("list candidate sources: %w", err)
	}
	seen := make(map[string]bool)
	for _, name := range strings.Split(string(output), "\x00") {
		if name == "" || name == ".engineering" || strings.HasPrefix(name, ".engineering/") {
			continue
		}
		if !filepath.IsLocal(filepath.FromSlash(name)) {
			return nil, fmt.Errorf("invalid Git path: %q", name)
		}
		seen[name] = true
	}
	paths := make([]string, 0, len(seen))
	for name := range seen {
		paths = append(paths, name)
	}
	sort.Strings(paths)
	return paths, nil
}
