package main

import (
	"encoding/json"
	"io"
	"regexp"
	"strings"
)

// runner matches the build and test commands that wrap sends through
// maestro run. It names the tool, so a permission rule such as
// Bash(maestro run -- go test *) stays as narrow as Bash(go test *).
var runner = regexp.MustCompile(`^(go (test|build|vet)|pytest|python3? -m pytest|npm (test|t|run (test|build))|yarn (test|build)|pnpm (test|build)|npx (jest|vitest|tsc)|jest|vitest|tsc|dotnet (test|build)|cargo (test|build|check|clippy)|mvn|\./mvnw|gradle|\./gradlew|make|ctest|rspec|bundle exec rspec|mix test|phpunit|vendor/bin/phpunit)( |$)`)

// live matches flags that keep a run interactive or streaming, whose output
// must stay on screen rather than wait in a log.
var live = regexp.MustCompile(`(^| )(--watch|--watchAll|--pdb|--interactive)( |=|$)`)

// wrap reads a Claude Code PreToolUse payload and, for a single build or test
// command, writes an updatedInput that runs it through maestro run, so only
// the digest enters the context. Anything else, including pipes, redirects,
// command lists, background runs and watch or debugger runs, produces no
// output and runs unchanged.
func wrap(in io.Reader, out io.Writer) error {
	var payload struct {
		Tool  string         `json:"tool_name"`
		Input map[string]any `json:"tool_input"`
	}
	if err := json.NewDecoder(in).Decode(&payload); err != nil {
		return err
	}
	if payload.Tool != "Bash" || payload.Input == nil {
		return nil
	}
	if background, _ := payload.Input["run_in_background"].(bool); background {
		return nil
	}
	command, _ := payload.Input["command"].(string)
	command = strings.TrimSpace(command)
	if strings.ContainsAny(command, "|&;<>`\n") || !runner.MatchString(command) || live.MatchString(command) {
		return nil
	}
	input := make(map[string]any, len(payload.Input))
	for key, value := range payload.Input {
		input[key] = value
	}
	input["command"] = "maestro run -- " + command
	return json.NewEncoder(out).Encode(map[string]any{
		"hookSpecificOutput": map[string]any{
			"hookEventName": "PreToolUse",
			"updatedInput":  input,
		},
	})
}
