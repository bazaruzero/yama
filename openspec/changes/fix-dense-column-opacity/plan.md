# Dense Column Opacity Implementation Plan

> **For agentic workers:** Use Superpowers TDD. Observe the browser pixel regression fail on the existing build, then pass on the new build.

**Goal** Keep the interior color of dense columns solid when a panel sets `transparency: 100`.

**Spec** `openspec/changes/fix-dense-column-opacity/specs/web-dashboard/spec.md` and `design.md` in the same change.

## 1. Pixel regression

- [x] Use the existing loopback fixture with `we.CPU`, `we.IO` and `we.Lock` and the same series colors as the intent. Use five-second observations of 1, 1 and 8. In `internal/web/server/testdata/dense_column_opacity.cjs`, compare screenshot pixels in the interior of the Lock band, on and beside the grid, with `#F72107` on three-hour raw and six-hour averaged plots. Note baseline color failure.
- [x] Add visual checks for a real gap, a zero stretch, a single observed mark and an absent Lock stretch. Verify tooltip values at representative locations. Cover named single and adjacent columns and dynamic stacks with the same fixture.

## 2. Shared browser paint

- [x] Add a scoped column layer in `internal/web/chart/columns.go`, `internal/web/chart/stacked_svg.go`, `internal/web/server/assets/zoom.js` and `stacked.js`. Use SVG full alpha for covered pixels in the shared layer. Expose the panel's existing percentage as the value of `data-plot-opacity` in `dashboard.tmpl`.
- [x] In `internal/web/server/assets/column-paint.js`, project each column's geometry through the screen transform and device pixel ratio. For explicit 100% opacity, filter consecutive columns that have a mark narrower than one device pixel or a neighbor less than two device pixels away. Keep resize and device-scale updates paint-only. Hook it into `app.js` and serve the embedded asset. Rerun the screenshot regressions, including mixed spacing.
- [x] Verify sparse gaps after zoom and resize, threshold/crosshair overlays, and unchanged sample and interval inspection. Use the existing opacity and zoom checks in addition to the new regression.

## 3. Close the test cycle

- [x] Update the graph opacity documentation and example. Run lint, test and build with Go and the browser suite with Chromium. Review the local main diff and capture the red and green evidence for verification.
