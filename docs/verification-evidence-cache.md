# Verification evidence reuse

Use engineering evidence PROJECT RUN to obtain a compact summary of an existing strict-gate record. It checks current approved specification, current candidate fingerprint and exact persisted results digest. Missing, stale, altered or non-passing records fail closed. Failed gate results are retained for targeted inspection, but are not eligible for a hit.

This is an advisory cache of evidence for handoffs and avoiding repeated log reads. It does not execute checks, set readiness, skip a mandatory gate or assert that an environment is unchanged. SDKs, dependencies, environment variables, ignored inputs and external systems are not part of the source fingerprint. Before a new final acceptance or after a relevant environment change, rerun the approved gate. Do not claim token savings until measured.

A future true execution cache requires explicitly hermetic checks, complete input and toolchain keys and independent validation. It is intentionally not enabled in this release.
