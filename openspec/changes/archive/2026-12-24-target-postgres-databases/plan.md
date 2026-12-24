# Per-job database selection Implementation Plan

**Goal** Collect database-local readings under one source and connection ceiling without mixing histories.

**Architecture** One integrated task links strict YAML to the supervised session pool, role admission, per-job diagnostics and durable history ownership.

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

Ensure the login guard, session verification, diagnostics, global ceiling and default semantics survive target switching. Reject retargeting of any retained scalar, child, status or snapshot without logging private data.

## Task 1: Per-job database selection

**Files** internal/config, internal/postgres, internal/collect, internal/store, cmd/yama, README.md, docs/metrics.md, docs/agent.md, docs/logging.md and applicable storage guidance and the corresponding examples and tests.

**Interfaces** Use optional top-level database and preserve existing output names under the anchor source. Verify the actual session for each database. See design.md.

- [x] Start with failed validation and propagation tests for database including null, disabled jobs, variants and nested fields. Implement the strict option and rerun.
- [x] Drive routing, cleanup and connection handling with failing tests. Cover one and multiple slots, cancellation, replacements, restricted jobs, session setup, failure isolation and reporting. Keep anchor login and recovery tests green.
- [x] Test durable name protection across default and targeted observations, active and sealed history, restarts and source changes. Implement registration before collection and API service, including safe errors.
- [x] Update examples and minimum-version, privilege, operator and rollback guidance. Check the relevant packages and documentation examples.

## Acceptance and handoff

The controller runs the integrated checks in tasks.md, confirms review
coverage and records verification and retrospective results. Run
make check-version while the proposal is active. Archive the change,
inspect the synchronized requirements and make one scoped local commit
under the maintainer's authorization. Do not publish.
