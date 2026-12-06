package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const compatibilityScanLimit = 10000

type compatibilitySignals struct {
	Go           bool   `json:"go_module_present"`
	Dotnet       bool   `json:"dotnet_project_present"`
	Tests        bool   `json:"test_file_present"`
	Docs         bool   `json:"readme_present"`
	Instructions bool   `json:"agent_instructions_present"`
	CI           bool   `json:"github_workflow_present"`
	Truncated    bool   `json:"scan_truncated"`
	Behavior     string `json:"behavior"`
}

func scanCompatibility(project string) (compatibilitySignals, error) {
	result := compatibilitySignals{Behavior: "UNVERIFIED"}
	root, err := filepath.Abs(project)
	if err != nil {
		return result, err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return result, err
	}
	info, err := os.Stat(root)
	if err != nil {
		return result, err
	}
	if !info.IsDir() {
		return result, errors.New("project must be a directory")
	}
	count := 0
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		count++
		if count > compatibilityScanLimit {
			result.Truncated = true
			return fs.SkipAll
		}
		name := strings.ToLower(entry.Name())
		if entry.IsDir() {
			if path != root {
				switch name {
				case ".git", ".engineering", ".pstack", ".agents", ".claude", "node_modules", "vendor", "bin", "obj", ".venv":
					return fs.SkipDir
				}
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		result.Go = result.Go || name == "go.mod"
		result.Dotnet = result.Dotnet || strings.HasSuffix(name, ".csproj") || strings.HasSuffix(name, ".fsproj")
		result.Tests = result.Tests || strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "tests.cs") || strings.HasSuffix(name, "test.cs") || strings.HasSuffix(name, ".tests.csproj")
		result.Docs = result.Docs || (filepath.Dir(rel) == "." && (name == "readme.md" || name == "readme"))
		result.Instructions = result.Instructions || (filepath.Dir(rel) == "." && (name == "agents.md" || name == "claude.md"))
		result.CI = result.CI || (strings.HasPrefix(rel, ".github/workflows/") && (strings.HasSuffix(name, ".yml") || strings.HasSuffix(name, ".yaml")))
		return nil
	})
	return result, err
}

func compatibilityCommand(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: engineering compatibility PROJECT")
	}
	result, err := scanCompatibility(args[0])
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}
