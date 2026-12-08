# Multi metric stacked columns implementation plan

**Goal** Render a single stacked column per observation timestamp for the configured wait event group.

**Architecture** Classify graphs by their full metric list. Adapt named points to the existing stack frames. Carry the mode in the zoom payload and use shared SVG and browser geometry.

## 1. Server and renderer

- [x] Add a failing server test using a named multi graph with original colors, an explicit zero, and a missing reading. Check aligned segment widths and cumulative drawing coordinates. Verify that an independent column panel keeps its layout.
- [x] Test named stacks with dense time ranges, a negative reading, and a non-finite total. Apply the rule in `internal/web/config/config.go`. Build stack frames in `internal/web/chart/metric_stack.go` and render them from `internal/web/server/server.go`.
- [x] Run the chart, config, and server tests. Verify the modified Go and browser data types agree on `stackColumns`.

## 2. Browser and operator test

- [x] Add a browser regression for scale, per-reading hover, and retained stack order through local zoom and refresh. Verify the browser regression fails before building the new local renderer.
- [x] Reuse stacked bar drawing from `internal/web/server/assets/stacked.js` in the named zoom path and refresh the embedded asset URLs. Verify browser-local coverage and fetched zoom.
- [x] Update the README and examples, run the full checks, and deploy the reviewed frontend binary to Debian WSL. Verify the live panel. Leave both OpenSpec changes active and uncommitted for operator review.

## 3. Zero-valued columns

- [x] Reproduce visible zero shapes in the Go and browser stack tests for named and dynamic columns.
- [x] Skip zero shapes in both renderers and keep their inspection targets. Verify idle and mixed columns through redraw and refresh, then check the live panel in Debian WSL.
