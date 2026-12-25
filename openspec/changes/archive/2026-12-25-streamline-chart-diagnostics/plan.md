# Compact chart diagnostics implementation plan

**Goal** Keep the DBA's plots aligned while showing data problems at the title.

**Architecture** The server classifies verified evidence and serves details
with the existing body response. The persistent header uses the existing
description popover and synchronizes its contents with accepted updates.

**Tech stack** Go templates, embedded JS and CSS, Node and Playwright.
Use Superpowers subagent-driven development with test-driven development.
See [design](design.md), [tasks](tasks.md) and both capability deltas in specs/.

## Global Constraints

English only. Use the existing main checkout and preserve local template files.
Keep the API, YAML, queries, source checks, timeouts, logs and table behavior
unchanged. No new dependencies. Preserve escaped text and the status allowlist.
Only the controller updates VERSION, checks OpenSpec tasks and commits after
review and archive. Do not stage files during implementation.

## Review Focus

- A first recorded zero after the start stays quiet and qualified.
- Missing, invalid or conflicting evidence cannot become a confirmed diagnosis.
- An error wins over omissions. Keep both details. Changes must not move the plot.
- Discarded ranges and failed replacements must not leak old badges or times.
- Blank descriptions, keyboard, touch, narrow screens and open popups must work.

## Task 1: Present chart context and data quality in one title control

**Files** Under internal/web/server use dynamic_panel.go and the panelView
definition, templates/dashboard.tmpl and templates/panelbody.tmpl, assets/app.css,
assets/app.js and assets/panel-description.js. Keep changes to nearby files
limited to relevant checks or supporting code. Update availability_test.go,
omissions_test.go, affected server tests and testdata/metric_availability.cjs,
family_omissions.cjs, counter_identity.cjs, derived_metrics.cjs, rank_family.cjs
and relevant chart browser coverage. Update README.md, docs/charts.md,
docs/graphs.md, configs/graphs.yaml.example and affected operator guides.

**Interfaces** Reuse title button and popover, preserving configured text,
associated ID, focus, hover, click, tap, pin and dismissal. Keep a single
fixed-size control when a description or details exist. An informational i,
amber warning triangle and distinct red error icon convey increasing severity.
Include chart and severity in its accessible name. Use the exact behavior in
design.md and the web-dashboard scenarios. No new requests or endpoints.

- [x] Add failing table-driven server tests for the presentation matrix, including
  a malformed status, partial access plus omissions, source conflict, zero after
  the left edge, successful empty, poll failure and disabled checksums. Run
  `go test ./internal/web/server -run 'Status|Omission|Availability|Diagnostic' -count=1`.
  Confirm failures expose the current lack of severity and empty reason.
- [x] Add browser assertions for healthy and unhealthy adjacent panels. Reproduce
  the extra rows on the old binary. Check neutral zero, error plus warning,
  recovery, a pinned popup, missing description, escaping, accessible input,
  refresh, range changes and both views. Keep existing checks for request count,
  timezone, verified source, filter recovery and table details.
- [x] Implement typed severity and confirmed empty reason with the same reads.
  Test the valid history path separately. Rerun the focused Go suite to green.
- [x] Move static context into title help and synchronize verified dynamic
  content on render, replacement and discard. Remove the inline rows and their
  spacing. Display local report date and time to seconds with offset. Retain
  the exact instant. Use a single control without duplicate listeners.
- [x] Build yama-web and run `node --test` on the affected browser files with
  the fixture binary. Run `go test ./internal/web/server -count=1`. Verify
  layout, interactions, state transitions and unchanged behavior on plain panels.
- [x] Update the guides, example comments and README. Verify that existing
  configurations load and explain version 0.32.0, state meanings and rollback.

## Completion

The controller reviews the task and full diff independently, runs all checks
in tasks.md and follows the isolated evidence procedure. Sync specifications
and archive before the single local commit. Do not publish.
