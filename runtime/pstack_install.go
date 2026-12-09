package main

import (
	"fmt"
	"io/fs"
	"path/filepath"
)

func pstackInstallSources(repository string) (map[string]string, error) {
	plugin := filepath.Join(repository, "plugins", "maestro")
	root := filepath.Join(plugin, "skills")
	sources := make(map[string]string)
	sources[".codex/agents/maestro-agent.toml"] = filepath.Join(repository, "adapters", "maestro", "codex", "agents", "maestro-agent.toml")
	sources[".agents/skills/maestro-mode/LICENSE"] = filepath.Join(plugin, "LICENSE")
	sources[".agents/skills/maestro-mode/LICENSE.cursor-team-kit"] = filepath.Join(plugin, "LICENSE.cursor-team-kit")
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
	if _, ok := sources[".agents/skills/maestro-mode/SKILL.md"]; !ok {
		return nil, fmt.Errorf("pstack router missing")
	}
	return sources, nil
}
