# Sampled reference lines Implementation Plan

**Goal** Use the historical setting that applied at each time for both graph forms.

**Architecture** One integration task follows the metric from strict graph YAML through existing typed scalar history and verified plot geometry to browser inspection.

**Tech stack** Go, PostgreSQL, YAML, embedded dashboard assets and Node browser tests.

## Global Constraints

Use English throughout. Follow AGENTS.md on the current main checkout.
Preserve existing settings, source isolation, bounded queries and history,
read-only HTTP, on-demand loading, diagnostic redaction and cancellation.
No new dependencies. Keep unrelated local template files outside the commit.
The controller owns VERSION, integration and the single local commit after
the two reviews and archival. Use test-driven development throughout.
See [design](design.md), [tasks](tasks.md) and the capability deltas in specs/.

## Review Focus

No backwards fill, no partial-page state, no extra series or incorrect source. A missing reference must leave valid observations visible. Keep existing literal behavior. Check typed scalar history and diagnostics for missing, failed and source-changing references.

## Task 1: Sampled reference lines

**Files** internal/web/config, internal/web/agent/table.go and related helpers, internal/web/server, internal/web/chart/axes.go, adjacent chart renderers and relevant assets and tests, README.md, docs/graphs.md, docs/charts.md and docs/development.md and the corresponding examples and tests.

**Interfaces** Use `thresholds: [{metric: freeze_limit, label: Freeze}]` or an existing literal value. Accept PostgreSQL gauge or gauge multi child only. Reuse the source-pinned `/history` contract including `at_start`. Do not add another database query from the dashboard.

- [x] Run new failing configuration tests for metric/value exclusivity, invalid entries and both chart forms. Implement and rerun go test ./internal/web/config -run Threshold.
- [x] Test scalar pages with an opening 200000000, a later 400000000, no previous state, missing or wrong types, changed source and incomplete pages. Implement bounded gauge history using existing validation, without changing the table API. Run affected agent/server tests.
- [x] Test server and plot output before adding rendering. Assert clipped step spans, neutral missing data, literal coexistence and correct bounds for named and family plots. Verify no reference in legends or count and no incident leakage. Run chart and server tests.
- [x] Exercise an interactive named and family chart in Chrome against the prior binary. Cover time-bounded inspection, sparse zoom, Reset, refresh and standalone. Implement browser geometry or source-safe refetch and rerun after rebuilding.
- [x] Document and test configuration examples, time semantics, units, minimum support, limits, migration and rollback. The controller handles local SQL and version-gated fixture settings.

## Acceptance and handoff

The controller runs the integrated checks in tasks.md, confirms review
coverage and records verification and retrospective results. Run
make check-version while the proposal is active. Archive the change,
inspect the synchronized requirements and make one scoped local commit
under the maintainer's authorization. Do not publish.
