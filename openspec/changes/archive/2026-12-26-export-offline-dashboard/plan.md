# Offline dashboard implementation plan

> **For agentic workers** Use superpowers:subagent-driven-development. Keep all changes in the existing main checkout, unstaged. No commits or archive during apply.

**Goal** A DBA can share one interactive agent report with a colleague offline.

**Architecture** Capture typed, verified panel histories once. Reuse Go rendering in a browser module built by Make. Use an isolated range form and local interactions in a single HTML attachment.

**Tech Stack** Go 1.27.1, standard WebAssembly support, existing HTML templates, JavaScript, Playwright.

**Spec** [Dashboard](specs/web-dashboard/spec.md), [guides](specs/project-documentation/spec.md), [design](design.md), [tasks](tasks.md).

## Global Constraints

- Apply on main at 1976d41. Controller sets VERSION once to 0.37.0 and runs make check-version before the first task.
- English only. Preserve existing agent APIs, diagnostics rules and limits. No new modules, external assets, server report files or secret fields.
- Keep existing configuration and self-monitoring unchanged. No warning or confirmation. All categories, series and tables are in scope.
- Each task ends with independent specification and quality review. The only commit point is after maintainer review, verify, retrospective and archive.

## Review Focus

- A hidden member or a dense mean can hide the winner of a shorter interval.
- A host change or source conflict during a later history page must invalidate the result.
- A table observation may predate the range. Preserve ties and repeated values.
- The selected zoom may have nanosecond boundaries or a repeated local hour.
- Captions and records can contain markup. File opening must never trigger network activity.

---

### Task 1: Chart capture and replay

**Files** Create `internal/web/server/report_chart.go`, `internal/web/server/report_chart_test.go` and focused helpers/tests in `internal/web/chart`. Share existing rendering and acquisition helpers in `internal/web/server` where needed.

**Interfaces** Produce `(*Server).captureChart(ctx context.Context, g config.Graph, from, to time.Time, sourceID, hostID string) (*reportChart, error)` and `(*Server).replayChart(ctx context.Context, data *reportChart, view panelView, q url.Values) panelView`. The caller sets view.from, view.to, Graph and metadata. The JSON round-tripped data carries chart inputs only. No client in replay. Use `agent.ErrDynamicRange` for excess volume.

- [x] Add TestReportChart fixtures for ordinary, dense, hidden, OS and dynamic charts. Assert `got.Chart == live.Chart` for matching fixed windows, including a reset, a new ranked winner, status/omission cutoffs and thresholds. Check lookback, totals and filters do not expose excluded history.
- [x] Run `go test ./internal/web/... -run ReportChart` and see the missing behavior.
- [x] Implement capture of bounded original inputs, reset and typed auxiliary histories. Retain only eligible identities for rankings, per-pair aggregate results for totals and in-range computed changes for lookbacks. Keep source-scoped colors. Use existing chart algorithms and host-aware retrieval. Replay a clipped selection without mutations or requests.
- [x] Run the focused tests, then `go test ./internal/web/...`. Expect pass.

### Task 2: Table snapshots and history

**Files** Create `internal/web/server/report_table.go` and `internal/web/server/report_table_test.go`. Reuse validated reads from `internal/web/agent`.

**Interfaces** Produce `(*Server).captureTable(ctx context.Context, g config.Graph, from, to time.Time, sourceID, hostID string) (*reportTable, error)`, `(*Server).replayTable(data *reportTable, view panelView) panelView` and `(*reportTable).history(metric string, from, to time.Time, page int) ([]byte, error)`. Return the existing history JSON shape with a local next-page token.

- [x] Add TestReportTable for opening state, tied readings, empty records, changed headers, disabled OS and failure on a later page. Assert `len(page.Records) == 25`, exact endpoints and no original cursors.
- [x] Run `go test ./internal/web/server -run ReportTable` and see failure.
- [x] Implement bounded, verified capture of scalar, record and OS histories. Check endpoints, ordering, cursor progress and admission. Reuse existing formatting and row templates on replay.
- [x] Rerun focused tests and `go test ./internal/web/...`. Expect pass.

### Task 3: Attachment and embedded reader

**Files** Add `internal/web/server/report.go`, `report_test.go`, `templates/report.tmpl`, `cmd/yama-report/main_js.go` and asset build rules in `Makefile`. Modify server registration in `internal/web/server/server.go`, `.gitignore` and `THIRD_PARTY_NOTICES.md`.

**Interfaces** Use tasks 1 and 2. POST `/export` below the agent prefix accepts bounded JSON `{from,to,source,host_id,query,open,legends}` (strings plus two name arrays). Return one attachment. In the local reader expose synchronous `window.yamaReportPanel(name,from,to,query)` for escaped panel-body HTML and `window.yamaReportHistory(panel,metric,from,to,page)` for verified page JSON. Call `window.startYamaReport(state)` when ready. State includes from, to, query, open, legends and generatedAt. Reuse dashboard panel and history markup without live request targets.

- [x] Add TestReportExport covering invalid selectors, wrong source, oversized requests, cancellation, hidden panels, restricted routes and escaped data. Assert `w.Code == 200` only for a complete attachment.
- [x] Run `go test ./internal/web/server -run ReportExport` and confirm failure.
- [x] Implement bounded collection, safe preference filtering, compression, static reader packaging and render callbacks. Reject out-of-range access. Preserve live asset behavior. Generate the module and matching runtime with Go during make build and keep generated files untracked and out of the module itself.
- [x] Check `make build`, focused tests, `go test ./internal/web/...` and module inventories. Expect pass.

### Task 4: Browser workflow and guides

**Files** Update `internal/web/server/templates/dashboard.tmpl`, `templates/report.tmpl`, `assets/app.js`, `assets/app.css`, `assets/table.js`, `assets.go` in the same package. Add `internal/web/server/testdata/offline_report.cjs`. Update `README.md`, `docs/charts.md`, `docs/development.md` and examples where useful.

**Interfaces** Use the task 3 endpoint and callbacks. Reuse Custom validation, dashboard interactions and table drawer. Keep live request and navigation code out of offline execution.

- [x] Add browser tests for zoom, rolling and exact custom drafts, validation, independent edits and no warning. After download shut down fixtures, open from disk offline and assert `assert.deepEqual(networkRequests, [])` across zoom, nested zoom, reset, hidden series, compact axes, details, table histories, focus and reload.
- [x] Run `node --test internal/web/server/testdata/offline_report.cjs` against a rebuilt binary and observe the missing workflow.
- [x] Implement the form, download, isolated report actions, error states and guide. Use safe text and the existing layout. Test table-only operation and the saved range limits.
- [x] Rebuild, rerun the browser fixture and web tests. Expect pass.

### Task 5: Refine the export action and report summary

**Files** Update `internal/web/server/templates/dashboard.tmpl`, `templates/report.tmpl`, `assets/app.css`, `reader/start.js`, `testdata/graph_categories.cjs` and `testdata/offline_report.cjs` in the server package. Align `docs/dashboard.md`, `docs/charts.md` and `README.md` where needed.

- [x] Extend the browser tests for the download icon, sibling and Tab order (including an absent category toggle), a compact summary outside the header, exact times, zoom, Reset and mobile widths. Observe the failures with `node --test internal/web/server/testdata/offline_report.cjs` and the relevant graph_categories.cjs tests.
- [x] Use the shared icon styling and a down arrow into a tray. Preserve the Export HTML tooltip and accessible name, dialog and page scope. Show Exported, Saved and Viewing in a responsive three-column summary with aligned labels, subtle rules and a stacked narrow layout. Keep date and time readable, full UTC precision on hover and accessible local values. Avoid repeated same-day dates, retain distinct subsecond bounds and handle offset changes. Keep the timezone and independent range form.
- [x] Rebuild and run both affected browser suites. Check documentation against the revised UI. No version or commit changes.

### Task 6: Identify the report and move the download action first

**Files** Update the server's `templates/dashboard.tmpl`, `templates/report.tmpl`, `assets/export.js`, `report.go`, `report_html.go`, `report_test.go`, `testdata/graph_categories.cjs` and `testdata/offline_report.cjs`. Allow a named test agent in `testdata/web_fixture.cjs`. Reuse live formatting in `source_context.go` and browser helpers in `assets/app.js` as needed. Align `docs/dashboard.md`, `docs/charts.md` and related guidance.

- [x] Extend the browser and Go tests for icon order and focus, a verified and escaped source label, exclusions, actual suggested download names, edited times, timezone changes across bounds and UTC attachment names. Confirm the old implementation fails.
- [x] Put Export HTML first, then the category toggle if present, then Refresh. Keep the existing editor. In the report header show the agent ID and verified PostgreSQL host, port and database as on the live dashboard. Keep other endpoints, selectors and credentials out.
- [x] Name the browser download from the configured agent ID and submitted local bounds. Use the exact format `yama-agent-example-01122026T1100MSK-02122026T1600MSK.html` for the example period. Handle UTC, Moscow, DST and a filename-safe numeric offset fallback. Use UTC for direct HTTP attachment names, with no new request fields. Preserve exact instants in the HTML. Keep names safe for the filesystem.
- [x] Rerun targeted browser and Go checks and align the guides, including the new database disclosure and file naming. Review both binaries for logging impact.

### Handoff

- [x] Run make build, make check-version, make lint, make test, go test -race ./internal/web/..., documented browser checks, strict OpenSpec and whitespace checks. Review the full diff including new files. Report evidence and limitations. Stop for maintainer verification before archival or commit.
- [x] After maintainer feedback, repeat the build, version, lint, tests, relevant browser, review, strict OpenSpec and whitespace checks. Refresh the offline example and stop again for review.
- [x] After report identification changes, repeat those checks including an actual named download, refresh the sample and stop for maintainer review.
