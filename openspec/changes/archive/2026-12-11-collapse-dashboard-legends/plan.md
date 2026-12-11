# Dashboard Legends Implementation Plan

> **For agentic workers** — Use superpowers:subagent-driven-development and superpowers:test-driven-development in the existing checkout.

**Goal** — Implement approved variant D for every dashboard legend and keep the table open in standalone views.

**Architecture** — Use the shared restoration path to enhance server and browser legends uniformly. Keep the disclosure choice on the stable panel and reuse series controls, formatting and keyboard handling.

**Tech stack** — Go 1.27 embedded assets, JavaScript, CSS, htmx and the project's Node.js browser fixtures with Playwright.

**Spec** — `openspec/changes/collapse-dashboard-legends/specs/web-dashboard/spec.md` and the adjacent `design.md`.

## Global Constraints

- Use the existing `main` checkout. Do not stage, commit, create a branch, archive or sync specs before operator review.
- Preserve configuration, URLs, metrics, units, precision, source isolation and all existing chart types. Add no runtime dependencies.
- Keep project files in English.

## Review Focus

Check for lost focus, duplicated controls, flicker on refresh, stale data after source changes, hidden recovery actions and changes to the standalone plot's available height. Compare a measured zero with a category missing in the latest snapshot.

## Task 1 — Dashboard disclosure and shared table

**Files** — `internal/web/server/assets/app.js`, `internal/web/server/assets/app.css`, `internal/web/server/templates/dashboard.tmpl` for embedded asset versions if needed, and browser checks in `internal/web/server/testdata/`.

**Interfaces** — Consume the existing `.legend`, `.legend-chip`, summary fields and series buttons emitted by Go, `zoom.js` and `stacked.js`. Keep the selection and inspection interfaces intact. The divider must stay outside the series control list. The standalone page is marked by `.focused-chart`.

- [x] **Red** — Use `dynamic_fixture.cjs` or the existing dashboard fixtures for a real browser test of single, multi and dynamic panels. Verify a fresh collapsed state, separate panel choices, no visible label or count, keyboard activation, no navigation or requests on toggle, table headers and a permanently open standalone legend. Include zero, a missing current value, a long name and a narrow viewport. Run the test against the baseline executable and record the expected failure.
- [x] **Green** — At `restorePanelView(body)`, prepare each new legend before layout and focus restoration. Provide the five aligned fields and dashes for missing cells. Preserve accessible labels, raw decimal strings and rate suffixes. Use the whole thin divider as a native button with a centered chevron, panel-specific accessible name and `aria-expanded`. Keep selection independent of disclosure, with controls outside any hidden region for alerts and recovery. Apply compact responsive styling and verify the red tests pass on a rebuilt binary.
- [x] **Redraw checks** — Exercise polling or manual refresh, filtering, dynamic churn, focus, hover, local and fetched zoom, Reset and standalone links. Verify an unchanged open choice and no duplicates after repeated redraws. Update existing browser interactions to open the relevant dashboard legend before using its rows. Retain their original regression coverage. Run `go test ./internal/web/...` and the affected browser suites against a fresh executable.
- [x] **Operator documentation** — Update `README.md` for the chevron, five columns, missing values, standalone behavior, persistence and series gestures. Check the instructions against the dashboard.
- [x] **Verification and handoff** — Run `make lint`, `make test`, the browser suites with `node --test --test-concurrency=1` and `openspec validate --all --strict`. Review the complete diff. Keep the implementation uncommitted for the operator's manual check.
