---
name: verify
description: Run this repository's full gate exactly as CI does. Use before reporting any change as done, before pushing, and when asked to verify, check or test the repository.
allowed-tools: Bash(bin/verify), Bash(aidlc version), Bash(bun --version)
---

# Verify

CI runs one script, so this skill runs the same one.

1. Confirm the pinned tools: `aidlc version` matches `.engine-version` and `bun --version` matches `.bun-version`. If either differs, stop and say so; run `bin/install-engine` for the engine.
2. Run `bin/verify` from the repository root. It stops at the first failure.
3. Report a table with one row per section the script printed (engine version, each plugin's validate and compose, plugin tests, Go checks per example) and pass or fail for each. On a failure, quote the failing output.

Do not rerun with looser settings. When `.github/workflows/ci.yml` changes, `bin/verify` and this skill change in the same pull request.
