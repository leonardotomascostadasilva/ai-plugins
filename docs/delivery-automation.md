# Explicitly authorized delivery automation

Before human approval, include in the spec:

    Delivery: owner/repo#42
    Delivery-Branch: card-42-fix

The approved spec also needs Checks-SHA256 for the strict gate. Use a trusted repository with installed Git and authenticated GitHub CLI. Origin's push URL must match the approved GitHub repository. Ensure runtime state is ignored, and commit reviewed source changes explicitly. The tool never stages or commits automatically.

    engineering delivery PROJECT RUN prepare --confirm
    engineering delivery PROJECT RUN publish --confirm
    engineering delivery PROJECT RUN status

Prepare creates the approved branch only from clean main, or reuses the current approved branch. Publish requires a clean committed current candidate, independent review evidence and strict-gate PASS; it verifies the open issue, pushes the exact commit without force, and creates or reuses an exact matching open PR targeting main. The card metadata is included. Status reads check names, states and head SHA; it never merges or polls indefinitely. Compare that SHA to the intended commit. Skipped, pending, missing and failed checks are not considered all-pass.

These are cooperative guards, not a sandbox or remote atomic transaction. A push can succeed before PR creation fails; retry only after inspecting the remote. Exact-branch reuse cannot prevent concurrent or cross-branch duplicates. Use branch protection and the card quality gate (PR #64). No automatic merges or external model API calls. Local permissions and native Git/gh authorization still apply. Test authenticated publish and status in a disposable repository before rollout; no remote acceptance has been executed here.
