# Repository guidance

- Before changing an agent or skill, read [component design](docs/component-design.md) and use [templates](templates/).
- Prefer reuse, one responsibility, least privilege and progressive disclosure. A new role needs an evidenced boundary; a new rule needs an observed failure or test.
- Preserve approval and verification requirements. Keep provider roles aligned.
- Run `python scripts/validate.py`, `python scripts/validate_components.py` and `python -m unittest discover -s scripts -p "test_*.py"` (Python 3.11+). Do not claim runtime success from static checks.
