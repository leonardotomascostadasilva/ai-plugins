---
name: cancel-ralph
description: Request cancellation of an active local Ralph Loop without deleting its state.
---

# Cancel Ralph

Identify the exact owning run and process. Use the actual native cancellation mechanism or ask the user to press Ctrl-C in the owning autopilot terminal. Do not signal an unrelated process or claim cancellation without confirmation.

Inspect the persisted run and actual worker termination. Preserve locks, journals and evidence; do not delete state or force recovery. If termination cannot be confirmed, report cancellation as unconfirmed and do not start another writer.
