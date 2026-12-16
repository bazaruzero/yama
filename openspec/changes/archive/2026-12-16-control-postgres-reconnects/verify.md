# PostgreSQL connection recovery verification

**Change** `control-postgres-reconnects`

**Verified** 2026-12-16 15:03 UTC by Codex after maintainer approval

**Baseline** `e398f91bf62835e6a9b618f8dad92ab71b373f50` on `main`

## 1. Structural validation

- [x] `openspec validate --all --json` reported all nine published
  specifications and the active change as valid.
- [x] `openspec schema validate superpowers-bridge` passed.
  `openspec validate --all --strict` reported 10 passes and zero failures.

## 2. Task completion

All 17 [tasks](tasks.md) and 21 [plan steps](plan.md) are complete.
The apply status is `all_done`. The maintainer tested the implementation
and approved a single local commit including the two edits in `sandbox/`.

## 3. Delta spec sync state

The pre-archive comparison found five additions and seven modifications.
All modified requirements retain their existing scenario titles.

| Capability | State | Changes |
| --- | --- | --- |
| agent-config | Needs sync | Add timing controls and update startup validation statuses. |
| agent-logging | Needs sync | Add connection decisions and timing. Update incident reporting and terminal status precedence during log failures. |
| metric-collection | Needs sync | Add first-refusal and recovery rules. Update connection checks, scheduling, sample production and query deadlines. |
| project-documentation | Needs sync | Add operator guidance for outages, retry logs and service supervision. |

## 4. Design and implementation checks

| Decision in [design.md](design.md) | Requirement and evidence |
| --- | --- |
| 1. Serialize physical logins | `TestConcurrentExpansionStopsAtFirstDenial`, `TestLoginDenialStopsFallback` and `TestLateLoginDenialAfterJobTimeout` check the login boundary. `TestSlowStartupVerifiesOnce` and `TestIdleDisconnectSignalsFailureBeforeAnotherLogin` cover implicit pool pings. |
| 2. Separate connection and statement outcomes | `TestOpenBoundsStartupAndPingTogether`, `TestLoginStatus`, `TestStatementFailuresStayLocal` and `TestSlotExhaustionThrottlesOnlyExpansion` cover timeout, error phase and partial capacity. |
| 3. Keep history available | `TestRuntimeOutageKeepsHistoryAndResumes` exercises a failed collection period and recovery. `TestReconnectShutdown` covers cancellation and terminal precedence. |
| 4. Bound waits and add jitter | `TestPostgresReconnectSettings`, `TestPostgresReconnectRejectsInvalidSettings`, `TestReconnectDelays` and `TestReconnectJitter` cover configuration, growth, reset and bounds. |
| 5. Report safe decisions | `TestReconnectDecisions` covers text and JSON at all levels, redaction and statuses. `TestConcurrentJobsShareSourceErrorAtDebug` retains per-job detail with one source error. |
| 6. Summarize the incident | `TestReconnectReminders` covers totals, changing causes, UTC times, a pending retry and reset. The live minute checks confirmed both log formats. |
| 7. Make retries observable | `TestReconnectDeadlineIncludesLoggingTime` checks the planned and measured waits. An independent socket fixture checked the number and timing of retry starts. |

Task and whole-change reviewers confirmed the corrections. No blocking
discrepancy remains in connection handling. The dashboard has no new
diagnostic events. The shared product version advances to 0.4.0 and the
HTTP API remains at v1.

**Sandbox warning.** The supplied launcher now uses `pkill yama`. It can
signal matching processes outside the sandbox, including dashboards,
and proceeds without waiting for exit. The development guide still
describes a working-directory restriction. The maintainer explicitly
kept the two sandbox files in scope and declined a guide edit for this
commit. The launcher was syntax-checked only.

## 5. Implementation evidence

The isolated procedure in `docs/development.md` used a disposable local
clone with `origin/main` and merge base equal to the recorded baseline.
Both bridge prechecks passed with one commit and 17 completed tasks.
The clean, temporary range `e398f91..7f65543` contained 37 paths,
3,431 insertions and 143 deletions. The changed paths, statuses, modes,
Git object IDs, SHA-256 hashes and file contents matched the approved
checkout. The 35 reviewed paths matched the last independent review
snapshot apart from the completion mark for task 6.3. The two remaining
paths were `sandbox/config.yaml` and `sandbox/run.sh`. The temporary
clone was removed. The working repository remained at the baseline for
one commit including both reports, the archive and synchronized specs.

After approval, `make build`, `make check-version` with the proposal
active, `make lint`, `make test` and `go test -race -count=1 ./...`
passed in Debian. All 223 local documentation links passed, including
152 heading references. The agent's own loader accepted the sandbox
configuration and metric definitions. `bash -n sandbox/run.sh` passed.

## 6. Design artifact locations

The [brainstorm](brainstorm.md) and [design](design.md) are in this
change directory. The check of `docs/superpowers/specs/*.md` found
no Markdown files.

## 7. Deferred manual checks

The plan contains no deferred steps. During apply an isolated PostgreSQL
Community 17.12 server recorded exactly one denied login after password
rotation and the loss of six sessions. Other checks covered HBA denial,
TLS verification, a missing database, limited slots, restart between
ten-second cycles, retained history, manual correction and shutdown.
A 61-second run recorded six retry starts and one minute reminder with
six repeats and seven failures. File rotation preserved retry numbering.

Postgres Pro was not run directly. Protocol fixtures tested SQLSTATE
handling independently of server wording. The example unit passed
`systemd-analyze verify` with the executable path changed to the local
build. No system service was installed or started.

## Overall Decision

- [x] ⚠️ PASS WITH WARNINGS

Proceed to the retrospective and archive. The sandbox scope warning
above remains an operator consideration. No push or release is authorized.
