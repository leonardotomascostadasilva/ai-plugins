# Comparing baseline and pstack

Run engineering eval-compare baseline.json pstack.json to compare existing isolated evaluation results without provider calls. Negative observed_token_delta_pct means fewer observed tokens for the pstack-labelled result. It is omitted when either result failed or usage is unknown. The report explicitly labels provenance unverified.

A valid experiment requires the same fixture commit, provider/model, task, independent regression checks, attempt/timeout/token budgets and environment. Use separate disposable workspaces and provider configurations. Confirm no plugin is active in baseline and actual pstack activation in treatment using provider evidence. Retain configuration, check and plugin digests, actual agent events and raw results locally. Randomize order and repeat pairs before drawing conclusions. Do not equate passing checks with complete code quality.

The existing eval command executes a single variant and requires explicit --execute authorization. Its --isolated option creates a detached worktree; installing a plugin in the source checkout does not automatically install it in that worktree. Automated treatment installation, provenance capture, paired execution and live provider acceptance are pending. Do not run paid calls until approved.
