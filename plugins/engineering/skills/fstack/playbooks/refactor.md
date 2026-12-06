# refactor

Identify observable behavior and run baseline checks. Approve scope before source edits. Inspect callers, dependencies and shared state. Prefer subtraction: remove dead paths, collapse needless layers, and migrate callers before deleting obsolete internals. Keep small verifiable changes; compare behavior against the baseline. Follow the router's final cleanup and verification rules.
