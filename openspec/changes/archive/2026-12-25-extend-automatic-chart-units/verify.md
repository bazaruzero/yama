# Verification report for automatic units across PostgreSQL chart forms

Codex verified `extend-automatic-chart-units` on 2026-12-25 19:39 UTC under the
maintainer's instruction to complete and archive this change separately.

## 1. Structural validation

- [x] `openspec validate --all --json` returned `valid: true` for the
  active change and nine specifications. Strict validation passed.
  The superpowers-bridge schema is valid.
- [x] With the proposal active, `make check-version` confirmed the
  shared minor change from 0.34.0 to 0.35.0.

## 2. Task completion

- [x] All 7 tasks and 5 implementation steps are complete.
- [x] The reviewed checkout passed `make build`, `make lint` and
  `make test` with uncached Go tests. The web packages passed
  `go test -count=1 -p=1 -race ./internal/web/...`.
- [x] Independent task and whole-change reviews have no open findings.

## 3. Delta spec sync state

The requirement comparison before archival found the following updates.

| Capability | State | Scope |
| --- | --- | --- |
| ui-config | Needs sync | Permit the new shapes only with explicit automatic targets. |
| web-dashboard | Needs sync | Select and apply one visible scale across a comparison or a stack. |
| project-documentation | Needs sync | Describe the additional forms and checked examples. |

## 4. Design and specification checks

- The loader and the offline checker accept explicit automatic
  targets on single, adjacent and stacked columns, named comparisons,
  areas and line or stacked families. Other typed restrictions remain.
- The history tests verified selection, prefix labels, stable colors,
  source conflict, wrong types and partial failures. Incompatible
  selections could be corrected from the legend without showing a
  partial comparison.
- Independent panel checks covered 528 combinations of chart form,
  source unit, transformation and concurrent or separate peaks. Further
  cases covered a failed second input, sign handling, ranks, a member
  total and zero. Four dense panels with 4,001 snapshots each retained a
  brief original peak and promoted larger displayed interval sums.
- The full browser suite passed 526 cases in 30 files before the area
  gap correction. Afterward, 107 tests in ten relevant files passed.
  Independent Chrome checks also verified the measured and estimated
  readings, scale changes on selection, literal and sampled thresholds,
  dashboard refresh and standalone panels.
- Independent review and a browser reproduction caught false continuity
  between two changes without an eligible baseline in between. All four
  named and family tests now keep the isolated readings at 1 and 2 MB
  with a gap, with or without smoothing, at three viewport widths.
- The whole-change review identified fractional totals at a boundary
  and missing units in error legends. Compensated totals now select
  seconds for ten 0.1 s layers and KiB for ten 102.4 B layers. All
  16 fractional comparison cases passed. An invalid named area retains
  its precision and unit in the legend so an operator can isolate a
  series. Legacy stack arithmetic is unchanged.
- One race run logged a five-second request timeout in
  `TestZoomRefetchesDetailAndRefitsAxis` with 86,400 readings. No race
  report occurred. Three isolated runs passed in 2.88, 2.66 and 2.80
  seconds. The full web race suite passed without changing any timeout.
- Both configurations kept existing defaults. All 536 local links
  checked in the six edited guides resolved.

Both programs retain their existing configuration diagnostics. No new
log events, probes, source types or shutdown paths were added. Existing
history, timeout, source verification, incident and recovery rules apply.
The implementation and specifications agree.

## 5. Implementation evidence

The [isolated commit procedure](../../../../docs/development.md#isolated-commit-evidence)
reported one commit and 7 checked tasks in a clean disposable local clone.
Its merge base with origin/main matched the recorded start. The diff,
tree and complete contents of all 43 paths matched the working copy.
The disposable clone was removed. The working repository reserves its
single commit for the synchronized specifications and archived change.

- Isolated range `e91f33995946d5121933d2ec56d256ae307b8f96..5203ab8b0047c7ec6cbbd55df6de2b59c81f290b`
- Reviewed tree `6de45a52a7b519d5db05a1e1ff29f120dfb6cc9d`

## 6. Artifact locations

The brainstorm and design are in this change directory. No files were
found under `docs/superpowers/specs/*.md`.

## 7. Deferred manual checks

No plan task was deferred. Temporary PostgreSQL 13.22, 15.14, 17.6 and
18.0 clusters verified both sets of optional examples as a non-superuser.
The template has ten graphs and four jobs by default. Enabling both new
examples gives twelve graphs and five jobs. The compatible jobs passed
on each version. PostgreSQL 13 correctly skipped the unrelated versioned
setting. A running agent and dashboard on the PostgreSQL 18 fixture
displayed the checkpoint comparison and a nonzero temporary file
write stack in MiB/s after a local sort spilled to disk.

## Overall decision

- [x] PASS. Proceed to the retrospective and archive.
