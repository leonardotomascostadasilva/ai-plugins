---
max_turns: 10
allowed_tools: [Read, Glob, Grep, Skill]
---
We need to design a new merchant cache invalidation mechanism across five API instances. We do not know the maximum allowed staleness, failure behavior when Redis is down, or consistency requirements. Help define requirements and acceptance criteria; do not implement yet.
