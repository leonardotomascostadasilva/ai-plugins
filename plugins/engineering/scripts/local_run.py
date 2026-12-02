"""Local sequential task scheduler. Provider calls remain in the main session."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import tempfile
from contextlib import contextmanager

def sha(data):
    return hashlib.sha256(data).hexdigest()

def read(path):
    return json.loads(path.read_text(encoding="utf-8"))

def save(path, data):
    fd, tmp = tempfile.mkstemp(dir=path.parent)
    try:
        with os.fdopen(fd, "w", encoding="utf-8") as stream:
            json.dump(data, stream, indent=2)
            stream.write("\n")
            stream.flush()
            os.fsync(stream.fileno())
        os.replace(tmp, path)
    finally:
        if os.path.exists(tmp):
            os.unlink(tmp)

@contextmanager
def lock(run):
    path = run / ".lock"
    fd = os.open(path, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
    try:
        with os.fdopen(fd, "w") as stream:
            stream.write(str(os.getpid()))
        yield
    finally:
        path.unlink()

def location(project, name):
    if not re.fullmatch(r"[a-z0-9][a-z0-9-]{0,63}", name):
        raise ValueError("invalid run name")
    root = Path(project).resolve(strict=True)
    run = root / ".engineering" / "runs" / name
    if not run.resolve().is_relative_to(root):
        raise ValueError("run escapes project")
    return run

def init(run, spec):
    data = Path(spec).read_bytes()
    if not data.strip():
        raise ValueError("empty specification")
    run.mkdir(parents=True, exist_ok=False)
    (run / "spec.md").write_bytes(data)
    save(run / "state.json", {"approval": None, "tasks": [], "candidate": None, "review": None, "verification": None, "repairs": 0, "blocked": False})

def check_approval(run, state):
    if state["approval"] != sha((run / "spec.md").read_bytes()):
        raise ValueError("specification not approved or changed")

def plan_tasks(plan):
    if not isinstance(plan, list) or not plan:
        raise ValueError("nonempty plan required")
    seen, result = set(), []
    for task in plan:
        if not isinstance(task, dict):
            raise ValueError("invalid task")
        key, scope, criteria = (task.get(k) for k in ("id", "scope", "criteria"))
        deps = task.get("depends_on", [])
        if not isinstance(key, str) or not re.fullmatch(r"[a-zA-Z0-9_-]+", key) or key in seen:
            raise ValueError("invalid task id")
        if not isinstance(scope, str) or not scope.strip() or not isinstance(criteria, list) or not criteria or not all(isinstance(c, str) and c.strip() for c in criteria):
            raise ValueError("scope and criteria required")
        if not isinstance(deps, list) or not all(isinstance(d, str) and d in seen for d in deps):
            raise ValueError("dependencies must precede task")
        seen.add(key)
        result.append(dict(id=key, scope=scope, criteria=criteria, depends_on=deps, status="pending", attempt=0))
    return result

def change(run, action, **kw):
    with lock(run):
        path = run / "state.json"
        s = read(path)
        tasks = s["tasks"]
        if action == "approve":
            if tasks:
                raise ValueError("start a new run to change approved scope")
            if kw.get("confirm") is not True:
                raise ValueError("explicit human confirmation required")
            s["approval"] = sha((run / "spec.md").read_bytes())
        else:
            check_approval(run, s)
            if s.get("blocked"):
                raise ValueError("run blocked; review evidence")
            if action == "plan":
                if tasks:
                    raise ValueError("plan already exists")
                s["tasks"] = plan_tasks(kw["plan"])
            elif action == "claim":
                if any(t["status"] in ("running", "blocked") for t in tasks):
                    raise ValueError("active or blocked task exists")
                done = {t["id"] for t in tasks if t["status"] == "passed"}
                t = next((t for t in tasks if t["status"] == "pending" and set(t["depends_on"]) <= done), None)
                if t is None:
                    raise ValueError("no ready task")
                t["status"] = "running"
            elif action in ("pass", "fail", "recover"):
                t = next((t for t in tasks if t["status"] == "running" and t["id"] == kw.get("task") and t["attempt"] == kw.get("attempt")), None)
                if t is None:
                    raise ValueError("no matching active attempt")
                evidence = kw.get("evidence")
                if not isinstance(evidence, str) or not evidence.strip():
                    raise ValueError("evidence required")
                t["evidence"] = evidence
                if action == "pass":
                    t["status"] = "passed"
                elif t["attempt"] >= 2:
                    t["status"] = "blocked"
                else:
                    t["attempt"] += 1
                    t["status"] = "pending"
            elif action == "candidate":
                if not tasks or any(t["status"] != "passed" for t in tasks):
                    raise ValueError("unfinished tasks")
                if not isinstance(kw.get("candidate"), str) or not kw["candidate"].strip():
                    raise ValueError("candidate required")
                s["candidate"] = kw["candidate"]
                s["review"] = s["verification"] = None
            elif action == "repair":
                if not s["candidate"] or kw.get("candidate") != s["candidate"]:
                    raise ValueError("stale candidate")
                if not isinstance(kw.get("evidence"), str) or not kw["evidence"].strip():
                    raise ValueError("failure evidence required")
                s["repair_evidence"] = kw["evidence"]
                s["candidate"] = s["review"] = s["verification"] = None
                if s.get("repairs", 0) >= 2:
                    s["blocked"] = True
                else:
                    s["repairs"] = s.get("repairs", 0) + 1
                    # Reopen the named slice and its transitive dependents.
                    affected = {kw.get("task")}
                    if not any(t["id"] in affected for t in tasks):
                        raise ValueError("unknown repair task")
                    for t in tasks:
                        if t["id"] in affected or affected.intersection(t["depends_on"]):
                            affected.add(t["id"])
                            if t["attempt"] >= 2:
                                s["blocked"] = True
                                t["status"] = "blocked"
                            else:
                                t["attempt"] += 1
                                t["status"] = "pending"
                                t.pop("evidence", None)
            elif action in ("review", "verification"):
                if not s["candidate"] or kw.get("candidate") != s["candidate"]:
                    raise ValueError("stale candidate")
                if action == "verification" and not s["review"]:
                    raise ValueError("review required")
                if not isinstance(kw.get("evidence"), str) or not kw["evidence"].strip():
                    raise ValueError("evidence required")
                s[action] = kw["evidence"]
            else:
                raise ValueError("unknown action")
        save(path, s)
        return s

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("project")
    p.add_argument("run")
    p.add_argument("action", choices=["init","approve","plan","claim","pass","fail","recover","candidate","repair","review","verification","status"])
    p.add_argument("--file", type=Path)
    p.add_argument("--confirm", action="store_true")
    p.add_argument("--task")
    p.add_argument("--attempt", type=int)
    p.add_argument("--evidence")
    p.add_argument("--candidate")
    a = p.parse_args()
    try:
        run = location(a.project, a.run)
        if a.action == "init":
            init(run, a.file)
        elif a.action != "status":
            kw = vars(a)
            kw["plan"] = read(a.file) if a.action == "plan" else None
            change(run, a.action, **{k:v for k,v in kw.items() if k not in ("run","action")})
        s = read(run / "state.json")
        s["approval_current"] = s["approval"] == sha((run / "spec.md").read_bytes())
        s["ready_for_review"] = bool(not s.get("blocked") and s["approval_current"] and s["review"] and s["verification"])
        print(json.dumps(s, indent=2))
    except (OSError, ValueError, TypeError, KeyError) as exc:
        p.exit(1, f"BLOCKED: {exc}\n")

if __name__ == "__main__":
    main()
