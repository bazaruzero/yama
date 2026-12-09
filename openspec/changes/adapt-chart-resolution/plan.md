# Adaptive time-series rendering implementation plan

> For agentic workers, use the project's Superpowers TDD workflow during Apply. The operator selected the existing `main` checkout for this change.

**Goal** — Every configured chart draws original measurements while they fit. Dense charts draw per-series interval means and recover original samples on zoom.

**Architecture** — The Go web frontend selects one resolution per panel, prepares raw frames or interval means, and renders the configured SVG. Browser assets inspect that representation and reuse only complete, verified raw coverage. Existing source-bound agent reads supply the data.

**Tech stack** — Go, embedded SVG/HTML and JavaScript, existing htmx and development-only browser tests.

**Spec** — [Dashboard requirements](specs/web-dashboard/spec.md), [design decisions](design.md) and [tracked tasks](tasks.md).

## Global constraints

- Maximum 3,000 distinct time positions and 48,000 observed values per panel. Both raw maxima are inclusive. Count only in-window visible readings. Preserve the dynamic snapshot times needed to show gaps.
- Common intervals anchored at the selected start, nanosecond-precise bounds and an inclusive final end. Sample means use each series' own observations and include explicit zeros.
- Keep source proof, browser-origin-only requests, the existing dynamic admission/timeout and embedded assets. Existing graph definitions and the installed agent support both resolutions.

## Review focus

- Disjoint sample times, exact-limit equality and a value-only overrun must select the same mode on Go and browser paths (tasks 1 and 4).
- An empty interval, a measured zero and partially observed peers must remain distinguishable in geometry, inspection and raw zoom (tasks 1, 2 and 4).
- Merging sparse intervals or verified subranges must preserve counts, finite means, original range statistics and endpoint ownership (tasks 1 and 3).
- Raw dynamic snapshots have per-response identity limits. A merged interval can contain more categories than one raw snapshot. Verify both the plot and cache eligibility (tasks 2–4).
- A timeout or source switch after a successful child fetch must discard staged data, release the admission slot and keep the correct source on-screen (tasks 3 and 4).

## Task 1. Determine the resolution and calculate interval means

**Files** — Add `internal/web/chart/resolution.go` and `internal/web/chart/resolution_test.go`. Use the numeric handling in `internal/web/chart/chart.go` as the reference for finite sample means.

- [x] Write `TestPlotResolutionLimits` with 3,000 times × 16 values, one extra value on an existing timestamp, a single series at 3,001 times, two series at disjoint 1,600 times, hidden values and the cases at 2,999 and 47,999. Add the three-hour ten-second alternating stack and six-hour five-second fixtures. Run `go test ./internal/web/chart -run 'TestPlotResolution|TestIntervalMean'` and observe the new behavior missing.
- [x] Add a shared panel accumulator for source frames in the inclusive window. Track raw timestamps and observed values through equality. When either overflows, fold buffered originals into sparse interval/series accumulators. For named input use the ordered series to form exact-time frames. For dynamic input feed snapshot frames as they arrive. Return a raw or interval plot result carrying the plotted values, exact sample times or interval bounds, and independent original range statistics. Keep named order and dynamic identity separate from accumulation.
- [x] In `TestIntervalMeans`, check CPU `[0,2,4] → 2`, IO `[missing,0,8] → 4`, negative named line values, counter levels, a zero-only bucket, an empty bucket and clipped edges. Three readings of 2 and one of 10 give a range mean of 4. A boundary sample goes to the following bucket. The final bound is counted once. Include fractional-second inputs, very large finite values, an uneven-count merge and a single interval with an unrepresentable number of visible identities.
- [x] Select the first `1, 2, 5 × 10^k`-second width fitting the position budget, then double only as needed to fit occupied series/interval pairs. Merge numeric accumulators with their counts. Run the targeted tests through GREEN, including the 2,160 ten-second intervals, and save the tested calculation as one change.

## Task 2. Draw raw or averaged marks in every existing chart

**Files** — `internal/web/chart/chart.go`, `columns.go`, `metric_stack.go`, `stacked.go`, `stacked_svg.go` and their existing chart tests.

- [x] Extend the density, decimation and stack tests in `chart_test.go`, `metric_stack_test.go` and `stacked_test.go`. Assert the old detailed raw SVG when both caps fit. For the over-limit fixtures assert a line vertex at each occupied interval midpoint or a bar/layer spanning the interval, with measured means. A gap breaks the corresponding run, has no observation hit, and zero remains inspectable. Cover all six chart forms, including 257 distinct categories observed across multiple raw snapshots in a dense dynamic interval.
- [x] Run `go test ./internal/web/chart` to see old extrema/shorter-range expectations fail. Replace those superseded assertions with explicit raw-versus-average examples. Keep tests for mixed dynamic types, negative stack samples, non-finite raw or displayed totals, dynamic ranking with UTF-8 ties, named order, thresholds, colors and transparency.
- [x] Route rendering through task 1's plot result. Feed original statistics to the legend. Fit the axis to drawn values or stacked totals and configured thresholds. Give interval hit regions and accessible labels explicit bounds and mean values. Keep means out of all raw timestamp fields and preserve gaps when adjacent occupied intervals are separated by empty ones.
- [x] Run `go test ./internal/web/chart` through GREEN. Check raw and averaged threshold placement, the original legend mean, and a narrow right-edge bucket before saving the rendering change.

## Task 3. Cover wide dynamic ranges using verified raw windows

**Files** — `internal/web/server/dynamic_panel.go` and `internal/web/server/dynamic_panel_test.go`. Reuse `Client.DynamicHistory` and its verified error classification in `internal/web/agent/dynamic.go`.

- [x] Add `TestDynamicPanelSplitHistory` with a fake agent returning a proven `422 dynamic_range_too_large` on the full range and valid children. Include an empty child, unequal counts, two neighboring nanosecond instants at the split, an inclusive end sample and 513 distinct categories across individually valid responses. Compare chart data and raw legend values to a direct renderer fixture. Assert the ordinary successful path makes one request. Run `go test ./internal/web/server -run TestDynamicPanel` and observe RED.
- [x] Hold the existing admission slot and parent context for the full operation. On that verified size error only, visit the two disjoint inclusive ranges oldest first. Fold each verified response into task 1's original full-window accumulator. Track latest snapshot, category identities, base-type changes and source evidence across children. Release each child buffer after use. Publish only upon complete success.
- [x] Add cases for a busy or malformed second response, a different verified source, mixed base types across children, timeout/cancellation during the second child, and a refusal at a single instant. Check that the exact failure reaches the existing panel or source-transition path, a later request can acquire the slot, and ordinary panels remain usable.
- [x] Run `go test ./internal/web/agent ./internal/web/server -run 'TestDynamic|TestSource'` through GREEN. Inspect the mock request sequence and bound ownership before saving.

## Task 4. Preserve detail across inspection, visibility and zoom

**Files** — `internal/web/chart/zoom.go`, `internal/web/chart/stacked.go`, `internal/web/server/server.go`, `internal/web/server/assets/{app,zoom,stacked}.js`, the Go zoom tests and `internal/web/server/testdata/{reuse_samples_on_zoom,dynamic_history,chart_tab}.cjs`.

- [x] Test named and dynamic cache encoding at both exact caps and one above. Cover individually small disjoint series with an over-budget union, an all-category cache larger than its visible plot and a stitched range with >512 identities. Reject a forged, stale or mismatched cache. Assert that interval inspection cannot establish raw coverage.
- [x] Add a browser case with five-second samples for a day on dashboard and standalone panels. Zoom to a still-dense six-hour window and inspect its finer ten-second means. Then select a fifteen-minute window with 180 originals and check their exact timestamps and values. Assert an exact-bounds fetch from interval-only coverage, zero fetches on a second zoom covered by complete raw samples, and Reset to the original fixed range. Exercise visibility switching either resolution, refresh Off and a stale response during drag. Check both Go and browser behavior at exactly 3,000 positions.
- [x] Run the targeted Go tests and browser checks to see the old hard-coded limits/inspection fail. Update encoders and validators together, including equality in the named stack JS renderer. Reject unsupported coverage safely and fetch the selected period. Keep interval labels and accessible text in sync with both browser-local endpoint offsets and the UTC fallback. Verify hidden series, thresholds and compact axes survive redraws.
- [x] Run `go test ./internal/web/chart ./internal/web/server`, `make build`, then `node --test internal/web/server/testdata/reuse_samples_on_zoom.cjs internal/web/server/testdata/dynamic_history.cjs internal/web/server/testdata/chart_tab.cjs` with the repo's browser fixture settings. Save after GREEN.

## Task 5. Check the operating limits and document the result

**Files** — `README.md`, `configs/graphs.yaml.example` and verification evidence for this change during Apply.

- [x] Document how to read a mean on a dense panel and zoom back to measured values. Replace the old density and local-zoom numbers, include the 3h/6h examples and update relevant graph-example comments.
- [x] Compare a 3,000 × 16 raw fixture, the same fixture with an additional observation and a seven-day five-second three-series history (120,960 times, 362,880 readings). Record SVG/coverage sizes, DOM or inspection target counts, allocations, render time and browser inspection/zoom behavior. Check that interval-only views carry no dense raw snapshot and stay within both plotted budgets. Record upstream bytes separately from the browser payload.
- [x] Run `make lint`, `make test`, `make build`, `openspec validate adapt-chart-resolution --strict` and the applicable browser regressions in the README (including source, threshold and opacity cases). Record test results and benchmark conditions in the Apply verification artifact.
