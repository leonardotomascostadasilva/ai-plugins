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
	"regexp"
	"strings"
	"time"
)

var deliveryRepoPattern = regexp.MustCompile(`^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#([1-9][0-9]*)$`)
var deliverySlugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
var deliverySHAPattern = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

type deliveryPolicy struct {
	Repo   string
	Card   string
	Branch string
	Checks []string
}

func parseDeliveryPolicy(spec string) (deliveryPolicy, error) {
	var policy deliveryPolicy
	var target, branch string
	seenChecks := make(map[string]bool)
	for _, line := range strings.Split(spec, "\n") {
		line = strings.TrimSpace(line)
		if value, ok := strings.CutPrefix(line, "Delivery:"); ok {
			if target != "" || !nonempty(value) {
				return policy, errors.New("invalid duplicate or empty Delivery")
			}
			target = strings.TrimSpace(value)
		}
		if value, ok := strings.CutPrefix(line, "Delivery-Check:"); ok {
			name := strings.TrimSpace(value)
			if name == "" || seenChecks[name] {
				return policy, errors.New("invalid duplicate or empty Delivery-Check")
			}
			seenChecks[name] = true
			policy.Checks = append(policy.Checks, name)
		}
		if value, ok := strings.CutPrefix(line, "Delivery-Branch:"); ok {
			if branch != "" || !nonempty(value) {
				return policy, errors.New("invalid duplicate or empty Delivery-Branch")
			}
			branch = strings.TrimSpace(value)
		}
	}
	match := deliveryRepoPattern.FindStringSubmatch(target)
	if match == nil || strings.HasPrefix(match[1], "-") {
		return policy, errors.New("approved Delivery repository/card required")
	}
	for _, part := range strings.Split(match[1], "/") {
		if part == "." || part == ".." || strings.HasPrefix(part, "-") {
			return policy, errors.New("invalid delivery repository")
		}
	}
	slug, ok := strings.CutPrefix(branch, "card-"+match[2]+"-")
	if !ok || !deliverySlugPattern.MatchString(slug) || len(branch) > 100 {
		return policy, errors.New("approved card branch required")
	}
	if len(policy.Checks) == 0 {
		return policy, errors.New("approved Delivery-Check names required")
	}
	policy.Repo, policy.Card, policy.Branch = match[1], match[2], branch
	return policy, nil
}

func matchingOrigin(remote, repo string) bool {
	remote = strings.TrimSuffix(strings.TrimSpace(remote), ".git")
	return strings.EqualFold(remote, "https://github.com/"+repo) ||
		strings.EqualFold(remote, "git@github.com:"+repo) ||
		strings.EqualFold(remote, "ssh://git@github.com/"+repo)
}

func deliveryExec(root, tool string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Dir = root
	cmd.WaitDelay = 2 * time.Second
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1", "GIT_TERMINAL_PROMPT=0")
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s %s failed: %w", tool, args[0], err)
	}
	return data, nil
}

type deliveryPR struct {
	Number      int    `json:"number"`
	URL         string `json:"url"`
	HeadRefName string `json:"headRefName"`
	HeadRefOID  string `json:"headRefOid"`
	BaseRefName string `json:"baseRefName"`
	Body        string `json:"body"`
	HeadOwner   struct {
		Login string `json:"login"`
	} `json:"headRepositoryOwner"`
}

func findDeliveryPR(root string, policy deliveryPolicy) (*deliveryPR, error) {
	data, err := deliveryExec(root, "gh", "pr", "list", "--repo", "github.com/"+policy.Repo, "--head", policy.Branch, "--state", "open", "--limit", "2", "--json", "number,url,headRefName,headRefOid,baseRefName,body,headRepositoryOwner")
	if err != nil {
		return nil, err
	}
	var prs []deliveryPR
	if err := json.Unmarshal(data, &prs); err != nil {
		return nil, err
	}
	if len(prs) == 0 {
		return nil, nil
	}
	if len(prs) != 1 {
		return nil, errors.New("ambiguous open PR")
	}
	pr := prs[0]
	owner := strings.SplitN(policy.Repo, "/", 2)[0]
	cardLines := 0
	for _, line := range strings.Split(pr.Body, "\n") {
		if strings.TrimSpace(line) == "Card: #"+policy.Card {
			cardLines++
		}
	}
	if pr.HeadRefName != policy.Branch || pr.BaseRefName != "main" || !strings.EqualFold(pr.HeadOwner.Login, owner) || cardLines != 1 || pr.Number <= 0 {
		return nil, errors.New("existing PR does not match approved delivery")
	}
	return &pr, nil
}

func deliveryCommand(args []string) error {
	if len(args) < 3 {
		return errors.New("usage: engineering delivery PROJECT RUN prepare|publish|status [--confirm]")
	}
	action := args[2]
	if action != "prepare" && action != "publish" && action != "status" {
		return errors.New("unknown delivery action")
	}
	flags := flag.NewFlagSet("delivery", flag.ContinueOnError)
	confirm := flags.Bool("confirm", false, "explicit authorization for this action")
	if err := flags.Parse(args[3:]); err != nil {
		return err
	}
	if flags.NArg() != 0 || (action != "status" && !*confirm) {
		return errors.New("explicit action confirmation required")
	}
	root, err := discoveryRoot(args[0])
	if err != nil {
		return err
	}
	run, err := location(root, args[1])
	if err != nil {
		return err
	}
	release, err := acquireLock(run)
	if err != nil {
		return err
	}
	defer release()
	status, err := execute(root, args[1], "status", Options{})
	if err != nil {
		return err
	}
	if !status.ApprovalCurrent || status.Blocked {
		return errors.New("current approved unblocked run required")
	}
	spec, err := os.ReadFile(filepath.Join(run, "spec.md"))
	if err != nil {
		return err
	}
	if !equals(status.Approval, hash(spec)) {
		return errors.New("approved specification changed")
	}
	policy, err := parseDeliveryPolicy(string(spec))
	if err != nil {
		return err
	}
	origin, err := deliveryExec(root, "git", "remote", "get-url", "--push", "--all", "origin")
	if err != nil || !matchingOrigin(string(origin), policy.Repo) {
		return errors.New("origin must match approved GitHub repository")
	}
	if action == "status" {
		return reportDelivery(root, policy)
	}
	changes, err := deliveryExec(root, "git", "status", "--porcelain", "--untracked-files=all")
	if err != nil || len(changes) != 0 {
		return errors.New("clean working tree required; commit reviewed changes explicitly")
	}
	currentBranch, err := deliveryExec(root, "git", "branch", "--show-current")
	if err != nil {
		return err
	}
	branch := strings.TrimSpace(string(currentBranch))
	if action == "prepare" {
		if branch != policy.Branch {
			if branch != "main" {
				return errors.New("prepare requires main or approved branch")
			}
			if _, err := deliveryExec(root, "git", "switch", "-c", policy.Branch); err != nil {
				return err
			}
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]string{"branch": policy.Branch})
	}
	if branch != policy.Branch {
		return errors.New("publish requires approved branch")
	}
	if err := requireGarden(run, spec, status); err != nil {
		return err
	}
	if _, err := verifiedGateResults(filepath.Join(run, "state.json.gate.json"), spec, status); err != nil {
		return err
	}
	head, err := deliveryExec(root, "git", "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	sha := strings.TrimSpace(string(head))
	if !deliverySHAPattern.MatchString(sha) {
		return errors.New("invalid HEAD")
	}
	issueData, err := deliveryExec(root, "gh", "issue", "view", policy.Card, "--repo", "github.com/"+policy.Repo, "--json", "state,title")
	if err != nil {
		return err
	}
	var issue struct {
		State string `json:"state"`
		Title string `json:"title"`
	}
	if err := json.Unmarshal(issueData, &issue); err != nil || issue.State != "OPEN" || !nonempty(issue.Title) {
		return errors.New("approved card must be an open issue")
	}
	pr, err := findDeliveryPR(root, policy)
	if err != nil {
		return err
	}
	current, err := candidateCurrent(root, status.State)
	if err != nil || !current {
		return errors.New("candidate changed before publication")
	}
	if _, err := deliveryExec(root, "git", "push", "--no-follow-tags", "origin", sha+":refs/heads/"+policy.Branch); err != nil {
		return err
	}
	if pr == nil {
		body := "Card: #" + policy.Card + "\nAcceptance: Approved spec and local candidate reviewed.\nTests: " + *status.Verification + "; remote CI pending.\nReview: Local review recorded.\nRisks: Remote CI and human merge approval remain required.\n\nCloses #" + policy.Card
		if _, err := deliveryExec(root, "gh", "pr", "create", "--repo", "github.com/"+policy.Repo, "--base", "main", "--head", policy.Branch, "--title", "Card #"+policy.Card+": "+boundedText(issue.Title, 180), "--body", body); err != nil {
			return err
		}
	}
	pr, err = findDeliveryPR(root, policy)
	if err != nil || pr == nil || pr.HeadRefOID != sha {
		return errors.New("remote PR head not confirmed; inspect existing PR before retrying")
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"pr": pr.Number, "url": pr.URL, "head": sha})
}

func reportDelivery(root string, policy deliveryPolicy) error {
	head, err := deliveryExec(root, "git", "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	expected := strings.TrimSpace(string(head))
	pr, err := findDeliveryPR(root, policy)
	if err != nil {
		return err
	}
	if pr == nil {
		return errors.New("no matching open PR")
	}
	if !deliverySHAPattern.MatchString(expected) || pr.HeadRefOID != expected {
		return errors.New("PR head does not match local commit")
	}
	// gh pr checks may return 1 for failing checks or 8 for pending checks.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "gh", "pr", "checks", fmt.Sprint(pr.Number), "--repo", "github.com/"+policy.Repo, "--json", "name,bucket,state")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1")
	cmd.WaitDelay = 2 * time.Second
	data, runErr := cmd.Output()
	if runErr != nil {
		var exit *exec.ExitError
		if !errors.As(runErr, &exit) || (exit.ExitCode() != 1 && exit.ExitCode() != 8) {
			return runErr
		}
	}
	var checks []deliveryCheck
	if err := json.Unmarshal(data, &checks); err != nil {
		return err
	}
	current, err := findDeliveryPR(root, policy)
	if err != nil || current == nil || current.Number != pr.Number || current.HeadRefOID != expected {
		return errors.New("PR changed while reading checks")
	}
	checkErr := validateDeliveryChecks(policy.Checks, checks)
	passed := checkErr == nil && runErr == nil
	if err := json.NewEncoder(os.Stdout).Encode(map[string]any{"pr": pr.Number, "url": pr.URL, "head": pr.HeadRefOID, "checks": checks, "required_checks": policy.Checks, "all_pass": passed}); err != nil {
		return err
	}
	if checkErr != nil {
		return checkErr
	}
	if runErr != nil {
		return errors.New("remote checks not all passing")
	}
	return nil
}
