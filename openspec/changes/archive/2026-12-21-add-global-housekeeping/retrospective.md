# Retrospective for add-global-housekeeping

## 0. Evidence

- On 2026-12-21 the working checkout stayed on `main` at `41feac6`.
  `git log --oneline 41feac6..HEAD` was empty before archival. The
  [verification copy](verify.md#5-implementation-signal) contained one
  temporary commit. Its chain was `41feac6 → 1915adb` for the reviewed
  implementation. The maintainer requested one local commit including
  the completed archive.
- The approved diff before the two closing reports and spec sync added
  9,651 lines and removed 657 across 130 files, including 47 Go test
  files. The 80 tracked files accounted for 2,016 additions and all
  deletions. The 50 new files supplied the remaining 7,635 lines.
- [Tasks](tasks.md) records 29 of 29 items. The [plan](plan.md) records
  25 of 25 steps across nine tasks. The elapsed window from the first
  implementation briefs to verification was about 2 hours 23 minutes.
  Active time was not tracked separately. The dashboard feedback alone
  used three implementation assignments and three independent scope
  reviews followed by a full integration review.
- [Verification](verify.md) records ten valid OpenSpec items before
  archive, both builds, the version check, lint, Go and race suites,
  Windows storage tests, Chrome checks and a temporary Linux agent.
  No dependency changed. Post-release defects cannot yet be assessed.

## 1. Wins

- The final pressure trial in [measurements.md](measurements.md) sampled
  1,016,676,352 bytes at peak and 968,056,832 bytes at the end for a
  decimal 1 GB budget. Retiring closed segments allowed reclamation
  without a per-point sweep.
- `TestSparseComparisonsSkipUnrelatedSegments` showed at most two handle
  borrows before retirement and zero after preserving the predecessor.
  An earlier six-segment fixture needed 18 and 15 respectively.
- `TestHousekeepingSampleRetry` covers a failed write, a concurrent event
  and cancellation. The live smoke test matched a 24,576-byte reduction
  across the INFO event, status and the age history column.

## 2. Misses

- 🟡 The first retry path could stop at 980 for a 1,000-byte limit after
  an interrupted size removal. `TestHousekeepingResumeSizePressure` now
  checks the saved limit, fresh measurement, 95% target and stalled pass.
- 🟡 Independent review found a reader could still own historical files
  after a failed writer rollback. `TestSegmentFailedRollbackDrainsHistory`
  checks that ownership lasts until those readers finish.
- 📌 The browser run started before the new isolated-point marker was
  embedded. [Verification](verify.md) records the stale-binary failure
  and successful reruns. `TestDynamicPanelLineMode` also caught an
  unintended change in dynamic line markup. Both rendering paths now
  restrict the marker attribute to isolated named points.

## 3. Plan deviations

| Plan task | Adjustment | Evidence and reason |
| --- | --- | --- |
| 2–3 | Index series in sealed segments and preserve pressure across pending removal | The sparse comparison and pressure tests in sections 1 and 2 exposed extra work and incomplete retries. |
| 4 | Measure raw query allocations separately from storage traversal | The DBA deferred PostgreSQL rollups in [brainstorm.md](brainstorm.md). The endpoint and client measurements separate memory savings from read latency. |
| 5 | Add one INFO result per pass with actual removals | Maintainer feedback requested net bytes and the reason. `TestHousekeepingSummary` covers concurrent growth and missing measurements. |
| 6–9 | Add live state, four charts and two historical disk guides | The final review request extended the existing self endpoints. `self_monitoring.cjs` covers older agents, local zoom and interval inspection. |

## 4. Skill and workflow compliance

| Superpowers skill | Used | Evidence |
| --- | --- | --- |
| brainstorming | ✓ | [Design choices](brainstorm.md) |
| writing-plans | ✓ | [Implementation plan](plan.md) |
| using-git-worktrees | ✓ | Existing main checkout selected under the YAMA workspace rule |
| subagent-driven-development | ✓ | Scoped implementation and independent review assignments |
| test-driven-development | ✓ | Failing retry, storage, visibility and zoom cases preceded fixes |
| requesting-code-review | ✓ | Review findings in section 2 and [verification](verify.md) |
| verification-before-completion | ✓ | Fresh checks and isolated evidence in [verification](verify.md) |
| finishing-a-development-branch | ✓ | Local completion on main under explicit maintainer approval |

### Deliberately skipped skills

None. The repository and maintainer selected the existing checkout and
one local commit. The isolated evidence procedure preserves that history.

## 5. Surprises

- In the paired run the first read after reopening took 272.9 ms with
  segments and 22.6 ms on the flat store. Subsequent segmented reads
  averaged 25.8 ms. [Measurements](measurements.md) distinguish handle
  opening from storage with an empty OS cache.
- The numeric client allocated 32% fewer bytes per operation while decode
  time rose from 8.93 to 12.68 ms in the recorded benchmark. Latency and
  allocation need separate checks.

## 6. Promote candidates for future work

- [ ] 🟡 **Exercise interrupted deletion across a policy change.** → **Promote to** project guidance.
  > **Why** A delayed unlink can resume against a different target after restart.
  >
  > **How to apply** For retirement changes, vary the saved limit, hold a reader and simulate a retry with no measurable progress.

- [ ] 📌 **Keep the browser suite and its embedded assets at the same revision.** → **Promote to** the development guide.
  > **Why** A running test batch can pick up a newer assertion while using an older executable.
  >
  > **How to apply** Rebuild the test binary after an asset edit and rerun the affected browser files against that build.
