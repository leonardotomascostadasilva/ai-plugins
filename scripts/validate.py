"""Check marketplace and plugin structure using only Python's standard library."""
import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]

def validate(root):
    errors = []
    def require(condition, message):
        if not condition:
            errors.append(message)
    def manifest(path):
        try:
            return json.loads(path.read_text(encoding="utf-8"))
        except (OSError, ValueError) as exc:
            errors.append(f"{path}: {exc}")
            return {}
    catalog = manifest(root / ".claude-plugin/marketplace.json")
    require(bool(catalog.get("plugins")), "Marketplace has no plugins")
    names = set()
    for entry in catalog.get("plugins", []):
        name, source = entry.get("name"), entry.get("source")
        require(name not in names, f"Duplicate plugin: {name}")
        names.add(name)
        if not isinstance(source, str) or not source.startswith("./"):
            errors.append(f"Invalid local source: {source}")
            continue
        plugin = (root / source).resolve()
        if not plugin.is_relative_to(root.resolve()):
            errors.append(f"Source escapes repository: {source}")
            continue
        data = manifest(plugin / ".claude-plugin/plugin.json")
        require(data.get("name") == name, f"Plugin name mismatch: {name}")
        skills = {p.parent.name: p for p in (plugin / "skills").glob("*/SKILL.md")}
        agents = {p.stem: p for p in (plugin / "agents").glob("*.md")}
        require(bool(skills), f"No skills in {name}")
        for component, path in [*skills.items(), *agents.items()]:
            text = path.read_text(encoding="utf-8")
            parts = text.split("---", 2)
            if len(parts) != 3 or parts[0].strip():
                errors.append(f"Missing frontmatter: {path}")
                continue
            require(bool(re.search(r"(?m)^name:\s*" + re.escape(component) + r"\s*$", parts[1])), f"Name mismatch: {path}")
            require(bool(re.search(r"(?m)^description:\s*\S", parts[1])), f"Missing description: {path}")
            require(bool(parts[2].strip()), f"Empty instructions: {path}")
            for target in re.findall(r"\bengineering:([a-z][a-z0-9-]*)", parts[2]):
                require(target in skills or target in agents, f"Unknown component {target}: {path}")
            for target in re.findall(r"\]\((references/[^)]+)\)", parts[2]):
                require((path.parent / target).is_file(), f"Missing reference {target}: {path}")
        for prompt in (plugin / "evals").glob("**/prompt.md"):
            if "results" in prompt.parts:
                continue
            require(any((prompt.parent / "graders").glob("*.md")), f"Missing graders: {prompt}")
    return errors

if __name__ == "__main__":
    failures = validate(ROOT)
    for failure in failures:
        print(failure)
    print(f"{len(failures)} structural errors")
    raise SystemExit(bool(failures))
