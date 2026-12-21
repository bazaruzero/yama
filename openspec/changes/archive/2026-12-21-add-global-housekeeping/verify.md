# Verification report

**Change** `add-global-housekeeping`

**Verified** 2026-12-21 10:09 UTC by Codex after maintainer approval

| Dimension | Result |
| --- | --- |
| Completeness | 29 of 29 tasks and 25 of 25 plan steps complete |
| Correctness | 24 requirements across seven capabilities checked against implementation, tests and operator guidance |
| Coherence | All seven design decisions accounted for, with no outstanding review findings |

## 1. Structural validation

- [x] `openspec validate --all --json` and its strict variant reported ten valid items, the active change and nine specifications.
- [x] `openspec schema validate superpowers-bridge` passed.
- [x] `make build`, `make check-version`, `make lint` and `make test` passed after approval with Go 1.27.1. The active breaking proposal advances the shared version from 0.14.0 to 0.15.0.
- [x] Race checks passed for the web packages, agent command, API, store, collector, configuration, log names, monitor and self-monitoring. Native Windows segment and housekeeping tests also passed during apply.
- [x] The tracked diff, individual new files and the isolated staged diff passed whitespace checks. The reviewed files contain no Cyrillic text.

## 2. Task completion

OpenSpec reported `all_done` with 29 completed tasks and zero remaining.
The plan covers the initial implementation, the cleanup summary and
housekeeping visibility. The maintainer approved the combined work.
The independent scope and integration reviews have no open findings.

## 3. Delta spec sync state

The table records the comparison immediately before archive. All added
requirement names were absent from the main specs. Every modified
requirement had a matching original heading.

| Capability | State | Add | Modify | Scope |
| --- | --- | ---: | ---: | --- |
| agent-config | Needs sync | 2 | 1 | Global settings, directory identity and self-monitoring |
| agent-logging | Needs sync | 1 | 0 | Cleanup, errors, recovery and diagnostics |
| metric-api | Needs sync | 2 | 0 | Retained reads and worker observations |
| metric-collection | Needs sync | 1 | 1 | Worker telemetry and allocated bytes |
| metric-storage | Needs sync | 3 | 6 | Segments, retirement, source isolation, state and recovery |
| project-documentation | Needs sync | 1 | 0 | Sizing, configuration, upgrade and rollback |
| web-dashboard | Needs sync | 0 | 6 | Live status, four charts, guides, inspection, resolution and zoom |

## 4. Design and specification coherence

| Decision | Implementation and evidence |
| --- | --- |
| D1. Configuration and ownership | `internal/config/housekeeping.go` and `internal/store/segments.go:52` resolve and lock the agent child. `TestHousekeepingConfig`, `TestStorageDir` and `TestStorageConflicts` cover defaults, unsafe paths and rejected options. The example, sandbox files and `docs/agent.md` agree on the shared parent and fresh history. |
| D2. Lifetime and recovery | `internal/store/segments.go:187` handles rotation. `internal/store/segment_usage.go:173` restores accounting. `TestSegmentAccounting`, `TestSegmentFailedPublication`, `TestSegmentFailedRollbackDrainsHistory` and `TestSegmentReaderLimit` exercise restart, ownership and bounded readers. |
| D3. Chronological reads | `internal/store/segment_view.go:28`, `segment_read.go`, `segment_state.go` and `self.go` implement retained views and predecessor state. `TestSegmentRanges`, `TestSegmentSelfAndSnapshots` and `internal/api/retention_test.go` cover late data, snapshots, outages, page boundaries and cursors. |
| D4. Retirement | `internal/store/housekeeping.go:312` checks age before actual allocation. Tests cover partial expiry, links, pinned readers, failed remeasurement, interrupted retirement and resuming size pressure toward 95%. |
| D5. Numeric reads | `internal/api/api.go:127` visits raw points and `internal/web/agent/agent.go:126` decodes them incrementally. The API and client suites cover failed streams, ordering and identity. [Measurements](measurements.md) document lower allocations and the read latency trade-off. |
| D6. Diagnostics and stop | `internal/store/housekeeping_events.go:98` emits one INFO result per pass with removals. The summary, deadline and shutdown tests cover both formats, level filtering, partial failure, safe causes and cancellation. |
| D7. Self-monitoring | `internal/store/housekeeping_monitor.go:119`, `housekeeping_depth.go:26` and `internal/monitor/monitor.go:114` supply interval observations, bounded depth lookup and retry handling. `internal/web/server/self.go` and `internal/web/chart` provide the live block, charts, historical guides and interval statistics. |

The 454-case browser run used an earlier binary. It passed 453 cases and
missed the newly added isolated-point marker. All 95 targeted checks passed
after rebuilding. A fresh post-approval build passed the six selected
self-monitoring and dynamic line cases, including that marker, local zoom
and older-agent behavior.

A temporary Linux agent with an unreachable PostgreSQL fixture recorded
all twelve new series. Its live status and INFO event agreed on one segment
removed by age and 24,576 bytes reclaimed. The five-second retention window
was specific to this smoke test. No production database was used.

## 5. Implementation signal

The [isolated evidence procedure](../../../../docs/development.md#isolated-commit-evidence)
kept the working repository on the approved base until the final commit.
A disposable local clone had the same `origin/main` and merge base,
`41feac6be92c1370af8d4f694eb1c925c141c1cc`. Its temporary tip was
`1915adbe6131e8b30cb2ee7b794b6f804625fdd1`. The bridge prechecks
returned one commit and 29 completed tasks.

The isolated checkout was clean. All 80 modified and 50 added files matched
the approved originals byte for byte. There were no deletions. The tracked
patch matched with full object IDs. The complete binary patch matched the
isolated index and had SHA-256
`7ca2e630e6d0e674b7a437b05959d65b15091c2eef799f7f4274355f5941194e`.
The temporary clone was removed. No remote publication was requested.

## 6. Front-door routing

No files were found under `docs/superpowers/specs/*.md`. Brainstorming,
design and planning stayed with this change.

## 7. Deferred manual checks and coverage

There are no deferred plan rows. The [load fixture](measurements.md)
exercises a local 1 GB budget. Its sampled peak does not guarantee a
maximum overshoot or a production latency bound. A large active write or
a reader holding a segment can delay reclamation.

## Overall Decision

- [x] ✅ PASS

Proceed with the retrospective and archive. Include both reports and all
seven synchronized specifications in the approved local commit.
