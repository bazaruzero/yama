## Why

A DBA running a local agent on each PostgreSQL host needs one metrics file
that remains safe across promotion and restart as a standby. Calling a
role-specific function on the wrong host creates repeated statement errors
and obscures real collection failures. A PostgreSQL upgrade can also move a
statistic to a different view while the metric stays the same.

## What Changes

- Add an optional top-level `role` selector to each SQL job. Accept
  `master`, `replica` and `any` (the default). Validate even disabled jobs.
- Accept `pg_version` as an alternative to a single `query`. Choose one
  inline or file query by inclusive PostgreSQL major version range.
- Share a live PostgreSQL recovery check when restricted jobs are due.
  Reevaluate queued work, protect new sessions and invalidate stale decisions.
- Suspend ineligible parents without writing samples. Report selection changes
  and grouped check failures. Explain the existing Suspended series.
- Show selectors in the metrics template and sandbox. Demonstrate the existing
  `zstd-1` compression option in their associated agent configurations.
- Show the last master WAL position, replica replay pause requests and
  checkpoint write time in the graph template and main sandbox dashboard.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` adds strict role and version selectors and extends SQL file validation.
- `metric-collection` changes scheduled eligibility and adds live role checks,
  invalidation and health rules.
- `agent-logging` adds selection and role check incident events.
- `web-dashboard` clarifies the existing Metric Health help.
- `project-documentation` adds operator instructions and examples.

## Non-Goals

No role-specific output overrides, automatic SQL classification,
server discovery, cross-host routing or automatic panel visibility changes.

## Impact

Version impact: minor

This adds optional YAML fields. Existing files keep their scheduling and
metric semantics. HTTP routes and JSON, CLI flags, source identity, history
formats, emitted types and units remain compatible. Both binaries move from
0.17.1 to 0.18.0. Use agent 0.18.0 or later before adding either field. No new
dependencies or changes to dashboard diagnostics are required.
