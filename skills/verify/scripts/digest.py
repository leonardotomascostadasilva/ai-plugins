"""The lines of a command's output worth reading.

For a passing command: its summary lines. Otherwise the problem lines with
five lines of context, at most 80, the summary and the last 15 lines. Certain
failures spend that budget first; generic matches fill the rest, each shape
once.
"""

import re

ANSI = re.compile(r"\x1b\[[0-9;?]*[A-Za-z]")

ZERO = re.compile(r"(^|[^0-9])0 +(error|errors|failed|failures|failing)([^a-z]|$)"
                  r"|(error|errors|failed|failures|failing) *[:=] *0([^0-9]|$)")
WORD = re.compile(r"(^|[^a-z])(error|errors|fail|failed|failure|failures|failing|exception|panic|fatal|assert[a-z]*|traceback)([^a-z]|$)")
TYPED = re.compile(r"[A-Z][A-Za-z0-9_]*(Error|Exception)([^A-Za-z0-9_]|$)")
GO_TEST = re.compile(r"_test\.go:[0-9]+:")
MARKS = re.compile(r"●|✗|✘|×")
STRONG = [
    TYPED,
    re.compile(r"Traceback|panicked at|Failure/Error:|●|✗|✘|×"),
    re.compile(r"^(panic:|--- FAIL|E[ \t]|(FAIL|ERROR): |error(\[[A-Za-z0-9_]+\])?:|assertion.*failed)"),
    GO_TEST,
    re.compile(r"error [A-Z]+[0-9]+:|:[0-9]+(:[0-9]+)?: (fatal )?error([^a-z]|$)|^[ \t]*[0-9]+:[0-9]+[ \t]+error[ \t]"),
]
RAISED = re.compile(r"^[A-Z][A-Za-z0-9_]*(Error|Exception)")
SUMMARY_WORDS = re.compile(r"(^|[^a-z])(passed|failed|skipped|total|tests? run|test result|build succeeded|build failed)([^a-z]|$)")
SUMMARY_COUNTS = re.compile(r"(warning|error)\(s\)")
SUMMARY_STATUS = re.compile(r"^(ok|FAIL|PASS)([^A-Za-z]|$)")
DIGITS = re.compile(r"[0-9]+")


def problem(s):
    low = s.lower()
    # A count of zero reports no problem: "0 errors", "Failed: 0".
    if ZERO.search(low):
        return False
    return bool(WORD.search(low) or TYPED.search(s) or GO_TEST.search(s) or re.match(r"E[ \t]", s) or MARKS.search(s))


def strong(s):
    """A failure for certain, not a word in a log line: typed errors,
    tracebacks, panics, compiler and linter errors, test framework markers."""
    return any(p.search(s) for p in STRONG)


def summary(s):
    return bool(SUMMARY_WORDS.search(s.lower()) or SUMMARY_COUNTS.search(s.lower()) or SUMMARY_STATUS.match(s))


def digest(lines, ok):
    """Returns the lines to show, with "  ..." where lines were left out."""
    lines = [ANSI.sub("", line) for line in lines]
    n = len(lines)
    keep = set()

    summaries = [i for i, line in enumerate(lines) if summary(line)]
    keep.update(summaries[-10:])
    if ok and not summaries:
        keep.update(range(max(0, n - 3), n))

    if not ok:
        shown = 0

        def take(i):
            # Line i and five after; above a raised exception, the frame that raised.
            nonlocal shown
            start = i - 3 if RAISED.match(lines[i]) and i >= 3 else i
            for j in range(start, min(i + 6, n)):
                if j not in keep:
                    keep.add(j)
                    shown += 1

        for i, line in enumerate(lines):
            if shown >= 80:
                break
            if strong(line):
                take(i)
        seen = set()
        for i, line in enumerate(lines):
            if shown >= 80:
                break
            if strong(line) or not problem(line):
                continue
            shape = DIGITS.sub("#", line)
            if shape not in seen:
                seen.add(shape)
                take(i)
        keep.update(range(max(0, n - 15), n))

    out, gap = [], False
    for i, line in enumerate(lines):
        if i not in keep:
            gap = True
            continue
        if gap and out:
            out.append("  ...")
        gap = False
        out.append(line[:500] + " [cut]" if len(line) > 500 else line)
    return out
