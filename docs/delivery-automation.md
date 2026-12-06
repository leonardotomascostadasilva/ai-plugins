# Explicitly authorized delivery automation

Before human approval, include in the spec:

    Delivery: owner/repo#42
    Delivery-Branch: card-42-fix
    Delivery-Check: build
    Delivery-Check: test

Use one Delivery-Check line per exact required GitHub check name, taken from the reviewed target repository policy (for example, Go quality gate). An empty or duplicate list is rejected. Existing delivery specs must be updated and approved again. The approved spec also needs Checks-SHA256 for the strict gate. Use a trusted repository with installed Git and authenticated GitHub CLI. Origin's push URL must match the approved GitHub repository. Ensure runtime state is ignored, and commit reviewed source changes explicitly. The tool never stages or commits automatically.

    engineering delivery PROJECT RUN prepare --confirm
    engineering delivery PROJECT RUN publish --confirm
    engineering delivery PROJECT RUN status

Prepare creates the approved branch only from clean main, or reuses the current approved branch. Publish requires a clean committed current candidate, independent review evidence and strict-gate PASS; it verifies the open issue, pushes the exact commit without force, and creates or reuses an exact matching open PR targeting main. The card metadata is included. Status requires the open PR head to equal local HEAD, reads checks, and rechecks the PR identity and head. Every approved check name must occur exactly once and every returned check must be successful. Missing, ambiguous, skipped, pending and failed checks are rejected. It never merges or polls indefinitely. This does not discover branch-protection rules automatically or authenticate check producers; keep approved names aligned with repository policy.

These are cooperative guards, not a sandbox or remote atomic transaction. A push can succeed before PR creation fails; retry only after inspecting the remote. Exact-branch reuse cannot prevent concurrent or cross-branch duplicates. Use branch protection and the card quality gate (PR #64). No automatic merges or external model API calls. Local permissions and native Git/gh authorization still apply. Test authenticated publish and status in a disposable repository before rollout; no remote acceptance has been executed here.
