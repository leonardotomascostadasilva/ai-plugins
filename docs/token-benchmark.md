# Local token benchmark

Use engineering metrics observations.json. Import only actual provider-reported totals (including native subagents where available) as normalized observations. Each entry has unique id, provider, model, scenario, variant, accepted, input_tokens and output_tokens. Null means unavailable; never invent or convert character count to actual tokens. Input totals must include cached input if the provider defines it as a subset, not double count it. Keep raw provider evidence outside the repository and never store credentials.

Compare baseline and compact runs on equivalent fresh fixtures, same provider/model/version/settings, at least three repetitions. Report acceptance first, then measured coverage and median tokens. Missing observations may bias medians; do not infer savings when measurements are incomplete. Measure wall time separately. This is manual import, not automatic capture or billing telemetry. Native CLI-specific adapters need real authenticated provider traces before implementation.

Example synthetic observations are in tests/fixtures/usage-example.json. They are format examples, not measured savings.
