#!/usr/bin/env python3
"""Maestro factory: run approved tickets one at a time, each in a fresh
headless session (claude -p --agent maestro:player), so no ticket inherits
another's context and nobody has to /clear between them.

Needs Python 3.9 or later on macOS or Linux.

Usage: factory.py [--dry-run] [--timeout MIN] [--max-five-hour F] [--week-margin F]
                  [--no-budget] [--no-review] <ticket>... [-- <claude args>]

  <ticket>   a ticket file, a directory of ticket files (taken in name order,
             which tasks numbers in dependency order), or an issue number
             such as 12 or #12. Give them blockers first.
  --dry-run  print the plan and the prompt, run nothing.
  --timeout  minutes one ticket may take (default 60).
  --max-five-hour  do not start a ticket while the subscription's 5-hour
             window is at or above this share (default 0.8).
  --week-margin  do not start a ticket while the 7-day window is used more
             than this share ahead of the week's elapsed time (default 0.1).
  --no-budget  start tickets whatever the windows read.
  --no-review  skip the review of the whole branch after the last ticket.
  -- ...     arguments for claude in place of the default
             --permission-mode acceptEdits.

Tickets are not reviewed one by one: once all are done, one more session reviews
the whole branch, fixes what it can and reruns every ticket's checks.

A ticket counts as done only when its session ends with
"MAESTRO-RESULT: done", it leaves no uncommitted changes, and the factory's
own run of check.py on the ticket's checks block passes. The factory stops at
the first ticket that is not done, because later ones may depend on it. Each
result goes to a ledger in the git directory; rerunning the same command skips
the tickets already done. Exit: 0 all done, 1 a ticket blocked or failed,
2 a usage or setup error, 3 stopped by the budget before a ticket.

Budget: each session reports the subscription's rate-limit windows
(rate_limit_event in stream-json). The factory keeps the latest reading in
the git directory and checks it before every ticket, so a long run pauses
before it eats the 5-hour window or gets ahead of the weekly pace. Tokens per
ticket go to the ledger.
"""

import argparse
import csv
import json
import os
import re
import shutil
import signal
import subprocess
import sys
import time
from datetime import datetime
from pathlib import Path

CHECK_PY = Path(__file__).resolve().parents[2] / "verify" / "scripts" / "check.py"
DEFAULT_CLAUDE_ARGS = ["--permission-mode", "acceptEdits"]
LEDGER_FIELDS = ["ticket", "status", "time", "tokens", "new_tokens", "five_hour", "seven_day", "cost_usd", "session", "log", "reason"]
WEEK = 7 * 24 * 3600

RESULT = re.compile(r"^[\s*`>]*MAESTRO-RESULT:\s*(done|blocked|failed)\b[\s:—-]*(.*?)[\s*`]*$", re.M)
CHECKS_FENCE = re.compile(r"^ {0,3}(`{3,}|~{3,})[ \t]*checks\b", re.M)
ISSUE = re.compile(r"^#?(\d+)$")

PROMPT = """Factory window. Ticket: {ticket}

The ticket is approved and you are authorized to implement it on the current branch ({branch}). Run implement and verify for this ticket only, following your skills; fix what verify finds and commit the fixes. Do not run review: the factory reviews the whole branch once, after the last ticket. Do not open a pull request. Criteria marked (manual) are for a person: list them under Open in the handoff; they do not block.

Write the handoff to .maestro/handoff.md, then end your reply with exactly one last line:
MAESTRO-RESULT: done
or MAESTRO-RESULT: blocked <what the user must decide>
or MAESTRO-RESULT: failed <what went wrong>
"""


REVIEW_PROMPT = """Factory window. Review: branch {branch}.

These approved tickets are implemented on the branch and pass their checks, but none was reviewed:
{tickets}

Invoke the review skill once, on the whole branch since the default branch. Fix each finding that stays within these tickets' approved scope and commit the fixes; then rerun verify on each ticket's checks and run a follow-up review. A finding only the user can decide ends the window as blocked. Do not open a pull request.

Write the handoff to .maestro/handoff.md, with pr under Next when the review passes, then end your reply with exactly one last line:
MAESTRO-RESULT: done
or MAESTRO-RESULT: blocked <what the user must decide>
or MAESTRO-RESULT: failed <what went wrong>
"""


class SetupError(Exception):
    pass


def git(*args, cwd=None):
    proc = subprocess.run(["git", *args], cwd=cwd, capture_output=True, text=True)
    if proc.returncode != 0:
        raise SetupError(proc.stderr.strip() or f"git {' '.join(args)} failed")
    return proc.stdout.strip()


def dirty(root):
    return git("status", "--porcelain", "--untracked-files=no", cwd=root) != ""


def check_repository():
    try:
        root = Path(git("rev-parse", "--show-toplevel"))
    except SetupError:
        raise SetupError("not inside a git repository")
    try:
        branch = git("symbolic-ref", "--quiet", "--short", "HEAD", cwd=root)
    except SetupError:
        raise SetupError("HEAD is detached; switch to a work branch first")
    try:
        default = git("symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD", cwd=root)
        default = default.removeprefix("origin/")
    except SetupError:
        default = ""
    if branch in {default, "main", "master"}:
        raise SetupError(f"on the default branch ({branch}); switch to a work branch first")
    if dirty(root):
        raise SetupError("tracked changes are not committed; commit or stash them first")
    state = Path(git("rev-parse", "--path-format=absolute", "--git-path", "maestro-factory", cwd=root))
    return root, branch, state


def expand(tickets, root):
    queue = []
    for ticket in tickets:
        path = root / ticket if not Path(ticket).is_absolute() else Path(ticket)
        if path.is_dir():
            files = sorted(p for p in path.iterdir() if p.is_file() and p.suffix == ".md")
            if not files:
                raise SetupError(f"no ticket files in {ticket}")
            queue += [str(p.relative_to(root)) if p.is_relative_to(root) else str(p) for p in files]
        elif path.is_file():
            queue.append(str(path.relative_to(root)) if path.is_relative_to(root) else str(path))
        else:
            queue.append(ticket)
    return queue


class Ledger:
    def __init__(self, path):
        self.path = path
        if path.exists():
            with path.open(newline="") as f:
                reader = csv.DictReader(f, delimiter="\t")
                rows = list(reader)
                fields = reader.fieldnames
            if fields != LEDGER_FIELDS:  # an older ledger: rewrite it with today's columns
                with path.open("w", newline="") as f:
                    writer = csv.DictWriter(f, LEDGER_FIELDS, delimiter="\t", lineterminator="\n",
                                            extrasaction="ignore", restval="")
                    writer.writeheader()
                    writer.writerows(rows)

    def done(self):
        if not self.path.exists():
            return set()
        last = {}
        with self.path.open(newline="") as f:
            for row in csv.DictReader(f, delimiter="\t"):
                last[row["ticket"]] = row["status"]
        return {ticket for ticket, status in last.items() if status == "done"}

    def add(self, **row):
        new = not self.path.exists()
        with self.path.open("a", newline="") as f:
            writer = csv.DictWriter(f, LEDGER_FIELDS, delimiter="\t", lineterminator="\n")
            if new:
                writer.writeheader()
            writer.writerow(row)


def run_session(prompt, claude_args, root, log, timeout):
    """Runs one headless session. Returns a dict with status, reason, cost,
    session, tokens and limits (the last rate-limit reading, or None)."""
    # A wakeup leaves the session idle for minutes waiting on work that already ended.
    cmd = ["claude", "-p", prompt, "--agent", "maestro:player", "--output-format", "stream-json",
           "--verbose", "--disallowedTools", "ScheduleWakeup", *claude_args]
    proc = subprocess.Popen(cmd, cwd=root, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                            stderr=subprocess.PIPE, text=True, start_new_session=True)
    try:
        out, err = proc.communicate(timeout=timeout)
        timed_out = False
    except subprocess.TimeoutExpired:
        os.killpg(proc.pid, signal.SIGTERM)
        try:
            out, err = proc.communicate(timeout=10)
        except subprocess.TimeoutExpired:
            os.killpg(proc.pid, signal.SIGKILL)
            out, err = proc.communicate()
        timed_out = True

    result, limits, said = {}, None, []
    for line in out.splitlines():
        try:
            event = json.loads(line)
        except ValueError:
            continue
        if not isinstance(event, dict):
            continue
        if event.get("type") == "rate_limit_event":
            windows = (event.get("rate_limit_info") or {}).get("unifiedWindows") or {}
            if windows:
                limits = {"observed": time.time(), **windows}
        elif event.get("type") == "result":
            result = event
        elif event.get("type") == "assistant" and not event.get("parent_tool_use_id"):
            said += [block.get("text") or "" for block in (event.get("message") or {}).get("content") or []
                     if isinstance(block, dict) and block.get("type") == "text"]
    # modelUsage covers the whole session, subagents included; usage only part of it.
    by_model = list((result.get("modelUsage") or {}).values())
    if by_model:
        new_keys, read_key = ("inputTokens", "cacheCreationInputTokens", "outputTokens"), "cacheReadInputTokens"
    else:
        by_model = [result.get("usage") or {}]
        new_keys, read_key = ("input_tokens", "cache_creation_input_tokens", "output_tokens"), "cache_read_input_tokens"
    # Cache reads are the whole context re-read on every turn: they are most of the total
    # and cost far less, so new_tokens (the rest) is what grows with the work done.
    new_tokens = sum(u.get(k) or 0 for u in by_model for k in new_keys)
    tokens = (new_tokens + sum(u.get(read_key) or 0 for u in by_model)) or None
    text = result.get("result") or ""
    # A session that woke up again for a background task ends on a later reply, so the
    # result line is looked for in everything the player said.
    everything = "\n".join([*said, text])
    log.write_text(text + ("\n--- stderr\n" + err if err else "") + "\n--- stream\n" + out)
    info = {"cost": result.get("total_cost_usd"), "session": result.get("session_id"), "tokens": tokens,
            "new_tokens": new_tokens or None, "limits": limits}

    if timed_out:
        return {**info, "status": "failed", "reason": f"timed out after {timeout}s"}
    if not result:
        return {**info, "status": "failed", "reason": f"no result from the session (claude exit {proc.returncode})"}
    if result.get("is_error"):
        return {**info, "status": "failed", "reason": f"session error: {result.get('subtype', 'unknown')}"}
    matches = RESULT.findall(everything)
    if not matches:
        return {**info, "status": "failed", "reason": f"no MAESTRO-RESULT line (claude exit {proc.returncode})"}
    status, reason = matches[-1]
    return {**info, "status": status, "reason": reason.strip()}


def handoff_path(root):
    """The handoff every window writes: .maestro/handoff.md in the worktree, a folder
    git ignores through its own .gitignore. It lives outside .git because Claude Code
    refuses the Write tool there."""
    folder = Path(root) / ".maestro"
    folder.mkdir(exist_ok=True)
    ignore = folder / ".gitignore"
    if not ignore.exists():
        ignore.write_text("*\n")
    return folder / "handoff.md"


def handoff_mtime(root):
    path = handoff_path(root)
    return path.stat().st_mtime_ns if path.exists() else None


def fill_handoff(root, ticket, status, reason):
    """Writes a short handoff when the session did not write one."""
    text = (f"# Handoff: {ticket}\n\n**Result:** {status}" + (f": {reason}" if reason else "")
            + "\n\nThe session left no handoff; read its log in the factory ledger.\n\n## Next\n\n"
            + ("the next ticket, or pr" if status == "done" else f"unblock {ticket}") + "\n")
    handoff_path(root).write_text(text)


def budget_stop(limits, max_five_hour, week_margin, now=None):
    """Why the budget says not to start another ticket, or None."""
    if not limits:
        return None
    now = now or time.time()
    five = limits.get("five_hour") or {}
    if five.get("resetsAt", 0) > now and (five.get("utilization") or 0) >= max_five_hour:
        reset = datetime.fromtimestamp(five["resetsAt"]).strftime("%H:%M")
        return f"5-hour window at {five['utilization']:.0%} (limit {max_five_hour:.0%}); it resets at {reset}"
    week = limits.get("seven_day") or {}
    if week.get("resetsAt", 0) > now:
        elapsed = min(1.0, max(0.0, 1 - (week["resetsAt"] - now) / WEEK))
        used = week.get("utilization") or 0
        if used > elapsed + week_margin:
            reset = datetime.fromtimestamp(week["resetsAt"]).strftime("%a %H:%M")
            return (f"7-day window at {used:.0%} with {elapsed:.0%} of the week gone "
                    f"(margin {week_margin:.0%}); it resets {reset}")
    return None


def share(window):
    return f"{window['utilization']:.0%}" if window and window.get("utilization") is not None else "?"


def ticket_text(ticket, root, state):
    """The ticket's body, from its file or from GitHub, or None when it cannot be read."""
    path = Path(ticket) if Path(ticket).is_absolute() else root / ticket
    if path.is_file():
        return path
    issue = ISSUE.match(ticket)
    if not issue or not shutil.which("gh"):
        return None
    proc = subprocess.run(["gh", "api", f"repos/{{owner}}/{{repo}}/issues/{issue[1]}", "--jq", ".body"],
                          cwd=root, capture_output=True, text=True)
    if proc.returncode != 0:
        return None
    saved = state / "tickets" / f"{issue[1]}.md"
    saved.parent.mkdir(parents=True, exist_ok=True)
    saved.write_text(proc.stdout)
    return saved


def gate(ticket, root, state, log):
    """Runs check.py on the ticket. Returns (passed, note)."""
    path = ticket_text(ticket, root, state)
    if path is None:
        return True, "checks not run: ticket body not found"
    if not CHECKS_FENCE.search(path.read_text()):
        return True, "no checks block"
    proc = subprocess.run([sys.executable, str(CHECK_PY), str(path)], cwd=root, capture_output=True, text=True)
    with log.open("a") as f:
        f.write("\n--- check.py\n" + proc.stdout + proc.stderr)
    last = (proc.stdout.strip().splitlines() or ["check.py gave no output"])[-1]
    return proc.returncode == 0, last


def count(n):
    return f"{n / 1000:.0f}k" if n >= 1000 else str(n)


def tokens_text(tokens, new_tokens=None):
    if tokens is None:
        return "? tokens"
    return f"{count(tokens)} tokens" + (f" ({count(new_tokens)} new)" if new_tokens else "")


def main(argv):
    claude_args = DEFAULT_CLAUDE_ARGS
    if "--" in argv:
        split = argv.index("--")
        argv, claude_args = argv[:split], argv[split + 1:]
    parser = argparse.ArgumentParser(prog="factory.py", description="Run approved Maestro tickets one at a time.")
    parser.add_argument("tickets", nargs="+", metavar="ticket")
    parser.add_argument("--dry-run", action="store_true")
    parser.add_argument("--timeout", type=float, default=60, metavar="MIN")
    parser.add_argument("--max-five-hour", type=float, default=0.8, metavar="F")
    parser.add_argument("--week-margin", type=float, default=0.1, metavar="F")
    parser.add_argument("--no-budget", action="store_true")
    parser.add_argument("--no-review", action="store_true")
    args = parser.parse_args(argv)

    try:
        root, branch, state = check_repository()
        queue = expand(args.tickets, root)
    except SetupError as e:
        print(f"factory: {e}", file=sys.stderr)
        return 2
    ledger = Ledger(state / "ledger.tsv")
    done = ledger.done()

    if args.dry_run:
        for ticket in queue:
            print(f"skip   {ticket} (done in the ledger)" if ticket in done else f"run    {ticket}")
        if not args.no_review:
            print("review the whole branch once the tickets are done")
        print("claude -p <prompt> --agent maestro:player --output-format stream-json --verbose", *claude_args)
        print(f"--- prompt for {queue[0]}:")
        print(PROMPT.format(ticket=queue[0], branch=branch))
        return 0

    if not shutil.which("claude"):
        print("factory: claude is not on PATH", file=sys.stderr)
        return 2
    (state / "logs").mkdir(parents=True, exist_ok=True)

    limits_file = state / "limits.json"
    try:
        limits = json.loads(limits_file.read_text())
    except (OSError, ValueError):
        limits = None
    totals = {"tokens": 0, "new": 0}

    def step(label, key, prompt, gated, log_name):
        """Runs one session. Returns its status, after the budget, the tree and the checks agree."""
        nonlocal limits
        stop = None if args.no_budget else budget_stop(limits, args.max_five_hour, args.week_margin)
        if stop:
            print(f"factory: paused before {key}: {stop}. Rerun the same command later to resume, "
                  f"or pass --no-budget. {tokens_text(totals['tokens'], totals['new'])} used in this run.")
            return "paused"
        log = state / "logs" / f"{datetime.now():%Y%m%d-%H%M%S}-{os.getpid()}-{log_name}.log"
        print(f"{label}: running (log: {log})", flush=True)
        start = time.monotonic()
        before = handoff_mtime(root)
        run = run_session(prompt, claude_args, root, log, round(args.timeout * 60))
        status, reason = run["status"], run["reason"]
        if status == "done" and dirty(root):
            status, reason = "failed", "reported done but left uncommitted changes"
        if status == "done":
            for ticket in gated:
                passed, reason = gate(ticket, root, state, log)
                if not passed:
                    status, reason = "failed", (f"{ticket}: {reason}" if len(gated) > 1 else reason)
                    break
            else:
                if len(gated) > 1:
                    reason = f"the checks of all {len(gated)} tickets pass"
        if run["limits"]:
            limits = run["limits"]
            limits_file.write_text(json.dumps(limits))
        if handoff_mtime(root) == before:
            fill_handoff(root, key, status, reason)
        totals["tokens"] += run["tokens"] or 0
        totals["new"] += run["new_tokens"] or 0
        if key.startswith("review") and status == "done":
            key = f"review@{git('rev-parse', 'HEAD', cwd=root)}"
        ledger.add(ticket=key, status=status, time=datetime.now().isoformat(timespec="seconds"),
                   tokens=run["tokens"] or "", new_tokens=run["new_tokens"] or "",
                   five_hour=share((limits or {}).get("five_hour")), seven_day=share((limits or {}).get("seven_day")),
                   cost_usd="" if run["cost"] is None else f"{run['cost']:.4f}", session=run["session"] or "",
                   log=str(log), reason=reason)
        elapsed = round(time.monotonic() - start)
        windows = f"5h {share((limits or {}).get('five_hour'))}, 7d {share((limits or {}).get('seven_day'))}"
        print(f"{label}: {status} in {elapsed}s, {tokens_text(run['tokens'], run['new_tokens'])}, {windows}"
              + (f": {reason}" if reason else ""))
        if status != "done":
            print(f"factory: stopped at {key}, {tokens_text(totals['tokens'], totals['new'])} used. "
                  f"Handoff: {handoff_path(root)}")
        return status

    for n, ticket in enumerate(queue, 1):
        label = f"[{n}/{len(queue)}] {ticket}"
        if ticket in done:
            print(f"{label}: done earlier, skipped")
            continue
        status = step(label, ticket, PROMPT.format(ticket=ticket, branch=branch), [ticket], str(n))
        if status != "done":
            return 3 if status == "paused" else 1

    if not args.no_review:
        # One review of the whole branch costs less than one per ticket; a review is
        # recorded under the commit it ended on, so a rerun with nothing new skips it.
        if f"review@{git('rev-parse', 'HEAD', cwd=root)}" in ledger.done():
            print("[review] branch reviewed earlier at this commit, skipped")
        else:
            tickets = "\n".join(f"- {ticket}" for ticket in queue)
            status = step("[review] whole branch", "review", REVIEW_PROMPT.format(branch=branch, tickets=tickets),
                          queue, "review")
            if status != "done":
                return 3 if status == "paused" else 1
    print(f"factory: all {len(queue)} tickets done" + ("" if args.no_review else " and reviewed")
          + f" on {branch}, {tokens_text(totals['tokens'], totals['new'])} used. Next window: pr.")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
