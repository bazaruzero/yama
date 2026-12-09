## 1. Choose chart detail and calculate means

- [x] 1.1 Add table-driven budget and interval cases in `internal/web/chart/resolution_test.go` and exercise all six rendering forms in `adaptive_render_test.go`. Cover equality, one above each limit, shared and disjoint timestamps, visibility, and the three-hour and six-hour fixtures. Verify the new expectations fail on the present reducer.
- [x] 1.2 Implement the common raw-or-interval decision and sparse interval accumulators in `internal/web/chart/resolution.go`. Verify the 3,000-position and 48,000-value caps, independent per-series means, zeros, gaps, exact bounds, counter levels, unequal sample counts and doubling a populated grid with `go test ./internal/web/chart`.

## 2. Render the selected detail in the web UI

- [x] 2.1 Extend `internal/web/chart/chart_test.go`, `metric_stack_test.go` and `stacked_test.go` in the same package with dense lines, single/adjacent/stacked columns and dynamic area/columns. Verify that tests distinguish raw inspection from interval means, missing categories from zero, and plotted scale from raw legend statistics.
- [x] 2.2 Use the common decision in `internal/web/chart/chart.go`, `columns.go`, `metric_stack.go`, `stacked.go` and `stacked_svg.go`. Carry interval bounds into marks and accessible inspection. Verify threshold geometry, identity, gaps, stack validation and dynamic order against the renderer tests.

## 3. Fetch complete dynamic history through existing endpoints

- [x] 3.1 Add cases in `internal/web/server/dynamic_panel_test.go` for a verified size refusal, split boundaries, unequal counts across chunks, a 513-category union, atomic failure, source conflict, timeout and cancellation. Verify the one-request and busy paths as controls.
- [x] 3.2 In `internal/web/server/dynamic_panel.go` fold verified sequential subranges into the same panel result using the existing `internal/web/agent/dynamic.go` client. Verify a split history renders the same chart and raw statistics as the equivalent full input and releases admission on every exit.

## 4. Inspect, zoom and restore the range

- [x] 4.1 Add coverage and interaction cases in `internal/web/chart/zoom_test.go`, `internal/web/server/zoom_test.go` and the browser fixtures under `internal/web/server/testdata/`. Verify equal limits, stale/mismatched metadata, incomplete samples, dense-to-dense-to-raw zoom, visibility changes, Reset and paused polling.
- [x] 4.2 Update `internal/web/chart/zoom.go`, the stacked coverage encoder in `internal/web/chart/stacked.go`, `internal/web/server/server.go` and `internal/web/server/assets/{zoom,stacked,app}.js`. Enforce the same panel budgets when producing, accepting and redrawing raw coverage. Verify interval tooltips and raw fetch/local behavior in dashboard and standalone browser tests.

## 5. Document and verify the new budgets

- [x] 5.1 Update the chart-density and zoom sections of `README.md` and relevant description comments in `configs/graphs.yaml.example`. Verify the examples count actual readings, explain interval inspection and match both threefold drawing limits.
- [x] 5.2 Run `make lint`, `make test`, `make build`, the named/dynamic browser regressions and strict OpenSpec validation. Compare maximum raw output and a dense seven-day window for payload bytes, inspection targets, render time and allocations. Record the results with the Apply verification evidence.
