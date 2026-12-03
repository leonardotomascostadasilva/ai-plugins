# Go binary distribution

The Go distribution workflow builds Windows and macOS binaries for amd64 and arm64. Pull requests produce downloadable Actions artifacts without publishing a release. A pushed version tag prepares a draft release with four executables and SHA256SUMS. Publishing the draft remains a human decision.

Download the asset for your OS and architecture from a trusted Actions run or approved release. Verify its SHA-256 against the accompanying checksum (PowerShell Get-FileHash or macOS shasum -a 256). For macOS, set executable permission with chmod +x after verification. Checksums detect accidental corruption; they do not authenticate an untrusted release source.

The binary supports --version, --help, validate, install codex and run. Claude resolves the trusted engineering executable on PATH. Codex uses the executable copied into the project by engineering install codex REPOSITORY PROJECT. Do not use the legacy Python installer with these entrypoints. The legacy scripts remain for transitional tests only. Private repositories require an authenticated download; the runtime does not fetch assets or request API keys.

For development, run go build -o engineering . inside runtime (engineering.exe on Windows). A native smoke test of the downloaded artifact and provider entrypoints is required before release.
