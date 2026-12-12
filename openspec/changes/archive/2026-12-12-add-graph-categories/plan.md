# Graph Categories Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development with Superpowers test-driven development. Use the step checkboxes to track progress.

**Goal:** A DBA can reveal just the graphs needed and resume a cached investigation.

**Architecture:** Group lightweight panel metadata in the existing server-rendered dashboard. Native disclosures own open state and existing source-bound htmx fragments provide panel data. Reuse each loaded body within the document until its request context changes.

**Tech Stack:** Go 1.27, yaml.v3, embedded templates, htmx, JavaScript and CSS. Use Playwright and Chrome for browser checks.

**Spec:** [Configuration](specs/ui-config/spec.md), [dashboard](specs/web-dashboard/spec.md) and [design](design.md).

## Global Constraints

- Use the existing main checkout. Preserve all prior changes. No staging, commits, archive or branch operations during Apply. Use only English in the repository.
- Keep strict validation, source ownership, same-origin embedded assets, working native links and existing agent behavior. No new dependencies.
- The root page does zero history reads. Standalone charts load immediately. A fresh document starts collapsed. Retain valid data on reopen until Refresh or a scheduled tick. Keep the independent status probe.
- Use option A with no counts. Use native `details.category` with a direct `summary`, one `.grid` and existing `.panel` elements. Use `#toggle-categories` after `#refresh-now`. Keep the original panel settings and unique identifiers.
- Go and Make run in WSL Debian. Cross-build a Windows preview with `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o ../.tools/add-graph-categories/yama-web.exe ./cmd/yama-web`. Use the existing Chrome and set PLAYWRIGHT_MODULE, CHROME_PATH and YAMA_WEB_BINARY for Node tests.

## Review Focus

- A category containing punctuation or markup and duplicate graph names in different categories.
- Repeated categories, per-group header IDs, empty lists and legacy files.
- Rapid close and reopen with a slow agent, manual refresh and polling.
- Changed inherited range versus a fixed or independent override during collapse.
- Source changes with cached data, script-free chart navigation and stale freshness.

---

### Task 1: Graph configuration and dashboard shell

**Files** — `internal/web/config/config.go` and its tests, `internal/web/server/server.go`, `source_context.go`, `templates/dashboard.tmpl` and affected Go tests in that package.

**Interfaces** — Add `Graph.Category string` for display, using empty for the fallback if convenient. The grouped page must keep existing graph controls, links, fragment URLs and metadata usable with empty bodies.

- [x] Test `LoadGraphs` against missing, blank, trimmed and case-distinct strings on named and family graphs, invalid YAML types and duplicate names. Run `go test ./internal/web/config -run Category` and confirm a valid new field fails first.
- [x] Implement strict parsing via graphDefinition and preserve graph and field diagnostics. Run `go test ./internal/web/config`.
- [x] Add server assertions for zero initial histories including families, escaped, noncontiguous labels, Default ordering, empty and standalone views, IDs and controls. Run `go test ./internal/web/server -run Categor` and observe failures.
- [x] Separate metadata from fetch work. Render closed groups with native links and an empty body per graph. Keep eager standalone content, source retries, verified fragments and unavailable states. Use `Refresh`, `Show All` and revision `graph-categories-1` on CSS and app.js. Ensure a script-free viewer can reach direct charts.
- [x] Move history-specific Go assertions to actual fragment or standalone requests. Keep equivalent coverage of rewritten startup scenarios including source conflicts. Run `go test ./internal/web/server`, `make test` and build the Windows binary for browser RED.

### Task 2: Category controls and on-demand history

**Files** — `internal/web/server/testdata/graph_categories.cjs`, `internal/web/server/assets/app.js`, `internal/web/server/assets/app.css` and category markup in `internal/web/server/templates/dashboard.tmpl` if necessary.

**Interfaces** — Consume Task 1 metadata and native controls. Maintain view-local panel validity in the existing refresh, source, range and htmx lifecycle.

- [x] Write tests using real agent request logs for both types of graphs. Assert zero history before expansion, independent and bulk controls, cache reuse with Off, visible-only polling/refresh and freshness. Run `node --test internal/web/server/testdata/graph_categories.cjs` against Task 1 and verify RED.
- [x] Cover interruption during first load, changed inherited ranges while hidden, stable overrides, errors, a source conflict, reload and standalone isolation. Verify keyboard, focus and mobile/desktop layout.
- [x] Match approved Panels A. Keep independent native toggles, no counts, right/down chevron, warm open tint, left stripe, 48px row height, 12px gap and the existing grid. Handle Show All and Hide All without duplicate loads. Do not allow closed categories to trigger periodic or manual history reads.
- [x] Handle first and invalidated loads, cached reopening, actual oldest displayed success, late results and source handoff. Retain valid local graph state. Rebuild Windows and rerun the focused suite and `make test` to green.

### Task 3: Browser regression coverage and operator documentation

**Files** — existing `internal/web/server/testdata/*.cjs` browser checks, a shared test helper if appropriate, `README.md` and `configs/graphs.yaml.example`.

**Interfaces** — Use the real dashboard controls from Tasks 1 and 2. Keep test setup outside production behavior.

- [x] Run affected cases to observe obsolete assumptions about entry, script-free use and Refresh now. Reopen graphs explicitly on new dashboard documents where the test exercises charts. Wait for actual first loads. Preserve traffic assertions, paused polling, history, source, layout, zoom and legend coverage.
- [x] Exercise no-script native navigation to labeled standalone charts. Update accessible button names and document new browser checks. Verify each affected browser suite against the rebuilt dashboard.
- [x] Document ordering, fallback, cache validity, paused behavior, source checks, and migration. Include named and family examples. Run `make lint test build` and confirm example parsing.
- [x] Run the full browser suite and `openspec validate --all --strict`. Review desktop and narrow renders against A, check Apply progress, and stop for the operator.
