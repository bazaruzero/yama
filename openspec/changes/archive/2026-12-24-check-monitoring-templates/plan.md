# Offline and fixture template validation Implementation Plan

**Goal** Check the actual monitoring files without starting services and explicitly verify selected queries against a read-only database fixture.

**Architecture** The yama CLI selects one check mode before service startup. Reuse the production loaders and PostgreSQL collection contracts with a validation-only destination and rollback.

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

Keep the existing startup path, avoid network in offline mode and avoid service side effects in both. Never give credit for a skipped statement. Reuse production result contracts and show safe errors without private values or untrusted response text.

## Task 1: Offline and fixture template validation

**Files** cmd/yama, internal/postgres and applicable checking, configuration or collection code, README.md, docs/agent.md, docs/metrics.md, docs/graphs.md, docs/logging.md and applicable operator guides and the corresponding examples and tests.

**Interfaces** Use --check-template or --check-fixture on yama with --config, --metrics and --graphs. See design.md for execution, compatibility and diagnostics.

- [x] Write failing CLI tests for both modes, unsafe flag combinations, normal --version and service compatibility. Confirm missing files and invalid YAML fail before connection or filesystem changes.
- [x] Use table-driven tests for declared output names, disabled jobs, scalar, multi, family and records shapes. Include transformations, denominator, gauge threshold, status, omission, reset and unit mismatches. Load tracked examples with their normal SQL directory.
- [x] Prove fixture selection with a test server or focused execution seam, including the correct database and an enforced read-only transaction. Cover cancellation, error rollback, query shape, session release, exclusions and redaction before implementing.
- [x] Add operator commands and a rollback sequence. Validate examples and ordinary startup tests, then run targeted checks and document evidence.

## Acceptance and handoff

The controller runs the integrated checks in tasks.md, confirms review
coverage and records verification and retrospective results. Run
make check-version while the proposal is active. Archive the change,
inspect the synchronized requirements and make one scoped local commit
under the maintainer's authorization. Do not publish.
