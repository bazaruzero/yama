# Verification Report

**Change** `add-dynamic-counter-rates`

**Verified at** 2026-12-24 09:02 UTC

**Verifier** Codex, using the Superpowers bridge checks after maintainer approval

## 1. Structural validation

- [x] `openspec validate --all --json` returned `valid: true` for the change
  and all nine published specifications. Strict validation passed all ten.
- [x] `openspec schema validate superpowers-bridge` passed.
- [x] With the proposal active, `make check-version` confirmed the compatible
  change from 0.19.0 to 0.20.0.

## 2. Task completion

- [x] All 13 tasks and 15 plan steps are checked. No open items remain.
- [x] The final pre-archive run of `make build`, `make lint`, `make test`
  and `go test -race ./internal/web/...` passed.
- [x] The complete browser and numerical suite passed 482 tests. After the
  final refinement for resets inside a display interval, all 104 affected
  checks and two standalone preview checks passed. The approval run repeated
  the 34 rate and numerical smoothing checks successfully.
- [x] Independent reviews covered each task and the whole change. Follow-up
  review confirmed the smoothing fix. No unresolved findings remain.

## 3. Delta spec sync state

The comparison with the published requirements before archive found four
revised requirements and two additions.

| Capability | State | Scope |
| --- | --- | --- |
| ui-config | Needs sync | Extend graph rates and validate the optional reset reference offline |
| web-dashboard | Needs sync | Update retrieval, lines and stacks. Add per-key rates and reset boundaries |
| project-documentation | Needs sync | Add configuration, upgrade, rollback and diagnostic guidance |

## 4. Design and specification checks

| Decision | Evidence |
| --- | --- |
| Accept rates only on eligible charts | `TestGraphRateValidation`, `TestGraphRateResetFamily` and `TestDynamicRateTypes` cover invalid YAML, wrong chart modes and incompatible histories. |
| Keep one verified source and deadline | `TestDynamicRateStandalone` and `TestDynamicRateSplitFailures` cover the companion read, split boundaries, failures and recovery. |
| Derive rates before reducing history | `TestDynamicRatePairs`, `TestDynamicRateIntervals` and `TestDynamicRateReset` cover irregular intervals, missing members, zero and a rising counter across a reset. |
| Preserve rate boundaries in areas | `TestDynamicRateDenseInteriorReset` and the browser cases in `dynamic_rate.cjs` cover mixed intervals, continued peers, hidden keys, shared smoothing and resize. |
| Start every selection with a baseline | `TestDynamicRateCoverage` and the browser cases compare local zoom with a fresh request and check Reset, refresh, standalone display, statistics and fallback for invalid coverage. |
| Provide a usable example | `TestGroupedTemplates` checks the optional graph and both companion outputs. The isolated database exercise below verified the example independently of the local template. |

No design drift remains. Agent diagnostics are unchanged. Dashboard reads
reuse the configured family diagnostics. The failure tests check attribution,
suppression and recovery without publishing partial results. The optional
companion adds a history read only when configured. Collection, storage,
source isolation and the read-only API remain unchanged.

## 5. Implementation evidence

The [isolated commit procedure](../../../../docs/development.md#isolated-commit-evidence)
used a disposable local clone. Its merge base with `origin/main` matched the
recorded starting commit. The prechecks counted one commit and 13 completed
tasks. The clone had a clean working tree.

- Disposable range `ba4c2778f2f5a7a32fdcd4fe3364c30749cd5a8e..b22f6fbc0d50ba494be742b6ec60cb36517248f3`
- Verified tree `944e73d0b41bd75fd9604f90ca5928d3ad22efb4`

The binary diff for all 22 edited files, the list of 13 additions and the
committed contents of all 35 files matched the reviewed checkout. The local
template was excluded. The temporary clone was removed. The maintainer
authorized one local commit containing the implementation and archive.

## 6. Artifact locations

The design and planning artifacts are in this change directory. No design
files appeared under `docs/superpowers/specs/`.

## 7. Deferred manual checks

No plan step was deferred. A disposable PostgreSQL 17.6 instance used a
collector without `pg_monitor`. After a real `pg_stat_reset()`, enough
activity occurred for the counter to exceed its previous value. The
dashboard and standalone view suppressed only that database's affected
pair, retained a peer's activity and an idle database's zero, and recovered
on the next valid pair. The local template served ten panels with the
original aggregate lines intact. A separate run used the two tracked
examples. Neither run reported errors or exposed SQL in the logs.

The exercise used isolated data. A reset with no timely timestamp and a
reused database name remain documented limits of the available history.

## Overall decision

**PASS.** Proceed to the retrospective and archive. Include the synchronized
specifications and archived change in the approved local commit.
