---
name: token-audit
description: Scan an existing repository for token-consumption improvements with a deterministic script. Standalone; not part of the maestro workflow.
disable-model-invocation: true
---

From the repository root, run `bash <this skill's directory>/scripts/audit.sh`. It only reads, and the same tree gives the same output: one tab-separated finding per line with severity, check, subject, evidence and fix.

Report the findings grouped by severity, high first, as a table. Do not search for more by hand. Treat each fix as a proposal, and confirm a file is generated before you suggest `-diff` for it.

Apply nothing without the user's approval. Then run the script again and show which findings cleared. In Claude Code, end by suggesting `/doctor`, which weighs installed skills, plugins and MCP servers by measured context cost.
