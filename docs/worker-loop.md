# Bounded local command loop

For reviewed, explicitly authorized local commands, use `python scripts/worker_loop.py /path/to/project commands.json --execute`. The JSON contains one to three argv arrays, in attempt order. It stops on success, after two repairs, or on a timeout/launch failure. A project-local exclusive lock prevents simultaneous cooperating runner instances. After a crash inspect the owner and confirm no worker or child process remains before manually removing a stale lock.

This runs commands, not native Claude or Codex agents. It does not sandbox executables, kill descendant processes, authenticate approvals, or stop direct editor writes. Use only trusted commands in a disposable workspace. Do not enable parallel writes; native worktree integration requires separate validation. The lock is cooperative and not a security boundary.
