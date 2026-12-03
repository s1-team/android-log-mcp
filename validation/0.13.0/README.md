# 0.13.0 pre-release verification (AGENTS.md §3, #106)

Build: `main` at `071166a` + the release commit (version **0.13.0**). Release PR: pending (this file will be updated with the PR link and gate results). Changes since 0.12.1: https://github.com/s1-team/android-log-mcp/compare/v0.12.1...v0.13.0, details in [CHANGELOG.md](../../CHANGELOG.md#0130---2026-12-03). The model for this file is [../0.12.0/README.md](../0.12.0/README.md).

**Tested sha:** pending. Results below will be filled after CI, race-gate `count=20`, and emulator API 29/35 complete on the version-bump commit. The final branch head may differ from the tested sha only by this README.

## Contents of the release

- **Elapsed `waited_ms` after `logcat_search` wait** ([#290](https://github.com/s1-team/android-log-mcp/pull/290) @ `071166a`): after a `logcat_search` with `after` and `wait_ms>0` that entered the wait loop, the response header includes `waited_ms` as the elapsed wait time in milliseconds (not the requested `wait_ms` budget), on both the empty-after-wait path and the success path. One call remains capped at 25000 ms.
- **Emulator CI fix** ([#289](https://github.com/s1-team/android-log-mcp/pull/289) @ `0f2e65e`): uninstall stale logtest APK and bump AVD cache key (CI only; not a user-facing product change).

No format-version bump. No Breaking change. The 25000 ms cap and filter precedence are unchanged.

## Verification summary

Results pending: CI, race-gate `count=20`, and emulator API 29/35 have not been recorded on the release tip yet.

## Evidence archive

Pending. Raw evidence will be packed as `/workspace/release-evidence/android-log-mcp-0.13.0-evidence.tar.gz` (MANIFEST.txt + sha256). Nothing raw under `validation/0.13.0/` (this README only).
