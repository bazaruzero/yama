# Offline period comparison implementation plan

> **For agentic workers:** Use superpowers:subagent-driven-development for each task. Track the steps here and in [tasks.md](tasks.md).

**Goal:** Investigate two equally long periods of one PostgreSQL source in one offline HTML report.

**Architecture:** Capture A and B separately under one budget. Reuse the Go renderer with pair-wide units and axes, then coordinate selection and inspection in the offline reader.

**Tech Stack:** Go 1.27.1, WebAssembly, embedded HTML/CSS and JavaScript, Playwright with Chromium.

**Spec:** [Design](design.md), [dashboard](specs/web-dashboard/spec.md), [guides](specs/project-documentation/spec.md).

## Global Constraints

- Work on the existing main checkout. Each task checkpoint stays unstaged. One local commit only after maintainer review, verification and archive.
- Keep the existing 64 KiB request, 64 MiB data, 96 MiB HTML and one-minute capture limits for the complete request. Pin source and applicable OS host. No added logging or dependencies.
- Use English throughout. Run the named failing tests before implementation, repeat each red/green cycle for each new behavior and get independent specification and quality review per task.
- Build the matching reader with `make report` before Go export checks and rebuild the dashboard before browser tests. Use `YAMA_WEB_BINARY`, `PLAYWRIGHT_MODULE` and `CHROME_PATH` when running tests on another host.

## Review Focus

- Missing or duplicate comparison fields must never silently select a single period.
- Overlapping histories and unequal fractional bounds must preserve independent evidence.
- A spike in B, sampled thresholds or smoothed areas must not put plots on different scales.
- A stale cursor, a missing dynamic member or a zero must not create an incorrect difference.
- Closed groups, repeated local hours, narrow screens and hostile labels must keep working offline.

### Task 1. Capture and replay bounded comparisons

**Files** `internal/web/server/report.go`, `report_reader.go`, `report_compare_test.go` in that package and `cmd/yama-report/main_js.go`.

**Interfaces** Keep `Panel` and `History`. Use `reportState.Compare *reportPeriod` with JSON `compare: {from,to}`. Expose `(*ReportReader).PanelPair(name, from, to, query string) (string, string)` using A coordinates. In comparison mode `yamaReportPanel` returns an array of both bodies. The history callback accepts a sixth argument identifying B and B-local bounds.

- [x] Extend the HTTP fixture with `TestReportComparison` cases. Assert `w.Code == 400` for invalid optional selectors and `w.Header().Get("Content-Disposition") == ""` on B failure. Run `go test ./internal/web/server -run ReportComparison` and observe failures.
- [x] Accept strict `compare_from` and `compare_to` together. Normalize both windows to the shorter duration before reads. Derive the filename from both effective ranges joined with `-vs-`. Reserve room for the extension, timezone suffixes and browser suffix.
- [x] Test unequal A/B and fractional clipping, one-sided family keys, independent overlapping history, incomplete payloads, source failure and shared limits. Capture one graph at a time and replay using offsets from A. Assert `len(a) > 0 && len(b) > 0` only for paired in-range selections.
- [x] Run `make report && go test ./internal/web/server -run Report`. Check the wasm bridge and request compatibility, then review the diff.

### Task 2. Match scales for both selected intervals

**Files** `internal/web/chart/{chart,axes,stacked_svg,derived_format}.go`, new scale code and tests in that package, `internal/web/server/{report_reader,report_chart,os_metrics}.go`, scale tests and `internal/web/server/assets/stacked.js`.

**Interfaces** Use PanelPair from task 1. Pass an optional shared scale through `chart.Options` for paired local renders. Single and live renders retain the zero value.

- [x] Add failing `TestReportPairScale` table cases. For each pair compare `ticks(a) == ticks(b)`, plot gutters and units. Cover lines, columns, both stacks, dynamic series, zero, hidden series, OS, automatic bytes and durations, signed extrema and thresholds. Run `go test ./internal/web/... -run PairScale`.
- [x] Measure peaks and bounds with the existing selection calculations. Apply common units and axis inputs to both plots while preserving their independent readings. Keep ordinary single renders intact.
- [x] Verify smoothed stack projections use the common scale through resize. Run `go test ./internal/web/chart ./internal/web/server` and the affected smoothing checks. Review the diff.

### Task 3. Edit and download one or two periods

**Files** `internal/web/server/templates/dashboard.tmpl`, `internal/web/server/assets/{app.js,export.js,app.css}`, browser fixtures under `internal/web/server/testdata/`.

**Interfaces** Preserve the single editor field IDs. Compare periods adds a second draft using the task 1 selectors. Reuse epoch nanoseconds and local occurrence handling.

- [x] Add failing browser cases for default mode, previous B, independent edits, repeated hours, invalid B, switch back, busy cancel, exact filenames and responsive layout. Run `node --test internal/web/server/testdata/offline_report.cjs` against the prior build.
- [x] Match the approved editor with two mode controls, Start, End, Duration and A/B labels. Exclude explanatory copy and line symbols. Submit only active fields. For the example verify `assert.equal(endB, "10:00:00")` in the effective result.
- [x] Rebuild, run the export, category and date picker tests and review the diff.

### Task 4. Navigate and inspect the paired file

**Files** `internal/web/server/reader/start.js`, offline assets in `internal/web/server/reader/`, `internal/web/server/report_html.go`, `internal/web/server/templates/report.tmpl`, `internal/web/server/assets/{app.js,app.css,table.js}`, `internal/web/server/testdata/` browser checks.

**Interfaces** Consume task 1 state and paired HTML, task 2 scale and task 3 downloads. Use one graph name per panel and explicit period identities for the two local sections.

- [x] Capture an actual paired file with independent histories. Add failing checks for two local axes per graph, `assert.equal(charts.length, 2)`, drag from B, edit A, Reset, category reopen, compact view, focus and history from B. Exercise overlapping timestamps and hostile strings.
- [x] Render A then B with their own timestamps, diagnostics and table cutoffs, a shared selection and controls. Redraw open pairs on zoom, derive the other bounds with exact elapsed offsets and load closed panels on demand. Rerun the offline checks.
- [x] Add failing global cursor and reading assertions. At +35 minutes require 11:35 and 09:35 for the example. Compare guide fractions across unequal panel widths. Check missing data, measured zero, A minus B, stack totals, resize, visibility and exit.
- [x] Implement inspection by elapsed fraction, map hits to stable keys and update one comparison legend per pair. Keep single-period interaction unchanged. Run paired and single offline checks with services stopped and verify zero external requests. Review the diff.

### Task 5. Document and verify

**Files** `VERSION`, `README.md`, `docs/{charts,dashboard,development}.md`, `configs/graphs.yaml.example`, this change.

**Interfaces** Maintain the existing dashboard entry point. No new settings.

- [x] Confirm `make check-version` reports the expected minor mismatch. Set `VERSION` to `0.38.0` once and rerun successfully before the full suite.
- [x] Document both modes, actual saved bounds, limitations, information disclosure, synchronized investigation and browser commands. Check examples against the tested controls.
- [x] Require passing `make build`, `make check-version`, `make lint`, `make test`, `go test -race ./internal/web/...`, relevant browser suites, `openspec schema validate superpowers-bridge`, `openspec validate --all --strict` and whitespace checks for tracked and new files.
- [x] Complete independent task and full diff review, address findings and pause after apply. Post-approval verification, retrospective, archive and the one commit remain separate from this checkpoint.

### Task 6. Place the comparison plots side by side

**Files** `internal/web/server/assets/app.css`, `internal/web/server/testdata/offline_report.cjs`, `docs/charts.md` and only if necessary `internal/web/server/assets/app.js` or `internal/web/server/reader/compare.js`.

**Interfaces** Retain the same period identities, controls and export format. Scope layout rules to comparison charts. Leave tables, the export editor, single reports and live dashboards unchanged.

- [x] In the offline browser test require equal-width plots, A on the left and B on the right, with matching vertical positions in both normal and expanded views. Cover resize and a narrow display. Run against the current binary and observe failure.
- [x] Give each comparison chart a full row and its two plots equal columns. Keep the common legend below, aligned headings and a usable plot on narrow screens. Preserve all chart types, synchronized cursor, drag from either side, filters and per-period statistics. Update the guide.
- [x] Rebuild and test the real download in Chrome, including narrow and expanded views, offline navigation and the standalone smoothing regression. Check the project, review the feedback diff independently and stop after apply.

### Task 7. Synchronize dashed crosshairs and show both detailed readings

**Files** `internal/web/server/assets/app.js`, `internal/web/server/assets/app.css`, `internal/web/server/reader/compare.js`, `internal/web/server/testdata/offline_report.cjs`, `docs/charts.md`.

**Interfaces** Pass the pointer's plot coordinates to comparison inspection. Use the live guide style and the existing indexed observations. No change to the live chart's behavior, single reports, table layout or stored data. Preserve the existing comparison grid, markers, zoom, thresholds, series controls and statistics.

- [x] Add browser regressions for both dashed lines, including Y movement within one time window, and A/B footer detail when pointing at either side. Include distinct high-precision numbers and times and a member missing in one period. Run `node --test --test-name-pattern='paired' internal/web/server/testdata/offline_report.cjs` or focused subsets on the pre-feedback build and confirm both failures.
- [x] Use the live crosshair style for both guides in every displayed plot, including empty plots. Map the vertical guide by elapsed fraction and horizontal guide by relative pointer height within each plot. For the hovered panel's footer, resolve a stable series key and use it for A then B, showing both precise values even for ordinary integers, units, local times or intervals and each sample's own aggregation, partial and smoothing evidence. Show a dash for missing data. Keep both readable without covering other content, also at narrow widths. Clear on exit and redraw. Rebuild and rerun targeted tests. Update the guide.
- [x] Check an actual downloaded report offline with movement in A and B, cross-category sync, zoom, resize and exit. Run relevant offline and live browser tests, project checks and independent review. Stop after apply.

### Task 8. Remove duplicate point details from comparison reports

**Files** `internal/web/server/reader/compare.js`, `internal/web/server/assets/app.css`, `internal/web/server/assets/app.js`, `internal/web/server/testdata/offline_report.cjs`, `docs/charts.md`.

**Scope** The maintainer superseded only the footer part of Task 7. Keep both dashed guides synchronized, all comparison grid values and existing cell titles, markers, thresholds, series controls, statistics, zoom and the side-by-side layout. No new tooltip or alternative detail line.

- [x] Update browser coverage for A and B at desktop and narrow widths. Verify Series statistics stays visible during inspection and that no extra point text appears. Run the focused test against the previous build and see it fail.
- [x] Remove the footer markup, formatting, state and CSS. Clean up obsolete references. Keep tests for precise values, intervals, partial coverage, smoothing, missing series and zeros on the grid or its existing cells. Update the guide. Rebuild and run `node --test --test-name-pattern='paired' internal/web/server/testdata/offline_report.cjs`.
- [x] Verify an offline download, both sides, movement, zoom, resize and clearing. Run project checks, review the diff independently and hand off after apply.
