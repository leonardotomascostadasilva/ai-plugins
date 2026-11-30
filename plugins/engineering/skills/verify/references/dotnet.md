# .NET verification

Discover solution, project and CI commands first. Prefer existing test filters and fixtures. Run relevant dotnet build/test commands; run broader tests when impact warrants it. For persistence or concurrency changes, prefer integration tests against isolated real dependencies. Never target production services. Report exact commands and exit status; distinguish unavailable dependencies from passing tests.
