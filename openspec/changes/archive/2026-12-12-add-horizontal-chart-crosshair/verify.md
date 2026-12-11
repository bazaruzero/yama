# Verification Report

**Change** `add-horizontal-chart-crosshair`

**Verified on** 2026-12-12

## 1. Structural Validation

`openspec validate --all --strict --json` passed for the active change and all six main specifications.

## 2. Task Completion

OpenSpec Apply reported `all_done` with four of four tasks complete. Closeout passed `make lint`, `GOFLAGS=-count=1 make test` and `make build`. The freshly built Windows executable matched the operator's review build byte for byte. A focused Chrome run on that executable passed all 13 checks. The four affected browser suites passed 138 checks during Apply.

## 3. Delta Spec Sync State

The canonical `web-dashboard` requirement **Chart presentation and inspection** matches the delta, including the new paragraph and four scenarios. The comparison confirmed that every earlier paragraph and scenario and the surrounding spec text were preserved. All six main specs passed strict validation after synchronization.

## 4. Design and Specification Coherence

| Behavior | Evidence |
| --- | --- |
| Pointer height, plot edges and shared stroke | `reuse_samples_on_zoom.cjs` moves the pointer within one hit region and checks screen height, both edges and matching paint while the sample time and readings stay fixed. |
| Interval midpoint and gaps | `reuse_samples_on_zoom.cjs` checks the vertical guide at the occupied interval midpoint and dismissal of both guides in an empty interval. |
| Standalone geometry through redraws | `chart_tab.cjs` checks transformed plot geometry after stationary-pointer resize, refresh, and both local and fetched zoom. |
| Thresholds, drag and scrollable tooltips | `graph_thresholds.cjs` checks hover and drag on line and column charts. Both guides clear on entering a scrollable tooltip outside the plot while the reading remains available through wheel scrolling and panel replacement. Keyboard and touch threshold cases pass. |
| Reading retention and source invalidation | `dynamic_history.cjs` checks a scrollable shared tooltip. `source_history.cjs` checks that a source conflict invalidates held refresh and zoom. |

## 5. Implementation Signal

The hashes of all 16 reviewed files matched the accepted Apply snapshot at `91f0756`. The task review, scoped re-review and final change review passed. The operator authorized a single local commit with the implementation and archive after testing the result.

## 6. Front-Door Routing Check

The brainstorm, design and plan reside in the change directory. The intent and mockup used for operator review reside outside the repository.

## 7. Manual Acceptance

The operator accepted the implementation on 2026-12-12. The plan has all checks complete.

## Overall Decision

- [x] ⚠️ PASS WITH WARNINGS. The broader Apply browser run recorded one failure in `dense_column_opacity.cjs` at `Default shows the grid`. The same failure reproduced on the baseline and the accepted Windows build.
