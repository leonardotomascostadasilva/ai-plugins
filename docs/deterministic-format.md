# Deterministic formatting repair

Use engineering fix PROJECT RUN --language go --file src/file.go --confirm, or --language csharp --file App.slnx --confirm. Requires an approved run, active task and reviewed local path. The Go command runs gofmt on one file; C# runs dotnet format whitespace on the explicit workspace with --no-restore. Formatting may modify all sources in that workspace, so only authorize when that scope is approved. Use installed, trusted tools and project inputs. This is not a sandbox.

Review resulting diff and run mandatory checks. Do not change semantic rules or suppress diagnostics to pass. No automatic async conversion or security code fixes. The command does not commit, push, publish or mark a task passed. Tool availability and actual format behavior need local acceptance on both supported operating systems.
