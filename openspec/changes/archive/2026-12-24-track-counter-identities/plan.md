# Member continuity and totals Implementation Plan

**Goal** Preserve compatible per-member intervals across renames, resets and membership changes.

**Architecture** Decode structured family keys while ingesting verified frames, track labels separately, then feed one synthetic total into the existing bounded plot path when requested. Keep browser inspection and reduction in one task with the Go algorithm.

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

A change of label cannot change identity or a selected series. A reused label cannot join histories. Verify an increasing value across a reset, dropped members, partial zero, total absence and dense reduction. Keep source verification, safe text and bounded data.

## Task 1: Member continuity and totals

**Files** internal/web/config/config.go, internal/web/chart/{stacked,dynamic_rate,delta,resolution}.go and adjacent helpers, internal/web/server and embedded assets and testdata, README.md, docs/graphs.md and docs/charts.md and the corresponding examples and tests.

**Interfaces** Use `identity_keys: true` for PostgreSQL family keys `v1:id:generation:label`, `sum_members: true` on family counter transformations and `aggregate_only: true` for stored named counter totals. Reuse reset_family. Preserve the default behavior.

- [x] Write failing graph option tests and run go test ./internal/web/config -run 'Identity|SumMembers|AggregateOnly'. Reject invalid combinations and types, verify defaults and rerun.
- [x] Add failing chart tests using A renamed under the same ID, B recreated under a different ID or generation and a rise from 100 to 130 with a reported reset. Normalize keys in the counter and reset inputs and separate verified labels. Check collisions, malformed keys and legacy names.
- [x] Test a reset with a peer whose change is 2, then zero. Expect partial 2, valid zero and a missing result when no valid pair remains. Exercise rate and delta, member entry and loss, dense sums, partial flags and the same window after zoom. Implement bounded compatible totals. Run go test ./internal/web/chart.
- [x] Add a failing Chrome regression for readable labels and totals on the previous binary. Integrate server and assets, rerun after rebuilding yama-web, compare local and fresh zoom, Reset, refresh, defaults and standalone views. Check the named uncertainty notice.
- [x] Provide a reusable SQL and YAML example under configs or docs, minimum version, migration, rollback and OID limitations. Run the Go package tests. The controller will update the local PostgreSQL template and check the full build.

## Acceptance and handoff

The controller runs the integrated checks in tasks.md, confirms review
coverage and records verification and retrospective results. Run
make check-version while the proposal is active. Archive the change,
inspect the synchronized requirements and make one scoped local commit
under the maintainer's authorization. Do not publish.
