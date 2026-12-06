package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

type component struct {
	header string
	body   string
	text   string
}

var (
	componentRef = regexp.MustCompile(`\bengineering:([a-z][a-z0-9-]*)`)
	fileRef      = regexp.MustCompile(`\]\((references/[^)]+)\)`)
)

func readComponent(path string) (component, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return component{}, err
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	parts := strings.SplitN(text, "---", 3)
	if len(parts) != 3 || strings.TrimSpace(parts[0]) != "" {
		return component{}, fmt.Errorf("missing frontmatter: %s", path)
	}
	return component{header: parts[1], body: strings.TrimSpace(parts[2]), text: text}, nil
}

func field(header, key string) string {
	for _, line := range strings.Split(header, "\n") {
		if value, ok := strings.CutPrefix(line, key+":"); ok {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func checkBudget(text string, words, chars int) error {
	if len(strings.Fields(text)) > words || utf8.RuneCountInString(text) > chars {
		return fmt.Errorf("component budget exceeded (%d words, %d characters)", words, chars)
	}
	return nil
}

func collect(pattern string, key func(string) string) (map[string]string, error) {
	paths, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}
	result := make(map[string]string)
	for _, path := range paths {
		result[key(path)] = path
	}
	return result, nil
}

func stem(path string) string {
	return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
}

func validateRepository(root string) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}

	var marketplace struct {
		Plugins []struct {
			Name   string `json:"name"`
			Source string `json:"source"`
		} `json:"plugins"`
	}
	if err := readJSON(filepath.Join(root, ".claude-plugin", "marketplace.json"), &marketplace); err != nil {
		return err
	}
	if len(marketplace.Plugins) == 0 {
		return errors.New("marketplace has no plugins")
	}

	seen := make(map[string]bool)
	for _, entry := range marketplace.Plugins {
		if entry.Name == "" || seen[entry.Name] || !strings.HasPrefix(entry.Source, "./") {
			return fmt.Errorf("invalid or duplicate plugin: %s", entry.Name)
		}
		seen[entry.Name] = true
		plugin, err := confined(root, strings.TrimPrefix(entry.Source, "./"))
		if err != nil {
			return err
		}
		var manifest struct {
			Name string `json:"name"`
		}
		if err := readJSON(filepath.Join(plugin, ".claude-plugin", "plugin.json"), &manifest); err != nil {
			return err
		}
		if manifest.Name != entry.Name {
			return fmt.Errorf("plugin name mismatch: %s", entry.Name)
		}
		if entry.Name == "pstack" {
			if err := validatePstack(root, plugin); err != nil {
				return err
			}
		} else if err := validatePlugin(plugin); err != nil {
			return err
		}
	}

	if err := validateCodex(root); err != nil {
		return err
	}
	fmt.Println("Marketplace and provider component checks passed")
	return nil
}

func validatePlugin(root string) error {
	skills, err := collect(filepath.Join(root, "skills", "*", "SKILL.md"), func(path string) string {
		return filepath.Base(filepath.Dir(path))
	})
	if err != nil {
		return err
	}
	agents, err := collect(filepath.Join(root, "agents", "*.md"), stem)
	if err != nil {
		return err
	}
	if len(skills) == 0 {
		return errors.New("plugin has no skills")
	}

	for _, group := range []struct {
		files  map[string]string
		agents bool
	}{{skills, false}, {agents, true}} {
		for name, path := range group.files {
			item, err := readComponent(path)
			if err != nil {
				return err
			}
			if field(item.header, "name") != name || field(item.header, "description") == "" || item.body == "" {
				return fmt.Errorf("invalid component metadata: %s", path)
			}
			words, chars := 130, 1100
			if group.agents {
				words, chars = 90, 800
			} else if name == "engineering-mode" {
				words, chars = 230, 1900
			}
			if err := checkBudget(item.text, words, chars); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			for _, match := range componentRef.FindAllStringSubmatch(item.body, -1) {
				if skills[match[1]] == "" && agents[match[1]] == "" {
					return fmt.Errorf("%s: unknown component %s", path, match[1])
				}
			}
			for _, match := range fileRef.FindAllStringSubmatch(item.body, -1) {
				info, err := os.Stat(filepath.Join(filepath.Dir(path), match[1]))
				if err != nil || !info.Mode().IsRegular() {
					return fmt.Errorf("%s: missing reference %s", path, match[1])
				}
			}
			if group.agents {
				if err := validateAgent(name, item); err != nil {
					return err
				}
			}
		}
	}

	return filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == "results" {
			return filepath.SkipDir
		}
		if entry.Name() == "prompt.md" && strings.Contains(filepath.ToSlash(path), "/evals/") {
			graders, err := filepath.Glob(filepath.Join(filepath.Dir(path), "graders", "*.md"))
			if err != nil || len(graders) == 0 {
				return fmt.Errorf("missing graders: %s", path)
			}
		}
		return nil
	})
}

func validateAgent(name string, item component) error {
	models := map[string]string{
		"explorer": "haiku", "requirements": "opus", "planner": "sonnet",
		"implementer": "sonnet", "reviewer": "sonnet", "verifier": "haiku",
	}
	if expected := models[name]; expected != "" && field(item.header, "model") != expected {
		return fmt.Errorf("unexpected model: %s", name)
	}
	allowed := map[string]bool{"Read": true, "Grep": true, "Glob": true}
	if name == "implementer" || name == "reviewer" || name == "verifier" {
		allowed["Bash"] = true
	}
	if name == "implementer" {
		allowed["Edit"] = true
		allowed["Write"] = true
	}
	for _, tool := range strings.Split(field(item.header, "tools"), ",") {
		if !allowed[strings.TrimSpace(tool)] {
			return fmt.Errorf("unexpected or missing tool: %s: %s", name, tool)
		}
	}
	return nil
}

func validateCodex(root string) error {
	adapter := filepath.Join(root, "adapters", "codex")
	claude, err := collect(filepath.Join(root, "plugins", "engineering", "agents", "*.md"), stem)
	if err != nil {
		return err
	}
	codex, err := collect(filepath.Join(adapter, "agents", "*.toml"), stem)
	if err != nil {
		return err
	}
	efforts := map[string]string{
		"explorer": "low", "requirements": "high", "planner": "medium",
		"implementer": "medium", "reviewer": "medium", "verifier": "low",
	}
	if len(claude) != len(codex) || len(codex) != len(efforts) {
		return errors.New("provider role mismatch")
	}
	config, err := os.ReadFile(filepath.Join(adapter, "config.toml"))
	if err != nil {
		return err
	}
	for name, effort := range efforts {
		if claude[name] == "" || codex[name] == "" {
			return fmt.Errorf("missing provider role: %s", name)
		}
		item, err := readComponent(claude[name])
		if err != nil {
			return err
		}
		data, err := os.ReadFile(codex[name])
		if err != nil {
			return err
		}
		if err := checkBudget(string(data), 90, 800); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		// Validate the deliberately restricted canonical role format:
		// one double-quoted string per field, without arbitrary TOML syntax.
		fields := make(map[string]string)
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			key, value, ok := strings.Cut(line, "=")
			key = strings.TrimSpace(key)
			value = strings.TrimSpace(value)
			decoded, err := strconv.Unquote(value)
			if !ok || err != nil || !strings.HasPrefix(value, "\"") {
				return fmt.Errorf("invalid canonical role field: %s", name)
			}
			if _, exists := fields[key]; exists {
				return fmt.Errorf("duplicate role field: %s", key)
			}
			fields[key] = decoded
		}
		sandbox := "read-only"
		if name == "implementer" || name == "verifier" {
			sandbox = "workspace-write"
		}
		if len(fields) != 3 || fields["model_reasoning_effort"] != effort || fields["sandbox_mode"] != sandbox || fields["developer_instructions"] != item.body {
			return fmt.Errorf("role configuration or instruction drift: %s", name)
		}
		section := regexp.MustCompile("(?m)^\\[agents\\." + name + "\\]\\s*$")
		loc := section.FindStringIndex(string(config))
		if loc == nil {
			return fmt.Errorf("unregistered role: %s", name)
		}
		remainder := strings.TrimSpace(string(config)[loc[1]:])
		if next := strings.Index(remainder, "\n["); next >= 0 {
			remainder = remainder[:next]
		}
		expected := regexp.MustCompile("(?m)^config_file[ \\t]*=[ \\t]*\"agents/" + name + "\\.toml\"[ \\t]*\\r?$")
		if !expected.MatchString(remainder) {
			return fmt.Errorf("invalid role config path: %s", name)
		}
	}
	skill, err := readComponent(filepath.Join(adapter, "engineering-mode", "SKILL.md"))
	if err != nil {
		return err
	}
	return checkBudget(skill.text, 230, 1900)
}
