package main

import (
	"crypto/sha1"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var gitBlobPattern = regexp.MustCompile(`^[a-f0-9]{40}$`)

// Git blob IDs establish upstream file identity, not a security signature.
func gitBlobID(data []byte) string {
	h := sha1.New()
	fmt.Fprintf(h, "blob %d\x00", len(data))
	h.Write(data)
	return fmt.Sprintf("%x", h.Sum(nil))
}

func upstreamActivePath(path string) string {
	relative := strings.TrimPrefix(path, "pstack/")
	return strings.NewReplacer(
		"skills/poteto-mode/", "skills/maestro-mode/",
		"skills/setup-pstack/", "skills/setup-maestro/",
		"agents/poteto-agent.md", "agents/maestro-agent.md",
	).Replace(relative)
}

func validatePstack(root, plugin string) error {
	if filepath.Clean(plugin) != filepath.Join(root, "plugins", "maestro") {
		return fmt.Errorf("unexpected pstack plugin root")
	}
	data, err := os.ReadFile(filepath.Join(root, "docs", "pstack-upstream-inventory.tsv"))
	if err != nil {
		return err
	}
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(data), "\r\n", "\n")), "\n")
	if len(lines) != 86 || lines[0] != "path\tupstream_git_blob\tport_status\tactive_git_blob" {
		return fmt.Errorf("pstack inventory must contain all 85 upstream entries")
	}
	seen := make(map[string]bool)
	originalSkills, principles, playbooks := 0, 0, 0
	for _, line := range lines[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 4 || !strings.HasPrefix(fields[0], "pstack/") || seen[fields[0]] || !gitBlobPattern.MatchString(fields[1]) || !gitBlobPattern.MatchString(fields[3]) {
			return fmt.Errorf("invalid pstack inventory entry: %s", line)
		}
		seen[fields[0]] = true
		switch fields[2] {
		case "exact":
			if fields[1] != fields[3] {
				return fmt.Errorf("upstream identity changed: %s", fields[0])
			}
		case "bridge-overlay":
			if fields[1] == fields[3] {
				return fmt.Errorf("overlay identity unchanged: %s", fields[0])
			}
		default:
			return fmt.Errorf("unknown pstack inventory status: %s", fields[2])
		}
		path, err := confined(plugin, upstreamActivePath(fields[0]))
		if err != nil {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if gitBlobID(content) != fields[3] && gitBlobID([]byte(strings.ReplaceAll(string(content), "\r\n", "\n"))) != fields[3] {
			return fmt.Errorf("pstack inventory drift: %s; review upstream mapping before updating", fields[0])
		}
		if strings.HasSuffix(fields[0], "/SKILL.md") {
			originalSkills++
			if strings.HasPrefix(fields[0], "pstack/skills/principle-") {
				principles++
			}
		}
		if strings.HasPrefix(fields[0], "pstack/skills/poteto-mode/playbooks/") {
			playbooks++
		}
	}
	if originalSkills != 34 || principles != 20 || playbooks != 16 {
		return fmt.Errorf("pstack upstream structure is incomplete")
	}
	skills, err := collect(filepath.Join(plugin, "skills", "*", "SKILL.md"), func(path string) string {
		return filepath.Base(filepath.Dir(path))
	})
	if err != nil {
		return err
	}
	for name, path := range skills {
		item, err := readComponent(path)
		if err != nil {
			return err
		}
		if field(item.header, "name") != name || field(item.header, "description") == "" || item.body == "" {
			return fmt.Errorf("invalid pstack skill metadata: %s", name)
		}
	}
	for _, name := range []string{"maestro-mode", "deslop", "control-cli", "control-ui", "no-prose", "refinar-card", "implementar-card", "security-audit"} {
		if skills[name] == "" {
			return fmt.Errorf("missing pstack skill: %s", name)
		}
	}
	for _, rel := range []string{"LICENSE.cursor-team-kit", "skills/maestro-mode/references/provider-bridge.md", "skills/refinar-card/references/card.md", "skills/implementar-card/references/fluxo.md"} {
		path, err := confined(plugin, rel)
		if err != nil {
			return err
		}
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("missing pstack port resource: %s", rel)
		}
	}
	agent, err := readComponent(filepath.Join(plugin, "agents", "maestro-agent.md"))
	if err != nil {
		return err
	}
	if field(agent.header, "name") != "maestro-agent" || agent.body == "" {
		return fmt.Errorf("invalid pstack wrapper agent")
	}
	adapter, err := os.ReadFile(filepath.Join(root, "adapters", "maestro", "codex", "agents", "maestro-agent.toml"))
	if err != nil {
		return err
	}
	fields := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(string(adapter)), "\n") {
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		decoded, decodeErr := strconv.Unquote(strings.TrimSpace(value))
		if !ok || decodeErr != nil || fields[key] != "" {
			return fmt.Errorf("invalid native pstack agent field: %s", key)
		}
		fields[key] = decoded
	}
	if len(fields) != 3 || fields["name"] != "maestro-agent" || fields["description"] == "" || fields["developer_instructions"] != agent.body {
		return fmt.Errorf("native pstack wrapper instruction drift")
	}
	return nil
}
