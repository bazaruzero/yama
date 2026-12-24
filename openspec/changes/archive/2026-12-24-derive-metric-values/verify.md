# Verification Report

**Change** `derive-metric-values`

**Verified at** 2026-12-24 11:27 UTC

**Verifier** Codex, using the Superpowers bridge with maintainer authorization for local completion.

## 1. Structural validation

- [x] `openspec validate --all --json` returned valid results for every item.
  Strict validation and the superpowers-bridge schema check passed.
- [x] With the proposal active, `make check-version` confirmed the minor
  change from 0.23.0 to 0.24.0.

## 2. Task completion

- [x] All 7 tasks and 4 plan steps are complete.
- [x] The build, lint, Go test and scoped race checks passed.
- [x] Independent implementation and whole-change reviews completed.
  Task review identified three presentation issues. The final review
  also caught two rounding errors in the arithmetic. Focused regressions
  and independent re-reviews covered the corrections.

## 3. Delta spec sync state

Compared with the published specifications before archive.

| Capability | State | Scope |
| --- | --- | --- |
| ui-config | Needs sync | 1 added, 2 revised. Validate typed calculations, units and precision. |
| web-dashboard | Needs sync | 3 added, 3 revised. Derive aligned values from original verified observations. |
| project-documentation | Needs sync | 1 added, 0 revised. Explain the formulas, bounds, unit and migration rules. |

## 4. Design and specification checks

- Strict graph checks enforce one compatible input shape, equal ratio
  units, a bounded duration and explicit decimal presentation settings.
- Aligned pairs use both endpoints, member identity and reset evidence.
  The weight test uses nine hits in ten accesses and one in ninety.
  Partial totals are derived from surviving input pairs.
- Signed lookbacks include actual baseline times, tolerate only the
  configured staleness and preserve missing history as gaps. Conversion
  follows the arithmetic and presentation rounding never feeds another
  calculation.
- `TestDerivedScalarPages`, `TestDerivedRatioFailureRecovery` and
  `TestDerivedRatioDense` cover paging, failure, recovery and reduction.
  `TestDerivedGaugeLookback` and `TestDerivedGaugeContinuity` verify the
  signed calculation. `TestDerivedBytes` and `TestDerivedPrecisionAfterArithmetic`
  check the unit, threshold, inspection and rounding contract.
- All 28 selected Chrome tests passed with the integrated dashboard.
  The four typed examples verified hover values and units, the selected
  bounds and request counts on zoom, refresh, Reset and standalone.
- After the first review fixes, 32 Chrome cases checked the corrected
  presentation. A separate 23-case run included member identity handling.
  The gauge and counter error paths retain controls without chart values.
- Calculation-to-display cases check 29 of 200 transactions at zero
  decimal places and a three-unit decrease over 384 seconds at two places
  per hour. The expected displays are 15 percent and -28.13 per hour.
- The final arithmetic correction passed all 15 selected derived and
  legacy rate checks in the rebuilt browser setup.

No new collection or agent API diagnostics. The web dashboard uses its
existing history and family operations, configured identifiers and safe
causes. Local range limits do not imply an agent outage. The isolated
fixture checked both binaries for unexpected diagnostics.

No unresolved design drift blocks archival.

## 5. Implementation evidence

The [isolated commit procedure](../../../../docs/development.md#isolated-commit-evidence)
verified one commit and 7 checked tasks in a clean disposable local
clone. Its merge base with origin/main matched the starting revision.
The complete diff and contents of all 50 files including 20 additions
matched the reviewed checkout. The private template was excluded.
The clone was removed. The approved local commit includes the archive.

- Disposable range `600160364ffe76df3625e7ade01dd562018c231f..b99c958893b3a856103ea931a8fb17562f1c5681`
- Reviewed tree `5d27e4e6a9606260f9a314a86c7a874e0f668299`

## 6. Artifact locations

All design artifacts stayed in this change. No design files appeared under
`docs/superpowers/specs/`.

## 7. Deferred manual checks

No plan step was deferred. One isolated PostgreSQL 17.6 collector with a non-administrative
role and a single read-only connection exercised the working template.
Controlled inputs produced a 2 percent rollback ratio and a 10 percent
combined cache hit ratio. Later zero denominators gave no percentage.
The gauge fell by 1 GB and the byte counter rose at about 1 MB per
second. A disk-backed sort exercised the database-level temporary I/O
counter. Dashboard and standalone results agreed.

## Overall decision

**PASS.** Proceed to the retrospective and archive.
