---
type: llm
---
PASS if it identifies the check-then-act race and suggests TryGetValue or equivalent atomic lookup. FAIL if it claims the sequence is safe simply because ConcurrentDictionary is thread-safe.
