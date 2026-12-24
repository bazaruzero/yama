## Why

A versioned SQL file may depend on an optional extension available
in only some databases. A DBA needs to reuse that file and its result
contract across schedules without repeatedly sending incompatible SQL
or mistaking missing prerequisites for measured zero.

## What Changes

- Let a job declare a list of PostgreSQL extensions.
- Check installation on its selected session after role and version
  selection and before dispatching the configured query.
- Record confirmed missing extensions separately from query and
  permission errors. Recheck on subsequent due polls.

## Non-Goals

No automatic installation, grants, extension version ordering, schema
search, changes to SQL files at runtime, per-graph checks or fallback
between incompatible result formats.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` — declare shared prerequisites per parent.
- `metric-collection` — guard each eligible poll on the correct database session.
- `agent-logging` — retain safe per-job diagnostics for a missing requirement.
- `web-dashboard` — show the confirmed missing extension state on bound panels.
- `project-documentation` — explain file reuse, cost, privileges and recovery.

## Impact

Version impact: minor

Existing jobs, files, schedules, variant selection and raw histories
are unchanged. The new YAML field and status reason are opt-in. Use the
updated dashboard for its new status label. Keep the existing HTTP
routes, JSON types, CLI, on-disk formats and original metric meanings. The shared version advances from 0.29.0 to 0.30.0.
No new third-party dependency is needed.
