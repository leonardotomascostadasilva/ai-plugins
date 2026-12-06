package main

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

func pstackInstallSources(repository string) (map[string]string, error) {
	plugin := filepath.Join(repository, "plugins", "pstack")
	root := filepath.Join(plugin, "skills")
	sources := make(map[string]string)
	sources[".codex/agents/poteto-agent.toml"] = filepath.Join(repository, "adapters", "pstack", "codex", "agents", "poteto-agent.toml")
	sources[".agents/skills/poteto-mode/LICENSE"] = filepath.Join(plugin, "LICENSE")
	sources[".agents/skills/poteto-mode/LICENSE.cursor-team-kit"] = filepath.Join(plugin, "LICENSE.cursor-team-kit")
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("non-regular pstack source: %s", path)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		sources[".agents/skills/"+filepath.ToSlash(rel)] = path
		return nil
	})
	if err != nil {
		return nil, err
	}
	if _, ok := sources[".agents/skills/poteto-mode/SKILL.md"]; !ok {
		return nil, fmt.Errorf("pstack router missing")
	}
	return sources, nil
}

func legacyInstallPath(key string) bool {
	if strings.HasPrefix(key, ".agents/skills/fstack/") || strings.HasPrefix(key, ".agents/skills/pstack/") {
		return true
	}
	switch key {
	case ".agents/skills/engineering-mode/SKILL.md",
		".codex/config.toml",
		".codex/agents/explorer.toml",
		".codex/agents/requirements.toml",
		".codex/agents/planner.toml",
		".codex/agents/implementer.toml",
		".codex/agents/reviewer.toml",
		".codex/agents/verifier.toml":
		return true
	default:
		return false
	}
}
