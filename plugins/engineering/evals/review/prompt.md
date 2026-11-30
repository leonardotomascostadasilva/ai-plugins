---
max_turns: 8
allowed_tools: [Read, Glob, Grep, Skill]
---
Review this change: `if (cache.ContainsKey(key)) return cache[key];` where other threads can remove entries concurrently and cache is a ConcurrentDictionary. Explain the concrete risk and minimal fix.
