# Synchronized Dashboard Zoom Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development. Follow the repository handoff policy. The controller tracks tasks and reviews every uncommitted change.

**Goal**
Inspect a single time window throughout one dashboard and recover all earlier periods with one Reset.
Clarify which service the Agents directory checks.

**Architecture**
Store the temporary selection in the shared URL. Resolve it ahead of ordinary choices in Go and the embedded browser controls, preserving independent standalone links.

**Tech stack**
Go 1.27.1, embedded templates, JavaScript, CSS, htmx and Node Playwright fixtures.

**Spec**
[Dashboard delta](specs/web-dashboard/spec.md), [design](design.md) and [tasks](tasks.md).

## Global Constraints

- Work in the existing main checkout. English only. No staging, commits, archival, pushes or changes to other worktrees.
- Use TDD with failing checks before production edits, then verify and review. No new runtime dependencies, config, agent API or logging changes.
- Preserve source ownership, cadence, precision through nanoseconds, filters, standalone independence and on-demand loading.
- Use a single increasing fixed pair `zoom.from` and `zoom.to` above unchanged dashboard and panel preferences. A conflicting `zoom.range` invalidates the pair.
- Use isolated test agents on loopback. Do not run the sandbox launcher.

## Review Focus

1. A saved panel override must return even after several drags and a reload.
2. A section closed during a delayed response must reopen with the newest bounds.
3. Invalid pairs must never lock pickers or override valid settings.
4. An unedited fractional endpoint must survive calendar changes and standalone links.
5. A failed load must not attribute old samples or table readings to the selected period.

---

## Task 1: Resolve dashboard requests, initial controls and standalone links

**Files**
`VERSION`, `internal/web/server/{ranges.go,server.go,chart_view.go,templates/dashboard.tmpl}` and adjacent Go tests.

**Interfaces**
Use `readRange(q, "zoom.")` for the fixed pair and preserve ordinary base choices. Provide a dashboard-only `#dashboard-reset` button. Put validated UTC bounds in `data-zoom-from` and `data-zoom-to` on `#dashboard` while zoomed. Expose underlying select values on `#dashboard-range` and `.panel-range` via `data-base-range` on zoomed entry. Keep the ordinary calendar's base data. The existing chart buttons use `.zoom-reset`.

- [x] Change root VERSION once to 0.9.0. Run `make check-version` and expect success against the active proposal.
- [x] Add table-driven tests for inherited, preset and fixed inputs with zoom, invalid pairs, duplicates, reversed bounds and a conflicting preset. Test the actual dashboard, panel and chart paths including table and standalone links. Example assertion for a zoomed panel with a 15m override:
  ```go
  if q.Get("p.Queries.zoomBack") != "range=15m" || q.Get("p.Queries.from") != from || q.Has("zoom.from") { t.Errorf("standalone query %v", q) }
  ```
- [x] Run `go test ./internal/web/server -run DashboardZoom` and confirm the missing behavior fails.
- [x] Apply exact validated bounds to dashboard panels and fragments, including special names served by the chart fragment route. Keep standalone views independent. Set the active controls to Fixed period and disable panel selectors only. Make Reset accessible in the header and on all charts with the shared scope clear.
- [x] Generate native links using fixed panel fields and local zoomBack for original inheritance, preset or fixed bounds. Keep source, series and display choices. Avoid mutating the shared query.
- [x] Run `go test ./internal/web/... ./cmd/yama-web` and expect green. Review the unstaged diff independently.

## Task 2: Synchronize the live view, restore state and explain the behavior

**Files**
`internal/web/server/assets/{app.js,app.css}`, `internal/web/server/templates/dashboard.tmpl` for asset revisions as needed, `internal/web/server/testdata/*.cjs`, `README.md`, `docs/{charts,dashboard,development}.md` and placement notes in `configs/graphs.yaml.example`.

**Interfaces**
Read the dashboard zoom pair and base choices from Task 1. Preserve existing standalone `applyZoom` and `resetZoom` semantics. Use one `writeViewHistory` call per shared transition and the existing chart snapshot and request functions for displayed panels.

- [x] Add failing browser cases using the existing loopback fixtures. Cover exact bounds on adjacent and ungrouped charts and a table, on-demand history, initially closed and cached sections, overlapping requests and failures. Assert the result rather than only the query. For each chart compare `[svg.dataset.from, svg.dataset.to]` with `[query.get("zoom.from"), query.get("zoom.to")]` and check `assert.equal(await page.evaluate(() => history.length), before + 1)`.
- [x] Rebuild the embedded server. Run the new cases with `node --test` and check that a drag still affects only one panel before editing the script.
- [x] Implement one dashboard transition on valid release. Preserve original choices, update controls and standalone links before starting any reads. Independently render complete raw windows, request missing detail or table snapshots, and invalidate old results in closed categories. Prevent late results and failed loads from misrepresenting data.
- [x] Test and implement both Reset locations, nested drags, Back, reload, rolling restoration, ordinary preset and valid calendar exits, invalid drafts, exact untouched timestamps, polling and separate tabs. Use active zoom bounds for Custom period while zoomed. Restore the base form on Reset. Check keyboard names and narrow header fit.
- [x] Update affected browser expectations for the new dashboard contract while retaining standalone checks. Rebuild and run the focused suites, including reuse, categories, tables, dynamic history, navigation, calendar and source transitions. Expect green.
- [x] Document controls, lazy reads, URL sharing, restoration and independent tabs. Check examples against unchanged configuration. Review the unstaged diff independently.

## Task 3: Clarify the status column on Agents

**Files**
`internal/web/server/directory_render_test.go`, `internal/web/server/testdata/agent_directory.cjs`, `internal/web/server/templates/agents.tmpl`, `internal/web/server/assets/agents.css` and `docs/dashboard.md`.

**Interfaces**
Keep the `status` and `source` sort keys and row selectors intact. The decorative navigation arrow remains outside the five data columns.

- [x] Test the initial header and row order with `go test ./internal/web/server -run TestDirectoryInitialTables`. Update the browser assertions to expect `['Agent', 'Environment', 'Agent endpoint', 'Agent status', 'Metrics source']` and exercise both sort keys. Confirm the tests fail on the previous view.
- [x] Move the header and cells together, keep the wider source column and refresh the stylesheet revision. Keep the phone status badge beside the agent link. Explain the distinction between agent health and the source in the guide.
- [x] Rebuild and verify the server tests and `node --test internal/web/server/testdata/agent_directory.cjs`. Check desktop alignment and phone layout. Obtain independent spec and quality review.

## Integrated acceptance

- [x] Controller runs `make build`, `make check-version`, `make lint`, `make test` and `go test -race -p=1 ./internal/web/...`. Expect successful exits.
- [x] Run all browser suites listed in `docs/development.md` against the rebuilt binary. Check responsive layouts with the new actions active.
- [x] Run `openspec schema validate superpowers-bridge` and `openspec validate --all --strict`. Check whitespace for tracked and new files and inspect English content.
- [x] Obtain independent integrated spec and quality review. Keep this change active for the maintainer. After explicit approval follow verification, retrospective, archive and single-commit instructions in `AGENTS.md`.
