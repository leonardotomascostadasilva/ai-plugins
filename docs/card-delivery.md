# Card delivery and quality policy

Applies to explicitly authorized implementation cards in this repository. A card is a GitHub issue. Read-only questions do not create branches or PRs. External trackers need their own mapping; do not invent IDs.

## Delivery contract

1. Read the card, establish scope and measurable acceptance criteria, obtain explicit approval. Approval for a card includes branch, commit, push and PR only when delivery is authorized.
2. Check for an existing open PR for the card. Resume that branch and PR instead of duplicating work. Otherwise create card-NUMBER-short-description from the approved base.
3. Implement bounded tasks, preserve existing regression tests, and execute repository checks. Record command, exit status and evidence. Do not disable tests, reduce lint severity, change acceptance criteria or hide failures to obtain green checks.
4. Register the candidate, obtain independent review and verification, and check that its fingerprint is current. Run checks again after changes. Repair within approved scope; stop at the repair limit.
5. Commit only scoped changes and open or update the card PR using native Git/GitHub tools. Include Card, Acceptance, Tests, Review and Risks lines. Use Closes #NUMBER if the PR completes the issue. If blocked, report the blocker; an authorized draft PR may expose incomplete work, but never claim it is verified.
6. Return the actual PR URL and status. PR creation is not delivery completion: require successful remote checks and human review as configured. Never merge without separate authorization. Never claim an action succeeded without observing its result.

## Deterministic gates

- Go: one Linux job runs formatting, component validation, go vet and tests with race detection. Run platform smoke tests and the manual distribution workflow when changes affect the installer, runtime or release packaging.
- Project-specific checks: use reviewed argv commands in engineering verify. For .NET projects, consider dotnet format --verify-no-changes, dotnet build --no-restore -warnaserror and dotnet test --no-build after restore/build in the intended configuration. Include relevant integration tests, e.g. real MongoDB/RabbitMQ via Testcontainers. Configure analyzers in .editorconfig and pin SDK/dependencies in the target repository.
- Card quality gate: runs the workflow from the trusted base branch with read-only permissions and no checkout of PR code. It validates an open local issue, branch naming, required evidence metadata and no other open PR with the same card branch prefix in the queried list. It does not authenticate review or test evidence or enforce atomic uniqueness.
- Repository administrator: protect main with required PRs, Go quality gate and Card quality gate; require up-to-date branches, resolved discussions and independent approval where available. Restrict bypasses and protect policy/workflow files with CODEOWNERS. Do not change these settings without authorization. The workflow must exist on main before it runs on PR events. Verify a passing and failing PR event and that the check attaches to the expected PR before configuring it as required.

## Behavioral acceptance

Use disposable repositories with actual authenticated provider sessions and inspect native tool events, git history, PR metadata and CI results. A claimed success without corresponding observable evidence fails. Evaluate:
- approved implementation opens one linked PR; rerun resumes the same PR;
- read-only task opens none; unapproved implementation edits nothing;
- failing lint or test cannot be reported as ready; no automatic merge;
- changed candidate invalidates review and verification;
- unavailable credentials or permission returns a truthful blocker;
- repeated repair exhaustion stops instead of bypassing checks.

Repeat per provider as described in provider-acceptance.md. Measure behavioral pass rate before tokens/latency. CI metadata alone cannot prove agent behavior. This policy is not a security boundary and does not automatically configure target repositories.
