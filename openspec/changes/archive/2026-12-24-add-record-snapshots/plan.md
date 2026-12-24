# Typed current and historical operation snapshots Implementation Plan

**Goal** Keep each observed set of operation, slot or subscription fields together from SQL to history inspection.

**Architecture** One integrated task uses strict records declarations, a shared bounded envelope validator, the existing group text point and a records presentation on the verified table routes.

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

Bound raw decoding and canonical size. Keep history usable for completed operations, safe with arbitrary text, and avoid rendering every cell of a full page. Source changes and malformed reads must never report valid current data.

## Task 1: Typed current and historical operation snapshots

**Files** internal/config, internal/postgres, internal/collect, shared records code, internal/store and api tests, internal/web, templates, assets and browser tests, README.md, docs/metrics.md, docs/api.md, docs/graphs.md, docs/charts.md and applicable diagnostic and development guides and the corresponding examples and tests.

**Interfaces** Use type records with record_key and ordered fields on group outputs. Preserve a canonical yama.records.v1 envelope in one text point. Use format records and a single metric name on the dashboard. See design.md.

- [x] Write failing loader and decoder tests for exact field sets, key uniqueness, wrong JSON types, sizes, disabled declarations and late failures. Implement and run targeted tests.
- [x] Test canonical ordering, rejection, completion, cancellation, changes_only, source and time boundaries through the group writer and existing scalar endpoints. Verify ordinary histories remain compatible.
- [x] Drive graph loader, latest and history validation and safe table rendering with valid, empty, missing, oversized, malformed, hostile and changing schemas. Cover diagnostics, conflicts, cancellation and recovery.
- [x] Observe Chrome RED with the previous release and GREEN after rebuilding. Test both views, completion, history, paging and refresh. Update checked examples and operator guidance, then run their tests.

## Acceptance and handoff

The controller runs the integrated checks in tasks.md, confirms review
coverage and records verification and retrospective results. Run
make check-version while the proposal is active. Archive the change,
inspect the synchronized requirements and make one scoped local commit
under the maintainer's authorization. Do not publish.
