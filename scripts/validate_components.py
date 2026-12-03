"""Enforce lean component budgets and basic role parity; Python 3.11+."""
from pathlib import Path
import re
import tomllib

ROOT = Path(__file__).resolve().parents[1]
ROLES = {"explorer", "requirements", "planner", "implementer", "reviewer", "verifier"}

def budget_errors(text, words, chars):
    errors = []
    if len(text.split()) > words:
        errors.append(f"word budget exceeded ({len(text.split())}/{words})")
    if len(text) > chars:
        errors.append(f"character budget exceeded ({len(text)}/{chars})")
    return errors

def validate(root):
    plugin = root / "plugins/engineering"
    adapter = root / "adapters/codex"
    agents = {p.stem: p for p in (plugin / "agents").glob("*.md")}
    codex = {p.stem: p for p in (adapter / "agents").glob("*.toml")}
    errors = []
    def check(ok, message):
        if not ok:
            errors.append(message)
    check(agents.keys() == codex.keys(), "Claude/Codex role mismatch")
    check(ROLES <= agents.keys(), "Missing core role")
    skills = list((plugin / "skills").glob("*/SKILL.md"))
    paths = [(p, 90, 800) for p in [*agents.values(), *codex.values()]]
    paths += [(p, 230, 1900) if p.parent.name == "engineering-mode" else (p, 130, 1100) for p in skills]
    paths.append((adapter / "engineering-mode/SKILL.md", 230, 1900))
    for path, words, chars in paths:
        if not path.is_file():
            errors.append(f"Missing component: {path}")
            continue
        for err in budget_errors(path.read_text(encoding="utf-8"), words, chars):
            errors.append(f"{path.relative_to(root)}: {err}")
    models = dict(explorer='haiku', requirements='opus', planner='sonnet', implementer='sonnet', reviewer='sonnet', verifier='haiku')
    efforts = dict(explorer='low', requirements='high', planner='medium', implementer='medium', reviewer='medium', verifier='low')
    for name, path in agents.items():
        body = path.read_text(encoding="utf-8").split("---", 2)
        if len(body) != 3:
            errors.append(f"Malformed agent: {name}")
            continue
        if name in models:
            check(bool(re.search(r"(?m)^model: " + models[name] + r"$", body[1])), f"Unexpected Claude model: {name}")
        tools = re.search(r"(?m)^tools:[ \t]*(.+)$", body[1])
        if not tools:
            errors.append(f"Missing explicit tools: {name}")
            continue
        actual = {v.strip() for v in tools[1].split(",")}
        allowed = {"Read", "Grep", "Glob"}
        if name in {"reviewer", "verifier", "implementer"}:
            allowed.add("Bash")
        if name == "implementer":
            allowed |= {"Edit", "Write"}
        check(actual <= allowed, f"Unexpected tools for {name}: {actual - allowed}")
    try:
        config = tomllib.loads((adapter / "config.toml").read_text(encoding="utf-8"))
        registered = config["agents"]
        for name, path in codex.items():
            entry = registered.get(name, {})
            check(entry.get("config_file") == f"agents/{name}.toml", f"Unregistered role: {name}")
            data = tomllib.loads(path.read_text(encoding="utf-8"))
            if name in efforts:
                check(data.get("model_reasoning_effort") == efforts[name], f"Unexpected Codex effort: {name}")
            expected = "workspace-write" if name in {"implementer", "verifier"} else "read-only"
            check(data.get("sandbox_mode") == expected, f"Unexpected sandbox mode: {name}")
            check(bool(data.get("developer_instructions")), f"Empty instructions: {name}")
            if name in agents:
                body = agents[name].read_text(encoding="utf-8").split("---", 2)
                if len(body) == 3:
                    check(data.get("developer_instructions") == body[2].strip(), f"Role instruction drift: {name}")
    except (OSError, ValueError, KeyError) as exc:
        errors.append(f"Codex config: {exc}")
    return errors

if __name__ == "__main__":
    failures = validate(ROOT)
    for failure in failures:
        print(failure)
    print(f"{len(failures)} component policy errors")
    raise SystemExit(bool(failures))
