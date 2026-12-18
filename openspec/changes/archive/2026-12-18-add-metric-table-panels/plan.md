# Metric table panels implementation plan

> **For agentic workers:** Use superpowers:subagent-driven-development
> to implement this plan task by task. Steps use checkboxes for tracking.

**Goal:** Show the state of named metrics at a historical cutoff and let a DBA page through saved readings on demand.

**Architecture:** A Badger reverse read supplies one bounded agent page. The server-side dashboard client validates provenance and typed readings. Table fragments use the existing panel lifecycle and a separate drawer owns the frozen window.

**Tech Stack:** Go 1.27.1, net/http, Badger v4, yaml.v3, embedded HTML, CSS and JavaScript, htmx and Playwright fixtures.

**Spec:** [Design](design.md), [requirements](specs/), [tasks](tasks.md) and [approved decisions](brainstorm.md).

## Global Constraints

- Work in the existing main checkout from `6979d6ebdb04c3399eee5b0323fadd99185b6162`. Use English, no new dependencies and no changes to collection, stored formats or existing JSON.
- Follow red, green and refactor for each behavior. Run gofmt on touched Go files. Each task ends at an unstaged review checkpoint with independent spec and quality review. The maintainer reserves the single commit for approved finalization.
- Keep browser requests on the dashboard origin. Use exact UTC RFC3339Nano for transport, original names for lookups, 25 records per page, 32 MiB maximum encoded history and the existing 30-second agent history deadline. Retain request cancellation and existing client timeouts.
- The controller updates VERSION to 0.7.0 once before the first task and runs `make check-version`. Mark the coarse checks as evidence arrives. Use isolated fixtures and leave shared processes and data alone.

## Review Focus

- A type switch at the page boundary must not lose either kind of reading.
- A legacy agent's plain 404 must not look like confirmed absence.
- A label, name or value containing markup must remain text in every view and stay out of unsafe logs.
- A response from a closed or invalidated drawer must not affect the next metric.
- A table between two plots must not pair unrelated headers, grow with a legend or reset a user's scroll.

## Task 1. Bounded agent history

Files: create `internal/store/history.go`, `internal/api/history.go` and adjacent `history_test.go` files. Extend `internal/api/api.go` and reuse `internal/store/latest.go`, `internal/api/dynamic.go` and `internal/api/text.go` as needed. See metric-storage and metric-api deltas.

- [x] Add table cases for the read contract. With an opening reading, 26 later samples and a conflicting other source, assert `len(page.Records) == 25`, page 2 length 1, opening and closing times, descending order and no duplicates. Split a text/number tie at position 25. Exercise empty strings, equal successive values, sparse and out-of-domain bounds and cancellation.
- [x] Run `go test ./internal/store -run History` and observe the new test fail. Implement `(*ScopedStore).ScalarHistory` in a single read transaction with context, exact name, endpoints and optional typed cursor. Resolve endpoints via latestPoint. Seek both prefixes backwards from the cursor or end, merge by time then item version, stop at the start and after one lookahead. Bound retained bytes even for a page of huge strings. Re-run to green.
- [x] Test `GET /api/v1/metrics/{name}/history?from=...&to=...&source=...&cursor=...` in `internal/api/history_test.go`. Check `at_start`, `at_end`, `records`, `next`, 400/405/408/409/422/500, precision and safe errors. Verify red with `go test ./internal/api -run History`.
- [x] Add `(*Server).handleMetricHistory(http.ResponseWriter, *http.Request)`. Strictly parse the request and validate the source. Encode a URL-safe continuation containing the last emitted timestamp and kind. Use latest-shaped points, [] for empty records, null for missing endpoints, empty next at exhaustion. Discard incomplete results. Test both old and new routes with `go test ./internal/store ./internal/api ./cmd/yama`. Review the isolated diff.

## Task 2. Dashboard configuration and server

Files: `internal/web/config/config.go`, `internal/web/agent/table.go`, `internal/web/server/server.go`, `internal/web/server/table.go`, `internal/web/server/templates/{dashboard,panelbody,table}.tmpl` and package-local table tests. See ui-config and web-dashboard deltas.

- [x] In `internal/web/config/table_test.go` test the default, explicit chart, ordered mixed strings/objects, table-only display names and bad types, null, duplicate and conflicting fields. Verify red with `go test ./internal/web/config -run Table`. Add `Graph.Table bool` and `Graph.MetricLabels map[string]string`, strict per-node handling and file/field errors. Preserve original IDs. Rerun to green.
- [x] Test latest and history client reads with httptest in `internal/web/agent/table_test.go`. Assert `timestamp <= to`, typed numeric zero and empty string, JSON shape, sorted bounds, matching headers, valid missing vs legacy 404, conflicts, truncated and malformed pages. Verify red with `go test ./internal/web/agent -run 'Table|Latest|History'`.
- [x] Add `(*Client).SourceLatest(ctx, sourceID, name, to)` and `SourceHistory(ctx, sourceID, name, from, to, cursor)` preserving original names and precision. Use escaped paths, source verification, safe typed failures and bounded reads. Re-run the package.
- [x] Test a table fragment and `GET /table-history?panel=...&metric=...&source=...&from=...&to=...&cursor=...` under the dashboard prefix. Assert no history on overview load, identical cutoffs, conflict cancellation, no calls for unconfigured inputs, labels and values escaped, safe diagnostic behavior and no false freshness. Verify red with `go test ./internal/web/server -run Table`.
- [x] Route tables before chart rendering. Bind the shared bounds, observe latest/history independently, validate membership and return verified page JSON with the source header. Render the table in normal and focused views with `data-table` on the outer panel, `data-from` and `data-to` on the returned wrapper and a keyboard trigger per original metric. Keep time elements and labels identifiable for Task 3. Verify `go test ./internal/web/... ./cmd/yama-web` and review.

## Task 3. Browser layout and interaction

Files: `internal/web/server/testdata/metric_table.cjs`, `internal/web/server/assets/{app.css,app.js,table.js}`, `internal/web/server/{assets.go,server_test.go,zoom_test.go}` and `internal/web/server/templates/{dashboard,agents}.tmpl`. Use the Task 2 contract and the approved full-width mockup. Update cache versions and check local asset loading.

- [x] Test with the built binary and a loopback agent fixture. Assert `table.width === grid.width`, closed chart height within a pixel, mixed grid order, label fallback, sticky headings, overflow, neutral values, accessible full text, no chart controls, no requests for closed categories and preserved scroll. Observe red via `node --test internal/web/server/testdata/metric_table.cjs`.
- [x] Style normal and standalone tables and localize timestamps using existing conventions. Pair only actual chart neighbors. Rebuild and retest desktop and narrow viewports. Preserve the last complete refresh across failed requests.
- [x] Add failing interaction cases for exact historical cutoffs, page sizes 25 and 1, empty and repeated records, no background history reads, independent drawer lifetime, rolling refresh, labels, stale responses, source invalidation and unsupported history. Verify red using the same fixture.
- [x] Implement the drawer as an embedded same-origin interaction. Open from the rendered panel, retain the frozen bounds, guard outstanding requests, verify source, keep cursor history, support keyboard and touch, escape all user data and restore focus after dismissal. Integrate with existing source transition and refresh logic. Rebuild and verify with the new suite, `go test ./internal/web/server` and independent review.

## Task 4. Operator guidance and complete verification

- [x] Check the example panels and documented commands in `README.md`, `docs/{README,api,graphs,charts,logging,development}.md`, `configs/graphs.yaml.example`, `sandbox/graphs.yaml` and `openspec/config.yaml`. Add a working Role/Version example, compatibility, page and timestamp rules, troubleshooting and browser command. Validate links and local configs. Preserve default startup.
- [x] The controller runs an isolated real API/dashboard round trip, `make build`, `make check-version`, `make lint`, `make test`, `go test -race ./internal/store ./internal/api ./internal/web/...` and all dashboard browser checks in the development guide. Require passing checks or document actual limitations.
- [x] Validate the bridge schema and all OpenSpec changes strictly, inspect tracked and new files, check whitespace and English, and complete independent spec and quality reviews of the full diff. Apply feedback, repeat affected checks and hand off unstaged. Leave verification, retrospective, archive and one local commit for explicit approval.

## Task 5. Respect the requested table column widths

- [x] In `internal/web/server/testdata/metric_table.cjs`, add a browser regression measuring actual cell widths in the dashboard and standalone views at wide and narrow sizes. Assert 27% for Metric, 50% for Value and 23% for Last Updated within one pixel, no horizontal overflow, and a representative PostgreSQL version fitting a wide Value cell without clipping. Keep the existing long-value tests. Confirm red against the previous build.
- [x] In `internal/web/server/assets/app.css`, use simple percentage widths in the fixed-layout table, including mobile. Keep the history drawer unchanged. Rebuild and run the complete metric table suite. Review the feedback diff and leave it unstaged.

## Task 6. Always visible charts and tables

- [x] Test mixed and ungrouped-only HTML in `internal/web/server/server_test.go`. Test Boolean `category: false`, quoted `"false"`, `no`, blank and missing categories via the existing loader in `internal/web/config/config_test.go`. Keep Boolean `true`, null and invalid types rejected. Confirm the new rendering assertions fail on the previous implementation with `go test ./internal/web/config ./internal/web/server -run Categor`.
- [x] Extend `internal/web/server/testdata/graph_categories.cjs` and table coverage as needed. Confirm red with the old binary. Require actual panel data on initialization with refresh off, no reads for closed sections, no duplicate initial reads, no disclosure for ungrouped entries, stable order through Show All and Hide All, range and refresh behavior, and visible timestamps. Include an ungrouped-only view, special panel names, a full-width table and narrow screens. Keep the original legacy scenarios.
- [x] In `internal/web/config/config.go` decode Boolean `false` into a separate `Graph.Ungrouped` flag, preserving category strings. In `internal/web/server/server.go` partition panel pointers by the flag in `groupPanels`. Pass ungrouped panels separately to `templates/dashboard.tmpl`. Reuse the panel template before categories. Preserve standalone, source links and empty states.
- [x] In `internal/web/server/assets/{app.js,table.js,app.css}` share dashboard grid sizing, header alignment and visible panel initialization. Use existing verified htmx requests with effective ranges. Respect blocked sources, chart URL fallback for dot and slash names, and no-script links. Keep collapsed categories lazy and drawer history on demand. Avoid changes to other views, diagnostic events or dependencies.
- [x] Run gofmt, `go test ./internal/web/config ./internal/web/server`, build yama-web and run `node --test` on graph_categories.cjs and metric_table.cjs. Verify green and review the unstaged delta.

## Task 7. Placement guidance and final validation

- [x] Update `docs/graphs.md`, `docs/dashboard.md`, `docs/charts.md` and `configs/graphs.yaml.example`. Explain placement, Boolean versus quoted strings, immediate reads, unchanged Default, bulk actions, visibility and rollback. Retain a usable default configuration. Set `category: false` for the first Server State table in `sandbox/graphs.yaml` only. Keep both existing metrics.
- [x] Run config checks, validate the example and sandbox graphs and review the documentation. The controller repeats build, version, lint, Go tests, affected race and browser suites, isolated smoke tests, strict validation and file checks from Task 4.
- [x] Complete independent integration review. Keep the shared version at 0.7.0 for the compatible feature. Hand off the active change for review.

## Task 8. Fit table panels to their rows

- [x] Update `internal/web/server/testdata/metric_table.cjs` before production code. In grouped and ungrouped grids check that a short table ends after the last rendered row plus normal panel padding. Check one and two rows, desktop and narrow widths, and a short standalone table. Retain long-table assertions for chart-height limits, standalone viewport fit, sticky headers and scroll preservation. Observe failing short-table tests on the previous binary.
- [x] In `internal/web/server/assets/app.css` size the panel to its rendered content, including wrapped rows and expanded values. Keep dashboard width and the previous closed-chart height as the maximum. In the standalone view use the available viewport as the limit. Use CSS layout without counting rows in JavaScript. In `internal/web/server/assets/table.js` observe the actual panel header height so even a wrapped title leaves usable space for data. Preserve useful loading and error states, inner scrolling, legend independence, and the history drawer.
- [x] Update the table guidance in `docs/charts.md`. Rebuild yama-web, run `node --test internal/web/server/testdata/metric_table.cjs` and verify visual fit on desktop and phone. Check the project and review the changes independently. Leave unstaged for maintainer review.
