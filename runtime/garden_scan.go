package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type gardenPR struct {
	Number     int    `json:"number"`
	HeadRefOID string `json:"headRefOid"`
	BaseRefOID string `json:"baseRefOid"`
}

type gardenScanState struct {
	Reviewed map[int]string `json:"reviewed"`
}

func gardenPRIdentity(pr gardenPR) string {
	return pr.BaseRefOID + ":" + pr.HeadRefOID
}

func pendingGardenPRs(prs []gardenPR, state gardenScanState) ([]gardenPR, error) {
	if len(prs) > 100 {
		return nil, errors.New("PR discovery limit exceeded")
	}
	out := []gardenPR{}
	seen := make(map[int]bool)
	for _, pr := range prs {
		if pr.Number <= 0 || seen[pr.Number] || !deliverySHAPattern.MatchString(pr.HeadRefOID) || !deliverySHAPattern.MatchString(pr.BaseRefOID) {
			return nil, errors.New("invalid PR identity")
		}
		seen[pr.Number] = true
		if state.Reviewed[pr.Number] != gardenPRIdentity(pr) {
			out = append(out, pr)
		}
	}
	return out, nil
}

func gardenListPRs(ctx context.Context, root, repo string) ([]gardenPR, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "gh", "pr", "list", "--repo", "github.com/"+repo, "--state", "open", "--limit", "101", "--json", "number,headRefOid,baseRefOid")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1")
	cmd.WaitDelay = 2 * time.Second
	var buffer discoveryBuffer
	cmd.Stdout = &buffer
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	if buffer.truncated {
		return nil, errors.New("PR listing truncated")
	}
	var prs []gardenPR
	if err := json.Unmarshal(buffer.data, &prs); err != nil || prs == nil {
		return nil, errors.New("invalid PR listing")
	}
	return prs, nil
}

// Only report PR identities. Never checkout or execute untrusted PR code.
func gardenDiscover(ctx context.Context, root, repo string, state gardenScanState) ([]gardenPR, error) {
	prs, err := gardenListPRs(ctx, root, repo)
	if err != nil {
		return nil, err
	}
	return pendingGardenPRs(prs, state)
}

func gardenScanCommand(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: engineering garden-scan PROJECT OWNER/REPO [--execute --ack NUMBER:BASE:HEAD]")
	}
	root, err := discoveryRoot(args[0])
	if err != nil {
		return err
	}
	repo := args[1]
	if !deliveryRepoPattern.MatchString(repo+"#1") || strings.HasPrefix(repo, "-") {
		return errors.New("invalid repository")
	}
	for _, part := range strings.Split(repo, "/") {
		if part == "." || part == ".." || strings.HasPrefix(part, "-") {
			return errors.New("invalid repository")
		}
	}
	flags := flag.NewFlagSet("garden-scan", flag.ContinueOnError)
	confirmed := flags.Bool("execute", false, "authorize read-only GitHub discovery")
	ack := flags.String("ack", "", "confirm reviewed PR number:base:head")
	if err := flags.Parse(args[2:]); err != nil {
		return err
	}
	if !*confirmed || flags.NArg() != 0 {
		return errors.New("explicit --execute required")
	}
	origin, err := deliveryExec(root, "git", "remote", "get-url", "origin")
	if err != nil || !matchingOrigin(string(origin), repo) {
		return errors.New("origin must match requested repository")
	}
	dir := filepath.Join(root, ".engineering")
	if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("invalid scan state directory")
	}
	unlock, err := acquireNamedLock(dir, ".garden-scan.lock")
	if err != nil {
		return err
	}
	defer unlock()
	path := filepath.Join(dir, "garden-prs.json")
	state := gardenScanState{Reviewed: make(map[int]string)}
	if err := gardenRead(path, &state); err != nil && !os.IsNotExist(err) {
		return err
	}
	if state.Reviewed == nil || len(state.Reviewed) > 4096 {
		return errors.New("invalid or full PR review index")
	}
	prs, err := gardenDiscover(context.Background(), root, repo, state)
	if err != nil {
		return err
	}
	if *ack != "" {
		matched := false
		for _, pr := range prs {
			if fmt.Sprintf("%d:%s", pr.Number, gardenPRIdentity(pr)) == *ack {
				state.Reviewed[pr.Number] = gardenPRIdentity(pr)
				matched = true
				break
			}
		}
		if !matched || len(state.Reviewed) > 4096 {
			return errors.New("acknowledgment does not match a pending current PR or index full")
		}
		if err := save(path, state); err != nil {
			return err
		}
		prs, err = pendingGardenPRs(prs, state)
		if err != nil {
			return err
		}
	}
	return json.NewEncoder(os.Stdout).Encode(prs)
}
