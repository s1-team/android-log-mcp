# 0.13.0 pre-release verification (AGENTS.md §3, #106)

Build: `main` at `071166a` + the release commit `aff8493` (version **0.13.0**). Release PR: [#291](https://github.com/s1-team/android-log-mcp/pull/291). Changes since 0.12.1: https://github.com/s1-team/android-log-mcp/compare/v0.12.1...v0.13.0, details in [CHANGELOG.md](../../CHANGELOG.md#0130---2026-12-03). The model for this file is [../0.12.0/README.md](../0.12.0/README.md).

**Tested sha:** `aff8493` (release commit; `main` `071166a` + version/CHANGELOG bump). The final branch head differs from it only by this README.

## Contents of the release

- **Elapsed `waited_ms` after `logcat_search` wait** ([#290](https://github.com/s1-team/android-log-mcp/pull/290) @ `071166a`): after a `logcat_search` with `after` and `wait_ms>0` that entered the wait loop, the response header includes `waited_ms` as the elapsed wait time in milliseconds (not the requested `wait_ms` budget), on both the empty-after-wait path and the success path. One call remains capped at 25000 ms.
- **Emulator CI change** ([#289](https://github.com/s1-team/android-log-mcp/pull/289) @ `0f2e65e`): uninstall stale logtest APK and bump AVD cache key (CI only; not a user-facing product change).

No format-version bump. No Breaking change. The 25000 ms cap and filter precedence are unchanged.

## Verification summary

| item | result | evidence |
|---|---|---|
| CI (14/14, incl. perf) | PASS on `aff8493`. Local `scripts/perf.sh --check` also passed on this tip (0 regressions, 4 allocs improvements; baselines not rewritten) | [run 47097531935](https://github.com/s1-team/android-log-mcp/actions/runs/47097531935) |
| race-gate `count=20` on `aff8493` (AGENTS.md §3 full gate for minor) | PASS, all 7 packages × linux/windows/macos (21/21 race jobs + summary). Slowest: macos `device` 4705 s, windows `device` 3719 s, windows `cmd` 3566 s, ubuntu `device` 3521 s | [run 47097930242](https://github.com/s1-team/android-log-mcp/actions/runs/47097930242), [comment](https://github.com/s1-team/android-log-mcp/pull/291#issuecomment-7379237842) |
| emulator API 29 + 35 (workflow_dispatch) | PASS: compat, service-e2e, report-e2e, app-e2e, clock-e2e, crash-gate, crash-gate-control on both APIs (see device rows). Completed 2026-12-03 08:29:01 America/St_Johns | [run 47097934219](https://github.com/s1-team/android-log-mcp/actions/runs/47097934219), artifacts `emulator-api29`, `emulator-api35` |
| SIGSTOP / upgrade / `date -s` / `set-root` / local rows | covered where Actions covers them: `set-root` + no-duplicates (logcat `-T` boundary and markers not stored twice) via service-e2e on both APIs; clock jumps / crash-ANR via clock-e2e (`adb shell date @epoch`, 0 failed checks) + crash-gate (clock set back 1 day; e1-java / e2-anr / e3-native / e3-abort PASS). Local TCG SIGSTOP / upgrade / dedicated `date -s` rows **not re-run** (service-e2e replacement uses SIGKILL, not SIGSTOP) | Actions emulator artifacts |
| `e2e-report --logs-only` | not invoked by `scripts/e2e-report.sh` or the emulator workflow; no logs-only zip in the artifacts. report-e2e itself PASS (full report + offline load) on both APIs. `--logs-only` is covered by CI unit tests (`--offline … report --logs-only`) | report-e2e logs; CI unit tests |
| Windows / macOS adb | **unverified** (CI only, as in CHANGELOG) | — |

### Race gate (`count=20` at `aff8493`)

| package | os | result | seconds |
|---|---|---|---|
| store | ubuntu-latest | pass | 222 |
| ipc | ubuntu-latest | pass | 15 |
| analysis | ubuntu-latest | pass | 21 |
| device | ubuntu-latest | pass | 3521 |
| mcpserver | ubuntu-latest | pass | 832 |
| service | ubuntu-latest | pass | 1454 |
| cmd | ubuntu-latest | pass | 1030 |
| store | windows-latest | pass | 279 |
| ipc | windows-latest | pass | 38 |
| analysis | windows-latest | pass | 26 |
| device | windows-latest | pass | 3719 |
| mcpserver | windows-latest | pass | 877 |
| service | windows-latest | pass | 1543 |
| cmd | windows-latest | pass | 3566 |
| store | macos-latest | pass | 298 |
| ipc | macos-latest | pass | 15 |
| analysis | macos-latest | pass | 27 |
| device | macos-latest | pass | 4705 |
| mcpserver | macos-latest | pass | 1125 |
| service | macos-latest | pass | 1961 |
| cmd | macos-latest | pass | 1373 |

### Emulator device rows (`results.tsv` + step `result.txt` / logs on run 47097934219)

| step | API 29 (default) | API 35 (google_apis) |
|---|---|---|
| prepare | pass (1 s) | pass (1 s) |
| compat | pass (0 s); SUPPORTED, 11 ok / 2 info | pass (3 s); SUPPORTED, 11 ok / 2 info |
| service-e2e | pass (108 s), including `set-root` and no-duplicates | pass (109 s), including `set-root` and no-duplicates |
| report-e2e | pass (18 s): 23 secrets of 16 kinds redacted, 29 LeakTest headers intact, offline load OK | pass (25 s): same official PASS line |
| app-e2e | pass (361 s); 0 failed checks, including `logcat_export` and CLI `export --out` | pass (364 s); 0 failed checks, including `logcat_export` and CLI `export --out` |
| clock-e2e | pass (160 s); 0 failed checks | pass (165 s); 0 failed checks |
| crash-gate | pass (273 s); e1-java-clock-restart, e2-anr-clock-restart, e3-native-restart, e3-abort-restart all PASS | pass (272 s); same four PASS |
| crash-gate-control | pass (96 s); e3-native-control, e3-abort-control PASS | pass (97 s); same two PASS |
| fixtures | pass (0 s) | pass (0 s) |

Boot was not retried (`meta.txt`: `emulator boot retried: false`) on either API.

## Evidence archive

Raw evidence (Actions CI / race-gate / emulator job lists, race-gate summary table, emulator artifacts): `/workspace/release-evidence/android-log-mcp-0.13.0-evidence.tar.gz` (upload as a Release asset after tagging). Nothing raw under `validation/0.13.0/` (this README only). sha256 `438ba39707b9e16b46332f57c5c59106cff0e663f599d7869e3f7a3e4e9fa149`.

Caveats: windows `cmd` at count=20 finished in 3566 s against a 65m gotest timeout. report-e2e does not run `--logs-only`; that gap is noted above. No product bug found in gates; no gate was masked.
