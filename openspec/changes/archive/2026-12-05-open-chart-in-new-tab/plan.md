# Open Chart in New Tab Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development with TDD, one fresh implementer, independent task review and whole-change review. Do not make intermediate commits; the user reviews apply before authorizing the single final commit.

**Goal:** Open and share one larger chart with its current view state, independently of the dashboard tab.

**Architecture:** Reuse dashboard assembly for either all configured graphs or one selected graph. A query-addressed focused handler returns the shared page or panel fragment. Native links project the current supported URL state, with updates alongside existing history writes.

**Tech Stack:** Go 1.27, net/http, html/template, embedded JavaScript/CSS/SVG, development-only Node/Playwright.

**Spec:** `specs/web-dashboard/spec.md` and `design.md` in this change directory.

## Global Constraints

- Work stays on `ui-enhancements-p2` in the existing requested checkout; base is `6a380601ec2f9a7b4611e1bbd7d95a5c16a44050`.
- No intermediate commit, main-spec sync, retrospective, archive, push or merge. Stop after verified apply for operator review; one final UI-04 commit requires later authorization.
- All code, comments, documentation and interface text are English.
- Scope is `yama-web`; no agent API, configuration, CLI, storage, runtime dependency, renderer replacement or unrelated allocation optimization.
- Reuse existing range precedence, fallback, exact timestamp strings, visible-series selection, cadence, zoom/Reset and history semantics.
- Link updates issue no requests and reflect applied state before activation or copying; drafts retain the applied range.
- The focused page and refresh query only the chosen panel's visible series. Both tabs own their own URL, controls and polling state; no opener access or client synchronization.
- Keep existing calendar and local-zoom behavior, focus restoration, source freshness and request-abort protections intact.

## Review Focus

1. Copying a link after a no-fetch local zoom or before JavaScript initialization must reproduce exact bounds and visible series.
2. Graph names containing spaces, Unicode, slash or dot segments must stay query-addressed on both full page and HTMX refresh; invalid identifiers must cause no agent queries.
3. History wrapping must preserve push versus replace and all existing parameters; changing cadence during a calendar draft updates only cadence in its link.
4. Opening/changing a real new tab must not mutate the original paused tab's controls, URL, chart selections or history, and the new window must have no opener.
5. Focused-page extraction must preserve error/no-data states, full-width/narrow layout, only-selected-series requests and the existing calendar/zoom regressions.

## Task 1: Deliver the focused chart page and current native links

**Maps to:** tasks 1.1–2.1. The controller owns task 2.2 and the final handoff.

**Files:**
- Create: `internal/web/server/chart_view.go` — query-addressed page/fragment handler and link-state projection.
- Create: `internal/web/server/chart_view_test.go` — table-driven HTTP, link and selected-agent-request tests.
- Create: `internal/web/server/testdata/chart_tab.cjs` — real-browser native-tab, copied-link, state and layout checks.
- Modify: `internal/web/server/server.go` — route, shared page assembly and view fields.
- Modify: `internal/web/server/templates/dashboard.tmpl` — title, focused grid and accessible native anchors.
- Modify: `internal/web/server/assets/app.css` — one-column focused layout and link styling using existing tokens.
- Modify: `internal/web/server/assets/app.js` — supported-query projection and history-triggered link updates.
- Modify: `internal/web/server/server_test.go` — stylesheet revision expectation if changed to `chart-tab-1`.
- Modify: `README.md` — direct-view controls and optional browser test command.

**Interfaces:**
- `func chartViewURL(name string, q url.Values) string` returns `/chart?...`. Set exactly one `panel` value to `name`. Copy raw repeated values for global `range`, `from`, `to`, `refresh`, and that panel's `range`, `from`, `to`, `series`, `zoomBack` keys; omit unrelated state. Do not parse timestamps or mutate `q`.
- `func (s *Server) handleChart(w http.ResponseWriter, r *http.Request)` accepts exactly one nonempty `panel`; return 400 for missing/empty/duplicate and 404 for unknown. No agent I/O on these errors. Normal GET renders one panel; `HX-Request: true` renders only its existing `panelbody.tmpl` fragment.
- Extract the current assembly into `renderDashboard(w http.ResponseWriter, r *http.Request, graphs []config.Graph, singleChart bool)`. `handleDashboard` supplies the original graph list and false; focused GET supplies the selected graph and true. Retain the existing concurrent fetch, time resolution, status, connectivity and rendering behavior.
- Add `panelView.ChartURL string` and `dashboardView.SingleChart bool`, `PageTitle string`. Root title remains `YAMA Dashboard`; focused title identifies the graph and YAMA. In focused mode override `PanelURL` with the query-addressed chart URL, avoiding graph-name path normalization during refresh.
- Template anchor: `.chart-open`, an icon-only new-tab symbol, `_blank`, `noopener`, and an accessible name identifying the graph and new tab. It is outside the swapped body and is initially server-rendered. Both root and focused panels can provide it. Task 2 applies the operator's final placement and presentation requirements.
- Private `writeViewHistory(url, replace = false)` preserves the existing null-state push and history-state replace behavior, then updates `.chart-open` addresses from current location and each panel identity. Use the same supported-key projection as Go. Replace only the existing history writes; keep their surrounding state/request logic unchanged. Initialize addresses as well. Helper-internal names may vary if the interface remains private and equivalent.

- [x] **Step 1: Add valid failing HTTP behavior tests.** `TestChartView` requests `/chart?panel=Queries&range=3h&p.Queries.range=15m&p.Queries.series=reads`; assert a full page with exactly Queries, only reads fetched, and a rolling 15m agent interval. Add inherited 3h and fixed bounds `2026-01-01T00:15:00.123456789Z` through `2026-01-01T00:20:00.987654321Z`, plus HX fragment variants, no-data/down states, selected palette identity and invalid identifier cases. Assert errors make no metric requests. Run `go test ./internal/web/server -run 'TestChartView' -count=1 -v`. Expected baseline RED: route/link behavior missing, not a syntax or fixture error.
- [x] **Step 2: Implement link projection and shared focused rendering.** Add `TestChartViewURL` for raw fractional/offset strings, repeated values, own override/series/zoomBack/cadence, excluded unrelated panels and unchanged input. Cover configured names `Database activity`, `db/queries?x`, `..` and Unicode through full GET and HX refresh. Implement the interfaces, template and CSS. Preserve root controls and agent requests, with the focused grid spanning one column at every breakpoint. Update the stylesheet revision if needed. Run focused tests through GREEN, then `make lint` and `go test ./internal/web/server`.
- [x] **Step 3: Prove live-link behavior fails before adding it.** Build the Windows executable and create a stable loopback agent fixture in `chart_tab.cjs`. From a paused dashboard, apply a different range or perform eligible local zoom, change series, and read the persistent anchor's address without clicking it. Assert the copied query already matches the current applied state. Observe the old static-link assertion fail. Implement only the history/link updates and rerun that case. No mutation observers, polling or click-only link generation.
- [x] **Step 4: Verify native opening and self-contained state.** Open the actual target link into a real browser page, assert one full-width panel, the expected selected-only agent bounds/series and `window.opener === null`. Reload and refresh fixed nanosecond bounds; copy the URL into an independent context without the source page. Exercise rolling override and inheritance. Change the new tab's panel range and visible series and verify the original paused tab's URL, selections, history and chart bounds remain unchanged. Check native link behavior with JavaScript disabled, encoded names, invalid URL fallback and server errors. Reproduce missing cases before correcting them; reuse existing rendering rather than adding new controls.
- [x] **Step 5: Cover every link update and layout.** Verify main/panel presets, fixed Apply, local and fetched zoom, Reset, legend choices, explicit cadence and Custom period's automatic Off. Unapplied field edits retain the linked applied range. A copied link must retain own zoomBack, cadence and exact timestamp strings and omit unrelated panel overrides. Check desktop and 320-pixel widths without horizontal overflow and verify that page/fragment requests remain query-addressed for punctuation names. Use request observers before actions and fresh absence windows. Register popup/new-page observers before native activation.
- [x] **Step 6: Document, verify and self-review.** Update README with the link, preserved state and independent controls. Run `make lint`, `make test`, `make build`, Windows cross-build, `node --test internal/web/server/testdata/chart_tab.cjs`, and both existing calendar and local-zoom suites once on the final source. Run OpenSpec validation and Git whitespace checks for tracked and new files, including end-of-file blank lines. Record exact RED/GREEN commands/results, all changed files and concerns in this plan's `task-1-report.md`. Mark tasks 1.1–2.1 and these steps only when evidence passes. No commit.

## Task 2: Apply operator feedback to controls and focused chart layout

**Maps to:** tasks 1.4 and refreshed 2.1. The operator explicitly requested these changes on 2026-12-05 with a screenshot of oversized axes and a legend below the viewport. Task 1 and its identity fix have completed independent reviews; do not redo that implementation.

**Files:**
- Create: `internal/web/server/assets/chart-layout.js` — focused SVG geometry and text layout, with no data parser or renderer.
- Modify: `internal/web/server/assets.go` — include the adapter in the explicit embedded-asset list and same-origin route.
- Modify: `internal/web/server/templates/dashboard.tmpl` — focused-page class, the icon-only native link grouped after Reset, and embedded adapter script before app initialization.
- Modify: `internal/web/server/assets/app.css` — matched icon button styling, focused viewport flex layout, readable unscaled axes and accessible overflow on very short views.
- Modify: `internal/web/server/assets/app.js` — adapter setup/refresh, plot-matrix pointer conversion and selection placement; preserve all existing URL, snapshot, request and identity rules.
- Modify: `internal/web/server/server_test.go` — asset delivery/order and stylesheet revision `chart-tab-2` assertions where needed.
- Modify: `internal/web/server/testdata/chart_tab.cjs` — real-browser regression coverage for the requested presentation and resized interactions.
- Modify: `README.md` — identify the new-tab icon after Reset and responsive standalone behavior.

**Interfaces and decisions:**
- Add `window.YamaChartLayout.surface(chart)` returning the original-coordinate plot group when reflowed, otherwise the original SVG. The app uses this element's screen CTM for pointer conversion and appends the zoom-selection rectangle to that same surface. Original plot bounds, hit data, timestamps and paths remain authoritative; do not reconstruct samples or parse path data.
- Add `window.YamaChartLayout.refresh(root)` to prepare/reflow `svg.chart` elements under `root` in focused mode only. Preserve definitions and text outside the transformed plot group. Record original text coordinates once; compute new axis-label positions independently of the plot transform. SVG canvas units correspond to its measured CSS pixels, labels use 13px screen text, and strokes keep `non-scaling-stroke`. Thin overlapping time labels in narrow layouts without dropping endpoint meaning. Dashboard chart geometry is unchanged.
- Add `window.YamaChartLayout.observe(onResize)` to observe the persistent focused `.panel-body`. The app callback cancels any drag whose coordinates are invalidated, refreshes layout and restores hover. The observer must not retain replaced SVGs. Initial localization and `restorePanelView` also call refresh, covering fetched fragments and local zoom. Helper-internal names may vary if these private interfaces remain equivalent.
- Use an inline outward-arrow/new-tab SVG, hidden from accessibility APIs; keep a descriptive English link name and tooltip. The native anchor is styled like Reset and grouped directly after it so the two controls stay together when wrapping. Reset's existing visibility rule remains unchanged.
- Fit the focused header, controls, complete chart and visible legend at 1280x720, 1366x768 and 1920x900. Keep ordinary 320x800 layouts usable without horizontal overflow. Allow natural page scrolling when a very short viewport or expanded controls leave insufficient room for a readable minimum plot; never force fit by hiding overflow or controls.
- Resizing performs no fetch, sample decimation, URL/history change or selection change. Reflow works for dense server SVGs with incomplete local snapshots as well as eligible local redraws. Keep original tooltip values, precise zoom bounds and request cancellation.

- [x] **Step 1: Pin the requested control in a failing browser check.** With a fixed range and Reset visible, assert `.chart-open` has no visible text, has one recognizable hidden SVG icon plus an accessible name/tooltip, matches Reset's height/chrome, and lies immediately to its right on one row. Confirm the old visible link fails before implementation. Implement the icon/group/CSS and rerun the focused case through GREEN; retain native keyboard/new-tab and copied-link assertions.
- [x] **Step 2: Reproduce stretched labels and viewport overflow.** Add browser checks at 1280x720, 1366x768 and 1920x900 for full panel/legend bounds within the page, no vertical/horizontal page scroll, a chart that uses the remaining area, and stable 13px on-screen axis text. Compare wide and smaller viewports using text screen bounds/CTM, not just CSS font-size (which already reports 13px in the broken implementation). Observe intended RED on the current uniformly scaled SVG.
- [x] **Step 3: Implement the focused layout adapter.** Implement the private interfaces and scoped flex styles. Use a transformed plot group and separately positioned axis/coverage labels with a measured pixel canvas. Do not change `internal/web/chart` or `assets/zoom.js`; no requests on layout, no second renderer, no retained old SVGs, no overflow clipping. Add the asset and version expectations and verify the focused layout checks through GREEN.
- [x] **Step 4: Verify coordinates and redraw lifecycles.** In a focused page with nanosecond bounds, resize and inspect a real sample through the actual hit target; assert tooltip value/time and crosshair alignment against its screen position. Drag within the resized plot and verify selected instants, a local zoom's zero requests and exact state, then Reset and a fetched refresh. Repeat reflow after local and fetched SVG replacement, including a dense response without reusable arrays. Verify a resize during a held drag cancels it without applying mismatched bounds. Retain fixed precision, series, link and source-tab state; resizing itself changes none of them.
- [x] **Step 5: Verify adaptive content.** Check 320x800 without horizontal overflow, long numeric axis values like the screenshot, date-time ticks and wrapped multi-series legends. Open/close the calendar on a desktop viewport and confirm controls, plot, labels and legend remain accessible and layout follows available space. On a very short viewport verify natural scrolling rather than hidden content. Confirm dashboard chart viewBox/presentation stays unchanged, with only the new icon control applied there. Independent-review follow-up additionally requires tiny fractional values and very large values: reserve at least 96 CSS pixels of plot at 320px, abbreviating display-only numeric ticks when necessary while retaining distinct readable labels and exact sample/tooltip/summary values. Cover both direct narrow navigation and desktop/narrow/desktop reflow, including a successful drag.
- [x] **Step 6: Document and verify the final source.** Update README and task checkboxes. Run relevant server asset/template Go tests, `make lint`, `make test` if their Go tests changed, native and Windows embedded builds, then the full chart-tab, calendar and zoom browser suites once. Preserve all genuine RED/GREEN logs and any integration failures. Check JS syntax, OpenSpec structural validation and whitespace including the new adapter. Write `task-2-report.md` with commands, results, source scope and concerns. No commit; the controller owns task review, final integration review, verify and operator handoff.

Self-review: each of the three operator requests maps to Steps 1–3; pointer and lifecycle risk maps to Step 4; responsive edge cases map to Step 5; deployment and regression coverage map to Step 6. The layout adapter is presentation-only and preserves the existing renderer contract.

## Controller completion and environment

After task and whole-change reviews pass, resolve material findings with regression tests and scoped re-review, write `verify.md`, complete task 2.2 and return the result for operator review. Preserve ignored evidence until the final authorized commit. Do not begin UI-05 before UI-04 is committed.

Use Go 1.27.1 and make in Debian WSL from `/mnt/c/Users/admin/Documents/ChatGPT/YAMA-DEV/yama`; native Go/make are absent. Native Node uses `PLAYWRIGHT_MODULE=C:/Users/admin/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright` and `CHROME_PATH=C:/Program Files/Google/Chrome/Application/chrome.exe`. Cross-build with `CGO_ENABLED=0 GOOS=windows go build -o bin/yama-web.exe ./cmd/yama-web`. WSL/Chromium require elevated tool execution. The local CLI is `../.tools/node_modules/.bin/openspec.cmd` with `DO_NOT_TRACK=1`.

The approved design and explicit full pipeline authorize apply without another planning-only pause. The named checkout replaces worktree creation; source snapshots replace intermediate commits. Baseline lint and the 9 tested Go packages passed before implementation. Self-review checked spec coverage, exact interfaces, single-task scope, and all five Review Focus cases.

Apply evidence: both implementation tasks and all twelve steps are complete. Independent task reviews, whole-change/integration reviews and scoped fix reviews resolved the malformed-query, identifier, exact-name and narrow-axis findings, plus the README clarification. Final evidence includes 35 chart-tab checks, 30 calendar checks, 43 zoom checks, Go lint/nine tested packages, asset delivery, Linux/Windows builds, syntax, whitespace and seven valid OpenSpec items. The last axis fix changed only the adapter and its browser tests; the documentation closeout changed only README, so the unchanged Go/calendar/zoom evidence remains applicable. The final sample-data preview matches the tested executable and verifies complete desktop fit, narrow layout, source-tab isolation and zero resize requests. `verify.md` records coverage, evidence boundaries and the pending operator gate. No UI-04 commit, main-spec sync, retrospective or archive has been performed.
