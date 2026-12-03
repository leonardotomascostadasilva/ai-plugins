# Bounded execution

Use the scheduler to claim one task, delegate to a native agent, and record pass, fail or recover with evidence. The scheduler limits attempts and repairs. Use [verification](verification-harness.md) for reviewed local commands. A timeout or blocked result requires inspection before recovery; never assume child processes have stopped.

The legacy standalone command retry loop is retired. The scheduler does not launch agents, hold a project-wide command lock, sandbox processes or enforce editor permissions. Use one active run per project and do not parallelize writes.
