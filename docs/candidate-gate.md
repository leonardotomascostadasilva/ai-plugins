# Approved verification gate

Opt in by adding exactly one line to the specification before approval:

    Checks-SHA256: <lowercase SHA256 of the reviewed checks.json bytes>

After candidate registration and independent review:

    engineering run PROJECT RUN gate --candidate ID --file CHECKS --confirm

The local CLI validates the exact configuration, refuses free-form verification for opted-in specs, runs all checks, requires PASS and compares the candidate before and after execution. A rerun that reaches execution clears earlier verification first. Evidence is saved alongside state. This is a cooperative integrity mechanism, not a sandbox, cryptographic attestation or proof of independent review. Do not execute untrusted commands. Legacy specs retain existing behavior.

At a Git worktree root the fingerprint uses tracked and unignored untracked files, excluding runtime state. Ignored generated artifacts no longer invalidate candidates. Tracked files remain covered even if ignored. Submodules/directories and symlinked parent paths fail closed. Non-Git projects retain the original walk; existing candidates may require registration again. External dependencies, ignored files and environment are not attested. Do not reuse a passing gate across environments.
