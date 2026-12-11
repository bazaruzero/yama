# Dense Column Grid Test Implementation Plan

> Execute with Superpowers subagent-driven development and test-driven development.

**Goal** Measure visible grid paint reliably through dense columns and above them.

**Architecture** Read paired screenshots of the normal chart and the same chart with the sampled grid lines hidden. Select pixel rows from actual geometry and aggregate their color differences across the band.

**Contract** **Chart presentation and inspection** in `openspec/specs/web-dashboard/spec.md` and the [test design](design.md).

## Global Constraints

- Work on `main` at `359aa77` and include the archived change and test in one final commit.
- Limit executable edits to `internal/web/server/testdata/dense_column_opacity.cjs`. Use the existing Playwright fixture and embedded dashboard.

## Task 1. Measure grid paint and verify controls

- [x] Reproduce `Default shows the grid` on the current dashboard. Add a case that hides the grid in the browser and requires the shared exposed-grid check to fail. Observe the legacy check accept the hidden grid before correcting the helper.
- [x] Measure the inner and exposed grid lines over their device-pixel footprints in visible and hidden captures at the same coordinates. Use a grid line above the column plot for the exposed check. Preserve the existing color, gap and geometry assertions, with matched X positions in the adjacent-series and zoom checks.
- [x] Cover omitted opacity, `50`, `0` and `100` at DPR 1 and 2 in the ordinary layout and with the SVG shifted up by 0.25 CSS pixels. Check both grid contribution and column or background color as applicable. Run both affected browser suites on the existing Windows build.
- [x] Run the Makefile checks, strict OpenSpec validation and working diff checks.

Archive the verified change and create the single local commit.
