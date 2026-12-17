# Verification Report

**Change** `store-metrics-on-change` (DATA-06)

**Verified at** 2026-12-17 17:18 UTC+03:00

**Verifier** Codex

## 1. Structural validation

- [x] `openspec validate --all --json` reported `valid: true` for the
  active change and all nine capability specs. Strict validation passed
  for all ten items. The `superpowers-bridge` schema passed validation.

## 2. Task completion

- [x] All 12 tasks and 25 steps in the five-part plan are complete.
  Independent specification and quality reviews covered each part and
  the full diff. The last review confirmed both text encoding and
  oversized sample guidance fixes. No findings remain open.
- [x] The maintainer tested the historical reads and approved completion
  and a single local commit.

## 3. Delta spec sync state

Each delta was compared with its capability before archive. The 10
modified requirements retain all 52 existing scenario names.

| Capability | State | Modifications | Additions |
| --- | --- | ---: | ---: |
| `agent-config` | Needs sync | 1 | 0 |
| `metric-collection` | Needs sync | 3 | 1 |
| `metric-storage` | Needs sync | 4 | 2 |
| `metric-api` | Needs sync | 2 | 1 |
| `project-documentation` | Needs sync | 0 | 1 |

## 4. Design and spec coherence

| Design decision | Verified behavior and evidence |
| --- | --- |
| Optional filtering | `TestChangesOnly` and `TestChangesOnlyScalar` preserve repeated readings by default. Disabled definitions still reject invalid flags. |
| Exact text | `TestReadTextRowsPreservesValue` and `TestReadTextRowsReportsFinalCursorError` cover the string and cursor contracts. NULL fails collection. |
| Persistence | `TestLatestTextSurvivesReopenAndKeepsExactChanges` checks original times and text history across restart. `TestLatestTieUsesLastSavedType` covers cross-kind ties. |
| Comparison scope | `TestChangesOnlyMulti` checks each column independently. `TestSnapshotIfChangedKeepsWholeTransitionsAcrossRestart` checks full dynamic results including changes to empty snapshots. |
| Historical state | `TestLatestAsOf` and `TestTextHistorySparseWindows` distinguish a known value at a cutoff from actual samples in a range. A lookup before the first sample returns 404. |
| Response limits | `TestTextHistoryEncodedLimit` checks an exact fit and a one-byte overflow across a UTF-8 boundary. `TestTextHistoryDiscardsPartialResults` checks cancellation, storage failure and 422 responses. |
| Operations | The configuration example and `docs/api.md` describe role, version, full history and historical cutoffs. `TestTextChangesOnlyRecoveryAndRetry` checks failed writes, successful unchanged polls and recovery. |

No design drift was found. The agent retains safe collection diagnostics
and `metric_read_failed` for failed API reads. The dashboard's numeric
queries and diagnostic policy remain unchanged.

## 5. Implementation evidence

The approved baseline is `2a679ac95a116b8354f6c0d8000528e27bcfeb2a`.
Following `docs/development.md`, the bridge checks ran in a disposable
local clone with that merge base and a clean working tree. Both prechecks
passed with one commit (`2a679ac..5b31681`) and 12 completed tasks.
All 42 approved paths matched the working copy, including 21 additions,
21 modifications and no deletions. The isolated diff contained 2,729
insertions and 97 deletions. Git trees, binary patches, byte contents
and SHA-256 checksums matched. The temporary clone was removed.

The maintainer subsequently requested that the same local commit include
`sandbox/metrics.yaml` alongside the implementation and archive. The
agent's configuration loader resolved all ten definitions with both
`sandbox/config.yaml` and `sandbox/config_uat.yaml`. The enabled
`server_role` and `server_version` definitions match the text examples
and use `changes_only: true`. No publication was requested.

After approval, `make build`, `make check-version`, `make lint` and
`make test` passed. Fresh race tests passed for configuration, PostgreSQL,
storage, collection, API and the dashboard agent client. The active
proposal selects a minor version increase from 0.5.1 to 0.6.0.

## 6. Artifact locations

The brainstorm, design and plan are in this change directory. The
`docs/superpowers/specs/*.md` check found no misplaced design files.

## 7. Deferred manual checks

No plan steps were deferred. The initial smoke test used PostgreSQL 17.12
with a private socket and a temporary Badger directory. It exercised the
example queries, restart, failure recovery and rollback. After the
historical read update, a separate fixture reopened Badger and queried
both the HTTP handler and the built agent with PostgreSQL offline. Two
sparse periods returned PostgreSQL 15 and 16 with their original times.
The complete text history contained exactly two stored readings.
An independent ordered reference agreed with 630 cutoffs and 300 ranges.

## Overall Decision

- [x] ✅ PASS — Proceed to retrospective, spec sync, archive and one
  local commit.
