package main

import (
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func formatCheck(project, language, relative string) (Check, error) {
	if !filepath.IsLocal(relative) {
		return Check{}, errors.New("format target must be a relative project path")
	}
	root, err := filepath.Abs(project)
	if err != nil {
		return Check{}, err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return Check{}, err
	}
	path := filepath.Join(root, relative)
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != path {
		return Check{}, errors.New("format target must not traverse symlinks")
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return Check{}, errors.New("format target must be a regular file")
	}
	relative, err = filepath.Rel(root, path)
	if err != nil || !filepath.IsLocal(relative) {
		return Check{}, errors.New("format target escapes project")
	}
	if relative == ".engineering" || strings.HasPrefix(filepath.ToSlash(relative), ".engineering/") || strings.HasPrefix(filepath.ToSlash(relative), ".git/") {
		return Check{}, errors.New("format target is runtime metadata")
	}
	switch language {
	case "go":
		if filepath.Ext(path) != ".go" {
			return Check{}, errors.New("expected a Go source file")
		}
		return Check{Name: "format-go", Argv: []string{"gofmt", "-w", path}}, nil
	case "csharp":
		switch filepath.Ext(path) {
		case ".sln", ".slnx", ".csproj":
			return Check{Name: "format-csharp-whitespace", Argv: []string{"dotnet", "format", "whitespace", path, "--no-restore"}}, nil
		}
		return Check{}, errors.New("expected a C# project or solution")
	default:
		return Check{}, errors.New("language must be go or csharp")
	}
}

func fixCommand(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: engineering fix PROJECT RUN --language go|csharp --file PATH --confirm")
	}
	flags := flag.NewFlagSet("fix", flag.ContinueOnError)
	language := flags.String("language", "", "formatter language")
	file := flags.String("file", "", "reviewed relative target")
	confirm := flags.Bool("confirm", false, "authorize formatting edits in approved scope")
	if err := flags.Parse(args[2:]); err != nil {
		return err
	}
	if !*confirm || flags.NArg() != 0 {
		return errors.New("explicit formatting authorization required")
	}
	run, err := location(args[0], args[1])
	if err != nil {
		return err
	}
	release, err := acquireLock(run)
	if err != nil {
		return err
	}
	defer release()
	var state State
	if err := readJSON(filepath.Join(run, "state.json"), &state); err != nil {
		return err
	}
	if err := validateState(state); err != nil {
		return err
	}
	digest, err := specHash(run)
	if err != nil || !equals(state.Approval, digest) || state.Blocked || state.Candidate != nil {
		return errors.New("current approved implementation run required")
	}
	running := false
	for _, task := range state.Tasks {
		running = running || task.Status == TaskRunning
	}
	if !running {
		return errors.New("active task required")
	}
	check, err := formatCheck(args[0], *language, *file)
	if err != nil {
		return err
	}
	result := runCheck(check, args[0], 120*time.Second)
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		return err
	}
	if result.Status != "PASS" {
		return errors.New("formatting did not pass")
	}
	return nil
}
