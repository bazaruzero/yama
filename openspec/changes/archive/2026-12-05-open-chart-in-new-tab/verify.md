# Verification Report

**Change:** `open-chart-in-new-tab` (UI-04)
**Verified at:** 2026-12-05, Europe/Moscow
**Phase:** Operator accepted UI-04 on 2026-12-05. Specification sync, retrospective and validated archive are complete; this record accompanies the single final commit.
**Verifier:** Controller, independent task reviewers, whole-change/integration reviewer and scoped fix reviewers.

## 1. Structural Validation

- [x] `openspec validate --all --json`: all 7 items passed, 0 failed.
- [x] The active UI-04 delta and all six main specifications validate. Existing long-requirement notices are informational.

The final JSON output is retained in the ignored plan workspace at `.superpowers/sdd/plan-open-chart-in-new-tab/apply-openspec-final.json`.

Closeout refreshed `make lint`, `make test` (all nine tested Go packages) and both native builds successfully. All eleven accepted source hashes still match the browser-tested implementation, so the recorded browser checks remain applicable without a duplicate run.

## 2. Task Completion

- [x] All 6 OpenSpec tasks and all 12 implementation-plan steps are complete.
- [x] `make lint`, `make test` (9 tested Go packages) and both Linux builds passed.
- [x] Focused Go tests verify chart routing, effective request bounds, selected-series-only requests, invalid identifiers, exact query projection, embedded assets and script order.
- [x] The Windows cross-build passed. The final chart-tab suite used that embedded executable.
- [x] Chart-tab browser checks: 35 passed, 0 failed, skipped or cancelled.
- [x] Calendar browser checks: 30 passed, 0 failed, skipped or cancelled.
- [x] Zoom browser checks: 43 passed, 0 failed, skipped or cancelled.
- [x] JavaScript syntax and whitespace checks cover tracked changes and every new file, including end-of-file blank lines.
- [x] Desktop and 320px sample previews were inspected. The tested binary and preview copy have matching SHA256 hashes.

Evidence is recorded in `task-1-report.md`, `task-2-report.md` and their named raw logs in the plan workspace. The final narrow-axis fix changed only `chart-layout.js` and `chart_tab.cjs`, so unchanged Go, calendar and dashboard-zoom results were reused. Both embedded builds and the full 35-check chart-tab suite ran after that fix. The subsequent README-only clarification changed no implementation or test bytes and required no suite rerun. `apply-final-source-hashes.json` captures all 11 final source/documentation paths.

## 3. Delta Specification Sync State

| Capability | State | Reason |
| --- | --- | --- |
| `web-dashboard` | Synced | The added Standalone chart view requirement was copied into the main specification after operator acceptance, preserving every previous requirement and Purpose. |

The main specification was intentionally left unchanged during apply and synchronized only after acceptance. The retrospective and validated archive accompany the final commit.

All eight artifacts are complete. The change was archived as `2026-12-05-open-chart-in-new-tab` with validation enabled. Automatic spec writing was skipped because the main specification had already been merged and checked explicitly. Post-archive validation passed all six remaining main specifications.

## 4. Design and Specification Coherence

| Contract | Verification |
| --- | --- |
| Self-contained native navigation and one selected chart | Go page/fragment tests and actual browser new-tab activation; null opener, only selected metrics, inherited/overridden rolling ranges, independent source tab and reload. |
| Exact fixed state and existing fallback | Fractional-second bounds, selected series, Reset context, raw repeated values, malformed-query fallback and cadence-only link updates. Exact configured names are recovered from the encoded server anchor, including a carriage return. |
| Icon after Reset | Browser checks verify no visible link text, matching button chrome, placement, accessible name/tooltip, keyboard activation and the copied native address. Reset and the icon wrap together. |
| Viewport fit and stable axes | Actual geometry checks cover 1280x720, 1366x768 and 1920x900, including the complete legend and no page scroll. Screen text is measured at 13px, rather than relying on CSS font-size alone. |
| Adapted plot and interaction coordinates | Hover values, exact timestamps, crosshair and selection alignment survive resize, local zoom, fetched/dense redraw, Reset and refresh. Resizing preserves paths, sample metadata, URL, history and selections and adds no metric request. Held drags are cancelled when their frame changes. |
| Responsive content | Tests cover 320px width, long decimal values, date-time endpoints, a wrapped 12-series legend, expanded calendars and accessible scrolling on very short views. |
| Usable numeric gutter | Tiny and large-value regressions cover direct narrow loads and resize round trips, at least 96px of plot, distinct compact ticks, exact accessibility-tree names and a real successful drag. Full captions return when space permits; sample values, hover and summaries remain unchanged. |
| Existing behavior | The Go and local-data renderers remain unchanged; the normal dashboard retains its original SVG geometry. Calendar, zoom, focus, request cancellation and source freshness regressions pass. |

The original task reviews and whole-change review resolved malformed query projection, malformed duplicate identifiers, cache representation and exact-name transport. The presentation task review resolved the long-axis gutter defect. The final integration review approved the result; its single README wording observation was corrected and passed scoped re-review. No material findings remain open. Reports are `task-1-fix-1-review.md`, `final-fix-review.md`, `task-2-fix-1-review.md`, `presentation-final-review.md` and `presentation-final-fix-review.md` in the plan workspace.

No unexplained design/specification drift remains. The operator's presentation feedback supersedes the initial visible link and uniform SVG proportions.

## 5. Implementation Signal and Operator Gate

**Branch:** `ui-enhancements-p2`
**Base:** `6a380601ec2f9a7b4611e1bbd7d95a5c16a44050` (completed UI-03)
**New UI-04 commits at verification:** 0; the single enclosing commit follows archive.

The user's explicit sequence replaces the schema's intermediate-commit and clean-worktree prechecks. Uncommitted source snapshots, complete review diffs including new files, raw results, reports and the matching preview provide the reviewable implementation. No push or merge is authorized. UI-05 has not started.

The isolated sample preview opens a 1790px chart from a 782px dashboard chart, keeps the complete page within a 900px viewport, leaves the source tab unchanged and reports no page errors or resize requests. Its executable hash and observed results are retained in `preview-start.txt` and `preview-apply-ready.txt`.

## 6. Artifact Routing

- [x] Brainstorm, proposal, design, delta, tasks, plan and verification are in this OpenSpec change.
- [x] No design or plan output leaked into `docs/superpowers/specs/` or `docs/superpowers/plans/`.
- [x] Scratch reports, probes, screenshots, generated configuration and preview executables are excluded from the source change.

The standalone `openspec-verify-change` skill is unavailable. The schema's explicit fallback was used to perform and record its numbered checks directly. Ignored evidence is retained through operator review because the single final commit is still pending.

## 7. Deferred Checks and Evidence Boundaries

No implementation-plan checks are marked deferred. Operator acceptance and finalization authorization have been received.

Browser interaction, geometry and accessibility evidence covers Chromium fixtures. Other browser engines, physical devices and the operator's exact live metrics/monitor settings have not been verified. Very short viewports or exceptionally tall legends may require natural scrolling; controls and content are not clipped to force a fit.

The adapter requires valid geometry from the existing renderers. Numeric tick strings of 63 or more characters can exceed their fixed source canvas before adaptation. Repairing that pre-existing renderer limitation is outside this change. The tiny/large regressions use valid original plot bounds and preserve a usable narrow plot. No broader extreme-value rendering guarantee is claimed.

Workflow decisions are recorded in the progress ledger: retain the named checkout and uncommitted reviews; proceed under the approved full pipeline and later explicit presentation feedback; preserve Go-compatible query treatment; adapt geometry without a second renderer; compact only display ticks when needed; and keep browser/live-data and original-renderer limits explicit.

## Overall Decision

- [ ] PASS without warnings.
- [x] PASS WITH WARNINGS — required checks and reviews pass; Chromium coverage and the unchanged source-renderer geometry limit remain explicit evidence boundaries.
- [ ] FAIL.

**Delivery:** The accepted implementation, synchronized main specification and complete archived workflow are delivered in exactly one UI-04 commit on `ui-enhancements-p2`. No push or merge is part of closeout. UI-05 begins only after this commit.
