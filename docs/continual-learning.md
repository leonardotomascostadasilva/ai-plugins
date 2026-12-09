# Continual learning

Invoke $continual-learning in Codex or /maestro:continual-learning in Claude Code, supplying workspace-bound session artifacts. Review the proposed AGENTS.md changes before approving. The skill is manual and local; no stop hook, cross-workspace scanning or automatic model invocation is installed. The index is cooperative, not a security boundary.

Acceptance cases: unchanged transcript produces no new review; changed transcript gets reviewed; conflicting facts are not silently adopted; rejected review leaves AGENTS.md and index unchanged; unrelated sections survive; missing native agents are disclosed; credentials are excluded; changed source or target invalidates approval. Native acceptance remains pending.

## Local incremental index

Run `engineering learning PROJECT inspect SOURCE...` with explicitly authorized, workspace-relative regular files. It outputs hashes only and does not write. Review pending source content and proposed instructions with the user. Apply the approved minimal AGENTS.md patch manually, preserving unrelated content; inspect again, verify the reviewed source identities and current target digest, and obtain approval for the resulting review_sha256 before recording with `engineering learning PROJECT record REVIEW_SHA256 --confirm SOURCE...`. The command refuses stale digests and atomically persists processed hashes only. No raw transcripts are stored in the index. The runtime does not extract facts, detect all secrets or apply AGENTS.md patches; those remain reviewed native workflow responsibilities. Keep .maestro/learning local and excluded from version control.
