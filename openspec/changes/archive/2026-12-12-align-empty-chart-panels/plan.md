# Empty Chart Alignment Implementation Plan

> For agentic workers, use Superpowers subagent-driven development task by task.

**Goal:** Keep neighboring collapsed panels visually aligned across real data, empty ranges, loading and errors. Let an expanded legend increase only its own card height.

**Architecture:** Reuse the existing chart coordinates for a separate inert frame. Keep the status in HTML with the normal legend after the frame. Integrate this presentation with both server fragments and local chart redraws. Preserve the native states recognized by existing tests.

**Tech Stack:** Go 1.27, HTML templates, SVG, CSS, JavaScript, htmx, Node and Playwright with Chrome.

**Spec:** [Dashboard](specs/web-dashboard/spec.md) and [design](design.md).

## Global Constraints

- Use English in the repository, the existing main checkout, no staging, commits, archive or branch operations during Apply. Each task ends with a reviewed working diff. Pause for operator acceptance before closeout.
- Preserve normal chart rendering, zoom data, clocks, sources, status, category requests, native links and cache behavior. Do not add dependencies or change the agent, configuration or storage.
- Use an inert `svg.empty-chart` in `.empty-plot` alongside the existing `.state.nodata`, `.state.error` or `.state.loading` and applicable recovery action. Keep a real plotted surface identifiable by `svg.chart`. Time ticks use `.label-x[data-time]` and gridlines use `.grid`. Retain normal legend entries outside the frame and no dummy toggle for an unknown family.
- Use Debian WSL for Go. Cross-build with `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o ../.tools/align-empty-chart-panels/yama-web.exe ./cmd/yama-web`. Run `node ../.tools/align-empty-chart-panels/browser.cjs empty_chart_panels` from the repository root for the new Chrome tests.

## Review Focus

- Exact fixed bounds, inherited and overridden periods, long-range date labels and local zoom.
- Named single and multi-series, missing rate pairs, true zeros, empty families and filtered-out keys.
- Canceled or failed requests, no fabricated statistics or freshness and no extra reads.
- Loading, recovery, long titles and responsive wrapping around the two-column breakpoint.
- Independent legend growth, local and fetched parity, standalone sizing and native navigation.

---

### Task 1: Server presentation and named series

**Files:** `internal/web/chart/{axes,chart,metric_stack}.go` as needed, `internal/web/server/{server,source_context,dynamic_panel}.go`, `templates/panelbody.tmpl` under the server package and relevant Go tests.

**Interfaces:** Produce the empty frame defined above from the effective bounds of each response. The browser task owns CSS, JS and asset revisions. Keep empty view state separate from chart content.

- [x] Add failing chart and server tests for the new frame and named legend with no usable samples. Cover rolling and precise fixed times, a real zero, rate, multi-series, family messages, failures and standalone. Run `go test ./internal/web/chart ./internal/web/server -run "Empty|NoData"` to confirm the missing behavior.
- [x] Reuse time-axis generation for the grid without numeric Y labels or interactive marks. Return the named legend even for a single successful empty series. Preserve colors, display names, hidden choices and rate units for valid readings. Verify `go test ./internal/web/chart`.
- [x] Render the frame and existing status together for server results without plotted data, including standalone discovery errors. Preserve selected bounds, existing timestamp and snapshot rules, messages, conditional controls and script-free access. Check no history on dashboard entry.
- [x] Run `go test ./internal/web/server`, `make test` and cross-build for the browser baseline. Inspect the diff and document the frame contract and red/green results.

### Task 2: Browser state transitions and alignment

**Files:** `internal/web/server/testdata/empty_chart_panels.cjs`, `internal/web/server/assets/{app.css,app.js,chart-layout.js,zoom.js,stacked.js}` as needed, `internal/web/server/templates/dashboard.tmpl` and associated asset delivery tests.

**Interfaces:** Build on the server frame. Reuse browser tick and time formatting for first load, failed transport and empty local redraws. Retain the existing labels, zoom snapshots, recovery actions and category lifecycle.

- [x] Add failing real-browser checks using existing agent fixtures and an intercepted slow response. Compare bounding boxes of both cards, plots, X ticks and disclosures while closed within one CSS pixel. Check independent opening and closing, wrapping headers, two-column resize, phone width and standalone fit. Run the new suite to confirm failures.
- [x] Cover successful empty series and missing statistics, measured zero, empty and filtered dynamic families, rate, local empty zoom, Reset, rolling and fixed ranges, unavailable status and recovery. Confirm no fake readings, inactive buttons or new traffic.
- [x] Integrate time grids with local redraw and initial loading paths. Preserve server messages, distinct loading and error classes, source checks, timestamps and real series. Localize time labels and reflow standalone frames. Update affected embedded URLs and their regression checks.
- [x] Match regular plot proportions and center the message on the grid. Keep the closed legend space consistent without a fake control. Balance wrapped header heights in each wide row. Keep expanded tables independent and single-column layout natural. Cross-build and run the new suite and `make test`.

### Task 3: Operator guidance and regression coverage

**Files:** `README.md` and affected pre-existing `internal/web/server/testdata/*.cjs` cases if necessary.

**Interfaces:** Preserve tests for existing controls, series selection, errors and cache behavior. Reuse the Windows executable from Task 2. The controller checks desktop and narrow captures, OpenSpec status and handoff.

- [x] Run all browser suites via `node ../.tools/align-empty-chart-panels/browser.cjs` and correct only obsolete assertions about the changed presentation. Keep detection of real plotted charts, independent legends, dynamic recovery, zoom, standalone navigation and source transitions.
- [x] Update dashboard instructions for missing observations, independent legend height and the difference between unavailable readings and zero. Run `make lint test build` and `openspec validate --all --strict`.
- [x] Confirm desktop and phone dashboard and standalone appearances, all suites, reviewed changes and completed Apply tasks. Leave the checkout for operator testing.
