# Pstack card delivery

Start with [the local Jira workflow](maestro-fluxo-jira.md). Discuss the proposed behavior, obtain explicit approval and validate the task with the project's local checks. Keep the review and verification evidence tied to the same candidate.

Use one branch per Jira key. Check for an existing draft before creating a branch and reuse it when it matches the card and approved base. Publish the validated branch and draft through GitHub MCP only when authorized. If the connector lacks the necessary operations, deliver the candidate and draft text locally. Include the Jira URL, evidence for each acceptance criterion, independent review and remaining risks. For PRs covering this repository itself, link any relevant GitHub issue in the draft.

Return the actual PR URL and report the observed checks on its current commit. Revalidate corrections and ask for renewed approval if scope or behavior changes. Merge needs separate authorization.

For changes to the Go runtime, run `go run . validate ..`, `go test ./...`, `go vet ./...` and `gofmt -l .` from `runtime`. The formatting list should be empty. See [native acceptance](maestro-native-acceptance.md) for provider scenarios.
