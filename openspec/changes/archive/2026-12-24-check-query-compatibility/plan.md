# Extension-aware SQL reuse Implementation Plan

**Goal** Guard PostgreSQL queries with per-database extension requirements while preserving one parent schedule and output contract.

**Architecture** The existing version and role dispatch feeds one bounded session for the catalog check and the metric. Reuse the availability and incident paths.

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

Require exact names, no extra probes for ordinary or excluded jobs, safe errors, same-lease execution even with one connection, no stale results and no false incident recovery.

## Task 1: Extension-aware SQL reuse

**Files** internal/config, internal/postgres, internal/collect, internal/dynamic, internal/web/server and any affected tests, README.md, docs/metrics.md, docs/graphs.md, docs/logging.md and applicable status guidance and the corresponding examples and tests.

**Interfaces** Use extensions on the parent and the missing_extension runtime status. Verify the session's catalog using values as parameters. Keep one source file for a shared SQL contract.

- [x] Reproduce accepted malformed declarations and missing propagation with table-driven tests. Validate lists and nested fields while retaining disabled and file rules.
- [x] Exercise absent and present extensions on restricted and unrestricted sessions, role and major exclusion, query counts, file reuse, failed check, failed actual query, cancellation, lease release and next-due retry. Observe each failure before implementing.
- [x] Test explicit status, timestamp and diagnostics. Prevent SQL-authored missing_extension. Show a fixed label on dashboard and standalone without exposing raw status or changing fetching behavior.
- [x] Add the loadable optional example and upgrade and rollback guidance. Run the affected Go suites.

## Acceptance and handoff

The controller runs the integrated checks in tasks.md, confirms review
coverage and records verification and retrospective results. Run
make check-version while the proposal is active. Archive the change,
inspect the synchronized requirements and make one scoped local commit
under the maintainer's authorization. Do not publish.
