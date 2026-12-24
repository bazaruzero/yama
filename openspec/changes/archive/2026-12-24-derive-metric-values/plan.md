# Source-bound derived values Implementation Plan

**Goal** Calculate percentages, signed gauge differences and byte-based displays without changing stored observations.

**Architecture** A Go transformation over verified typed inputs feeds existing plotting, inspection and dense reduction. Keep the strict graph schema, history selection, calculation and display tests together.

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

Check both endpoints, resets, compatible members, denominator zero, mixed units, age tolerance and true elapsed time. Use real opening timestamps. Preserve unknowns in plots, Current and legend. Avoid a duplicate conversion or a second per-second suffix.

## Task 1: Source-bound derived values

**Files** internal/web/{agent,config,server,chart}, related assets, templates and testdata and grouped_examples_test.go as needed, README.md, docs/graphs.md, docs/charts.md and docs/development.md and the corresponding examples and tests.

**Interfaces** Use `ratio: {denominator: transactions.total, mode: total, numerator_unit: tx, denominator_unit: tx}` or mode `sum` for A/(A+B), family `sum_members` for totals, `change: {lookback: 2h, tolerance: 5m, per: 1h}`, `convert: {from: bytes, to: MB}` and `precision: 2` (0 through 6). Use a single named metric or family lines. Permit `rate: true` with byte conversion. A graph that has no typed settings keeps existing behavior.

- [x] Run failing YAML and typed history cases for valid and invalid combinations, page alignment, cancellation, limits and source conflict. Reuse /history with real timestamps and bounded family evidence. Recheck the agent and config packages.
- [x] Write failing Go tests for rollback and weighted cache hits over two aligned intervals including resets, missing members, denominator zero, mismatched endpoints and dense ranges. Add the calculations, respecting stable IDs and the existing reset gauge. Verify current values, gaps and precision.
- [x] Test a two-hour 10 to 9 GB drop, stale history, nonuniform elapsed times and decimal 5000000 bytes over 5 seconds before implementing changes and conversion. Compare displayed levels, thresholds, legend and hit data. Run focused chart and server checks.
- [x] Capture failures against the previous binary in Chrome. Wire the panel and exact redraw paths, verify fresh/zoom/Reset/refresh/standalone and inspect units and precision. Rerun focused browser cases, then document the formulas, bounds, support and rollback. Leave the local template to the controller.

## Acceptance and handoff

The controller runs the integrated checks in tasks.md, confirms review
coverage and records verification and retrospective results. Run
make check-version while the proposal is active. Archive the change,
inspect the synchronized requirements and make one scoped local commit
under the maintainer's authorization. Do not publish.
