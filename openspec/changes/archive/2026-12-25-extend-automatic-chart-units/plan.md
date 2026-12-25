# Automatic comparison and stack implementation plan

> **For agentic workers:** Use superpowers:subagent-driven-development and TDD.

**Goal** Keep one accurate display unit across every series in a comparison.
**Architecture** Extend the typed history and automatic rendering path
with the chart's existing visibility rules and simultaneous stack totals.
**Tech stack** Go, PostgreSQL, YAML, SVG, embedded JavaScript and Playwright.
Follow [tasks](tasks.md), [design](design.md) and the three deltas in specs/.

## Global Constraints

English only. Work in the current main checkout. The controller owns
VERSION, OpenSpec, archival and the single post-archive local commit.
No staging, commits, new dependencies, unrelated edits, default collection
changes, private template/config.yaml access, new incidents or API changes.
Observe failing tests before changing production behavior.

## Review Focus

Preserve typed input verification, legend identity, timeout, source
conflict, selection and history limits. Independent columns must differ
from stacks. Inspect raw simultaneous totals before reduction, stacked
delta sums, area smoothing, rank, thresholds and exact range requests.

## Task 1: Support automatic units across PostgreSQL chart forms

**Files** internal/web/config/{config,derived,derived_test}.go,
cmd/yama/check_test.go, internal/web/server/{server,derived}.go and tests,
internal/web/chart/{chart,axes,metric_stack,stacked,stacked_svg,derived_format}.go
and tests, internal/web/server/testdata/derived_metrics.cjs and related
embedded assets if needed, grouped_examples_test.go, configs/graphs.yaml.example,
template/graphs.yaml, matching metric examples as needed, README.md and
docs/{graphs,charts,development}.md. Limit related edits to this feature.

- [x] Begin with failing shape and history tests. Try
  `metric: [a, b], convert: {from: bytes, to: auto_iec}` with and without
  columns. Test a duration area, a family stack, rejection of unrelated
  typed modes, hidden inputs, prefix labels, partial failure and source
  changes. Run `go test ./internal/web/config ./cmd/yama ./internal/web/server -run 'Auto|Derived'`.
  Extend only automatic validation and verified named reads. Verify GREEN.
- [x] Add Go rendering tests and a browser case before enabling stack
  scaling. Exercise 614400 + 614400 bytes in adjacent columns, coincident
  and distinct stacks, signed change, time bases, visibility, re-render,
  precision, missing inputs, thresholds, ranks, dense data and errors.
  Confirm failures with `go test ./internal/web/chart -run 'Auto|Stack'`
  and `node --test internal/web/server/testdata/derived_metrics.cjs` with
  the pre-change binary. Keep working coverage of existing behavior.
- [x] Capture the concurrent visible total in bounded rendering. Reuse
  automatic selection on local options. Scale stack geometry, smoothing
  data, hits, thresholds and summaries once. Check typed zoom, Reset,
  refresh and inspection in Chrome. Rerun the focused Go and browser
  tests on a rebuilt dashboard. Confirm unit changes in both directions.
- [x] Add failing `go test . -run 'Grouped|Template|Automatic'` coverage,
  then provide checked opt-in examples for comparisons or stacks in
  both public configurations. Prefer existing raw histories and IEC
  for byte examples. Avoid new default jobs. Rerun example tests.
- [x] Document settings, version floors, selection, source units,
  limits and rollback. Check formatting and record all RED and GREEN
  evidence in the task report for independent review.

## Completion

The controller runs build, version checks, lint, full tests, race and
browser checks, reviews the complete diff and verifies strict OpenSpec
validation. Record verification and retrospective, archive and compare
the three synchronized specifications. Make the single authorized
commit on main after archival.
