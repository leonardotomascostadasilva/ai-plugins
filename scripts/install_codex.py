"""Install the experimental Codex team into a target project without overwriting files."""
import argparse
from pathlib import Path
import shutil
import hashlib
import json

ROOT = Path(__file__).resolve().parents[1]

def checksum(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def install(target):
    target = Path(target).resolve(strict=True)
    adapter = ROOT / "adapters/codex"
    files = {target / ".codex/config.toml": adapter / "config.toml",
             target / ".agents/skills/engineering-mode/SKILL.md": adapter / "engineering-mode/SKILL.md",
             target / ".agents/skills/engineering-mode/local_run.py": ROOT / "plugins/engineering/scripts/local_run.py"}
    for source in (adapter / "agents").glob("*.toml"):
        files[target / ".codex/agents" / source.name] = source
    manifest = target / ".agents/skills/engineering-mode/.installed.json"
    if not manifest.resolve().is_relative_to(target):
        raise ValueError("Manifest escapes project")
    previous = json.loads(manifest.read_text(encoding="utf-8")) if manifest.exists() else {}
    for dest in files:
        if not dest.resolve().is_relative_to(target):
            raise ValueError("Destination escapes project: " + str(dest))
    conflicts = [p for p, s in files.items() if p.exists() and p.read_bytes() != s.read_bytes() and previous.get(p.relative_to(target).as_posix()) != checksum(p)]
    if conflicts:
        raise FileExistsError("Refusing to overwrite: " + ", ".join(map(str, conflicts)))
    for dest, source in files.items():
        if not dest.resolve().is_relative_to(target):
            raise ValueError("Destination escapes project: " + str(dest))
        dest.parent.mkdir(parents=True, exist_ok=True)
        if not dest.exists() or dest.read_bytes() != source.read_bytes():
            shutil.copyfile(source, dest)
    manifest.write_text(json.dumps({p.relative_to(target).as_posix(): checksum(p) for p in files}, indent=2), encoding="utf-8")
    return len(files)

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("project", type=Path)
    args = parser.parse_args()
    print(f"{install(args.project)} files installed or already present")
