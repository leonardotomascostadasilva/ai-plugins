package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

type component struct {
	header string
	body   string
	text   string
}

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
	if len(marketplace.Plugins) != 1 || marketplace.Plugins[0].Name != "maestro" {
		return errors.New("marketplace must list only maestro")
	}
	entry := marketplace.Plugins[0]
	if !strings.HasPrefix(entry.Source, "./") {
		return errors.New("invalid maestro plugin source")
	}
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
		return errors.New("maestro plugin name mismatch")
	}
	if err := validatePstack(root, plugin); err != nil {
		return err
	}
	fmt.Println("Marketplace and provider component checks passed")
	return nil
}
