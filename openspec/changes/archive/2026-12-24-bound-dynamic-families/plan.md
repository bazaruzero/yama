# Bounded family collection with visible omissions Implementation Plan

**Goal** Protect aggregate collection and show the number omitted by explicit database selection.

**Architecture** One integrated task spans SQL-selected members, validation of one complete group and bounded verification of the companion gauge through the existing dashboard history client.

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

Account for sparse resets without treating an unknown reset as a zero. Distinguish permission loss from selection. Avoid an unverified all-clear after a missing opening. Keep deadlines, source cancellation, history budgets, diagnostics and existing strict limits.

## Task 1: Bounded family collection with visible omissions

**Files** internal/config/group.go, internal/postgres/group.go, internal/web/config, internal/web/server, affected templates, assets, grouped_examples_test.go and neighboring tests, README.md, docs/metrics.md, docs/graphs.md, docs/charts.md and relevant development and logging notes and the corresponding examples and tests.

**Interfaces** Use paired member_limit and omitted_metric only on dynamic group outputs, referencing a sibling changes_only gauge. A graph declares only omitted_metric. Follow design.md for exact count, key and range behavior.

- [x] Write failing loader tests for invalid scope, nulls, omitted halves, bounds and gauge type. Implement strict paired validation and rerun focused Go tests.
- [x] Drive group row tests for 256 retained of 257, exact native count range, invalid peers, shared keys, cancellation and oversize. Keep all validation before publication. Check both programs for safe failure behavior.
- [x] Test graph references, opening count, incomplete evidence, maximum after recovery, zero-only ranges, source conflicts, failure, partial privileges and page exhaustion. Use the panel budget and existing incidents. Keep labels separate from data.
- [x] Add a browser test and run RED before implementation. Verify both views, range refetch on zoom, Reset and refresh. Update the example for bounded selection, full aggregates and stable keys. Test it and document migration. The controller owns the local template and live PostgreSQL verification.

## Acceptance and handoff

The controller runs the integrated checks in tasks.md, confirms review
coverage and records verification and retrospective results. Run
make check-version while the proposal is active. Archive the change,
inspect the synchronized requirements and make one scoped local commit
under the maintainer's authorization. Do not publish.
