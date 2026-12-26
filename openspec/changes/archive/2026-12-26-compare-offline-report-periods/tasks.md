## 1. Comparison evidence and replay

- [x] 1.1 Add failing request, capture, failure and independent replay tests under `internal/web/server/report_compare_test.go`. Run the Report tests.
- [x] 1.2 Implement strict optional bounds, trimming, naming and bounded capture in `internal/web/server/report.go`. Preserve verified preferences across both periods.
- [x] 1.3 Validate and replay comparisons and histories through `internal/web/server/report_reader.go` and `cmd/yama-report/main_js.go`. Check Go tests and build the reader.

## 2. Matched value scales

- [x] 2.1 Test shared ticks, orientation, units, stacks, empty inputs and automatic scaling in `internal/web/chart` and `internal/web/server`.
- [x] 2.2 Implement scale measurement and paired replay in `internal/web/chart`, `internal/web/server/report_chart.go` and the report reader. Verify Go tests and area smoothing in `internal/web/server/assets/stacked.js`.

## 3. Select periods

- [x] 3.1 Add failing export dialog checks in `internal/web/server/testdata` for switching, validation, exact bounds, cancellation and filenames.
- [x] 3.2 Implement both modes in `internal/web/server/templates/dashboard.tmpl`, `internal/web/server/assets/export.js` and shared period controls and styles. Rerun browser checks.

## 4. Investigate the paired report

- [x] 4.1 Add failing offline browser checks under `internal/web/server/testdata` for aligned pairs, zoom from either period, filtered series and independent table history.
- [x] 4.2 Implement the comparison layout, selection, focus, summary and history in `internal/web/server/reader`, `internal/web/server/templates/report.tmpl` and shared assets. Run single and paired offline checks.
- [x] 4.3 Add failing comparison cursor and legend checks for multiple panels, gaps, zero, stacking, filtering, resize and exit in `internal/web/server/testdata`.
- [x] 4.4 Implement linked inspection and the shared reading legend in `internal/web/server/reader` and `internal/web/server/assets`. Check browser behavior with both services stopped.

## 5. Operator guidance and acceptance

- [x] 5.1 Verify the version policy test fails at 0.37.0, update `VERSION` once to 0.38.0 and run `make check-version` before the full suite.
- [x] 5.2 Update `README.md`, relevant guides under `docs/` and `configs/graphs.yaml.example`. Verify examples, compatibility, privacy, display behavior and commands.
- [x] 5.3 Run `make build`, `make check-version`, `make lint`, `make test`, web race tests, affected browser checks, OpenSpec validation and whitespace checks. Obtain independent reviews and leave the change active for the maintainer.

## 6. Maintainer feedback on chart placement

- [x] 6.1 Add failing browser assertions for side-by-side comparison plots in the report and expanded view.
- [x] 6.2 Place A left of B in one full-width row, preserve the shared legend and interactions, and update the operator guide.
- [x] 6.3 Recheck offline downloads, linked inspection, zoom, narrow widths and the unchanged single and table layouts. Complete independent review and return to the maintainer.

## 7. Maintainer feedback on linked inspection

- [x] 7.1 Reproduce the missing horizontal guide, solid vertical guide and one-sided detail in browser tests.
- [x] 7.2 Match live dashed crosshairs across the report and show both periods' precise evidence for the selected series in the legend footer. Update the guide.
- [x] 7.3 Check cursor movement, paired evidence, missing data, exit, resizing and the live and offline regressions. Complete independent review and return to the maintainer.

## 8. Remove the redundant point details after review

- [x] 8.1 Reproduce the statistics control being replaced by duplicate details on hover.
- [x] 8.2 Remove the separate detail line from Task 7 and update the guide. Preserve the grid, statistics and synchronized crosshairs.
- [x] 8.3 Check a downloaded report, run project checks, obtain independent review and return to the maintainer.
