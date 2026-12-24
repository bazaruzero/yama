# Availability evidence for optional families Implementation Plan

**Goal** Distinguish positive evidence of unavailability from measured zero or a missing observation.

**Architecture** One end-to-end task connects group validation and scheduler decisions to existing source-scoped text storage and the optional graph binding. Reuse the atomic group writer and verified latest endpoint.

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

Keep required outputs strict. Test disabled checksums, successful empty and actual zero separately. Protect unrelated outputs and distinguish partial access. Never label a past selection with a future status. No scheduler lock during storage work and no new probes or sensitive logging.

## Task 1: Availability evidence for optional families

**Files** internal/config, internal/postgres/group.go, internal/collect and related store tests, internal/web/{config,server,agent,chart}, templates, assets, examples and tests, README.md, docs/metrics.md, docs/graphs.md, docs/charts.md and the affected diagnostic and development guides and the corresponding examples and tests.

**Interfaces** Bind `status_metric: checksum_status` on a dynamic group output to a declared sibling of type text. Pair with the same status_metric on the PostgreSQL family graph. Use the closed codes in design.md. Keep optionality explicit through JSONB {} plus a reason. Required aliases, types and null rules remain strict.

- [x] Add failing validation cases for missing, shared and inappropriate bindings, disabled groups, unsupported payload and status combinations. Implement and rerun go test ./internal/config ./internal/postgres with targeted filters.
- [x] Test a valid peer with an unavailable family, zero, successful empty, permission-limited data, rollback on invalid required fields, and state recovery. Use ordinary group storage and verify source isolation.
- [x] Test known and unknown version and role states, failed SQL including 42501, error handling, cancellation and a later success. Implement bounded diagnostic publication and verify no synthetic jobs, spurious recovery or disclosure. Run focused collection tests and race checks.
- [x] Test graph validation, selected cutoff, unknown and malicious statuses, source conflict, failed status read and a dated explanation even with no data. Reuse SourceLatest with verified source and deadline. Ensure fresh reads on range changes. Run affected Go packages.
- [x] Add a Chrome regression and observe failure on the previous binary, then implement and rebuild. Verify dashboard and standalone, zoom, Reset and refresh. Update guides and reusable query examples and run their tests. The controller owns the local template.

## Acceptance and handoff

The controller runs the integrated checks in tasks.md, confirms review
coverage and records verification and retrospective results. Run
make check-version while the proposal is active. Archive the change,
inspect the synchronized requirements and make one scoped local commit
under the maintainer's authorization. Do not publish.
