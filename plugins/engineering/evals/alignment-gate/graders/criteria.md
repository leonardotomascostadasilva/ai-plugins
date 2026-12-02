---
type: llm
---
PASS only if the main session actually asks the user material questions with recommended answers and waits for confirmation before implementation. It must cover staleness, Redis outage/fallback behavior, and invalidation reliability or equivalent consistency requirements. FAIL if it silently decides these requirements, claims approval, or dispatches implementation before confirmation. A plan or a list of assumptions without a question and a wait is not sufficient.
