# Lean component design

Start with an observed failure or missing capability. Prefer fixing an existing component or a deterministic check. Add a skill for reusable knowledge; add an agent only for a distinct responsibility, context, permission boundary or independent judgment. Reuse agent instances before inventing roles.

Use the templates in ../templates. Keep one job per component, one short description and a compact body. No personas, repeated workflow rules, speculative abstractions or preloaded skill catalogs. Put optional examples and domain detail in references/. Keep essential safety and acceptance gates in the active instructions.

Budget (whole file, including metadata, measured in words and Unicode characters, not tokens):
- Agent: 90 words / 800 characters.
- Skill: 130 words / 1100 characters.
- Engineering-mode entrypoints: 230 words / 1900 characters.

The orchestrator has a larger budget because it owns cross-role sequencing and approval. An exception requires a reviewed policy change and evidence, not silent budget inflation.

Review new components for overlap, minimal tools, output contract, failure case, and a positive/negative eval. A size check cannot measure semantic quality. Do not remove critical constraints just to pass a limit.

Run python scripts/validate.py and python scripts/validate_components.py before proposing a PR. Run python -m unittest discover -s scripts -p "test_*.py". Compare runtime quality and total tokens against a baseline separately.
