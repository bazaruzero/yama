# Manual Load Feedback Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development to implement this plan task-by-task.

**Goal:** Replace Refresh or Custom period Apply with centered arrows only while its own manual work is outstanding.

**Architecture:** Use one embedded button content template and CSS busy state. Keep directory pass ownership and dashboard request tracking local to the scripts that already schedule the work.

**Tech Stack:** Go 1.27.1, html/template, CSS, JavaScript, vendored htmx and Playwright.

**Spec:** [Manual load feedback](specs/web-dashboard/spec.md), [design](design.md) and [tasks](tasks.md).

## Global Constraints

- Work in the existing main checkout. Keep all repository content in English.
- Preserve button dimensions, the 16 px artwork, the 1.05 s cycle and accessible names.
- Keep requests, logging, timeouts and dependencies unchanged. Use local fixtures.
- The controller updates `VERSION` once from 0.5.0 to 0.5.1 and runs `make check-version` before review.
- Use review checkpoints in place of interim commits. Leave all changes unstaged.

## Review Focus

- Initial and scheduled checks stay quiet, including after tab visibility changes.
- Narrow and wide layouts keep the same geometry even under reduced motion.
- A banner may be the only outstanding request.
- A queued, aborted or replaced panel load must not strand or prematurely clear either button.
- Invalid input and closed or overridden panels can leave Apply with nothing to fetch.

---

## Task 1: Directory and shared button content

Files under `internal/web/server/` include `templates/agents.tmpl`, new
`templates/load-button.tmpl`, `assets/{app.css,agents.css,agents.js}` and
`testdata/agent_directory.cjs`.

- [x] Hold a directory response and check idle, scheduled, manual, canceled and
  failed passes including reduced motion. Assert the accessible name and
  `assert.deepEqual(await refresh.boundingBox(), idleBox)` during a load.
- [x] Run `node --test internal/web/server/testdata/agent_directory.cjs`
  against the starting build. Observe the unwanted idle or automatic arrows.
- [x] Provide `{{template "load-button" "Refresh"}}` inside a button with
  class `load-button`. Use `aria-busy="true"` to show only the centered icon.
  Preserve the directory's former spacing, gate the visual state in
  `checkAll(manual = false)` and clear it on stop. Refresh asset URLs.
- [x] Rebuild, rerun the directory tests and `go test ./internal/web/server`.
  Require green tests and independent spec and quality reviews.

## Task 2: Dashboard and standalone controls

Files under `internal/web/server/` include `templates/dashboard.tmpl`,
`assets/app.js`, `testdata/graph_categories.cjs`, `server_test.go`,
`date_time_picker_test.go` and `zoom_test.go`.

- [x] Hold panel and banner responses on both views. Check
  `assert.equal(await button.getAttribute('aria-busy'), 'true')` on the
  initiating button, the visible label on the other, and restoration after
  success, failure, cancellation and overlapping actions. Check polling,
  banner-only refresh, period validation and no eligible panels.
- [x] Check the rendered button content and changed asset URLs in the Go tests.
  Run `go test ./internal/web/server` and
  `node --test internal/web/server/testdata/graph_categories.cjs`.
  Expect missing indicators or busy state on the previous build.
- [x] Reuse Task 1's content for `#refresh-now` and `#absolute-range` Apply.
  Associate each manual trigger with its button in `refresh(automatic)`
  and `applyRangeChange(url, editedKeys, options)` through `redrawPanel`.
  Track pending targets through htmx completion and supersession.
- [x] Rebuild and repeat both tests plus `node --test internal/web/server/testdata/date_time_picker.cjs`.
  Require green tests and independent spec and quality reviews.

## Integration and maintainer handoff

- [x] Check instructions in `README.md`, `docs/dashboard.md` and `docs/charts.md`
  against the browser results and confirm no setting changed.
- [x] Run `make build`, `make check-version`, `make lint`, `make test` and
  the browser suite in `docs/development.md`. Compare the original and final
  controls at desktop and mobile widths.
- [x] Require passing schema, strict OpenSpec and whitespace checks from
  `AGENTS.md`. Review the full change for spec compliance and code quality.
  Stop for maintainer testing before final verification, archive and one commit.
