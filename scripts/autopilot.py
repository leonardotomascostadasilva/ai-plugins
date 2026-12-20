#!/usr/bin/env python3
"""Runs the maestro agent's implement, review and pr stages without you: each ticket,
the review and the pr get a fresh `claude -p` session, which is the /clear, and the
loop says "continue" until review.md holds the pull request's `PR:` line.

Run it from the project root once refine has published the approved tickets. With the
local tracker it finds the feature itself; with another tracker, such as Jira, pass
--feature, and progress is read from the commits and .scratch/<feature>/review.md.

    python3 <plugin>/scripts/autopilot.py [--feature F] [--model sonnet] [--max-window 95] [-- claude args]

A ticket that changes nothing gets one more fresh try with the agent's Open line; a
second miss stops the loop and prints the agent's reply, since it is waiting for you.
It also stops when the pull request is open or the five-hour window passes --max-window.
Arguments after `--` go to claude, such as --permission-mode or --allowedTools; the
default is --permission-mode acceptEdits, so allow your build and test commands in
.claude/settings.json. Each stage appends a row to .scratch/<feature>/autopilot.tsv."""
import argparse
import csv
import json
import subprocess
import sys
import time
from pathlib import Path


def git(*args):
    proc = subprocess.run(["git", *args], capture_output=True, text=True)
    return proc.stdout.strip()


def state(folder):
    tickets = sorted((folder / "issues").glob("*.md"))
    status = [line for t in tickets for line in t.read_text().splitlines() if line.lstrip("*").startswith("Status")]
    review = folder / "review.md"
    text = review.read_text() if review.exists() else ""
    return git("rev-parse", "HEAD"), tuple(status), text, any(l.startswith("PR:") and "://" in l for l in text.splitlines())


def run_stage(feature, model, extra, retry_note=""):
    cmd = ["claude", "-p", f"continue with .scratch/{feature}{retry_note}", "--agent", "maestro:maestro", "--model", model,
           "--output-format", "stream-json", "--verbose", *(extra or ["--permission-mode", "acceptEdits"])]
    out = subprocess.run(cmd, capture_output=True, text=True, stdin=subprocess.DEVNULL).stdout
    result, window = {}, {}
    for line in out.splitlines():
        try:
            event = json.loads(line)
        except ValueError:
            continue
        if event.get("type") == "result":
            result = event
        if event.get("type") == "rate_limit_event":
            window = (event.get("rate_limit_info") or {}).get("unifiedWindows") or window
    usage = (result.get("modelUsage") or {}).values()
    tokens = sum(u.get(k, 0) for u in usage for k in
                 ("inputTokens", "cacheCreationInputTokens", "outputTokens", "cacheReadInputTokens"))
    five_hour = (window.get("five_hour") or {}).get("utilization", 0)
    return result.get("result") or "", tokens, result.get("total_cost_usd") or 0, five_hour


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--feature", help="folder under .scratch/; needed when there are several")
    parser.add_argument("--model", default="sonnet")
    parser.add_argument("--max-window", type=float, default=95, help="stop above this five-hour use, in percent")
    parser.add_argument("--max-stages", type=int, default=30)
    args, extra = parser.parse_known_args()
    extra = extra[1:] if extra[:1] == ["--"] else extra

    features = [p.name for p in Path(".scratch").iterdir() if (p / "issues").is_dir()] if Path(".scratch").is_dir() else []
    feature = args.feature or (features[0] if len(features) == 1 else None)
    if not feature:
        sys.exit(f"autopilot: name the feature with --feature; local features with tickets: {', '.join(features) or 'none'}")
    folder = Path(".scratch") / feature
    folder.mkdir(parents=True, exist_ok=True)
    ledger = folder / "autopilot.tsv"

    retry_note = ""
    for n in range(1, args.max_stages + 1):
        before = state(folder)
        if before[3]:
            print(f"autopilot: done; the review and the pull request are in {folder}/review.md.")
            return 0
        started = time.time()
        reply, tokens, cost, five_hour = run_stage(feature, args.model, extra, retry_note)
        after = state(folder)
        lines = [l for l in reply.splitlines() if l.startswith(("Done:", "Open:"))] or reply.strip().splitlines()[-1:]
        row = {"stage": n, "secs": round(time.time() - started), "tokens": tokens, "cost_usd": round(cost, 4),
               "five_hour": f"{five_hour:.0%}", "commit": after[0][:7], "summary": " | ".join(lines)}
        new = not ledger.exists()
        with ledger.open("a", newline="") as f:
            writer = csv.DictWriter(f, row.keys(), delimiter="\t")
            if new:
                writer.writeheader()
            writer.writerow(row)
        print(f"[{n}] {row['secs']}s, {tokens / 1000:.0f}k tokens, ${row['cost_usd']}, 5h {row['five_hour']}: {row['summary']}", flush=True)
        if after == before and retry_note:
            print("autopilot: the stage changed nothing twice; the agent is waiting for you:\n" + reply.strip())
            return 2
        retry_note = "" if after != before else (
            ". The last try changed nothing and said: " + (row["summary"] or "nothing") + ". Settle it from the spec and ticket and finish the stage.")
        if five_hour * 100 > args.max_window:
            print(f"autopilot: the five-hour window is at {five_hour:.0%}; run it again once it resets.")
            return 3
    print(f"autopilot: stopped after {args.max_stages} stages.")
    return 1


if __name__ == "__main__":
    sys.exit(main())
