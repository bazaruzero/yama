## Why

One extra database can invalidate all outputs of a group and hide the
instance totals. Operators need an explicit selection, an accurate
omission count and an unchanged ceiling on the retained observations.

## What Changes

- Declare a member limit with a companion omission gauge for grouped
  families. Validate the entire observation before publishing.
- Keep totals over all eligible rows. Select consistent members in SQL
  and show recorded omissions for the inspected range of a family chart.
- Add a PostgreSQL example and an upgrade path from a standalone query.

## Non-Goals

No relaxed history budgets, silent truncation, unbounded sorting in the
collector, additional database jobs, or presentation ranking.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` — declare dynamic selection bounds and gauge bindings.
- `metric-collection` — validate selected members and count together.
- `ui-config` — bind a family chart to its coverage gauge.
- `web-dashboard` — present bounded source-specific range evidence.
- `project-documentation` — document deterministic selection and the large family example.

## Impact

Version impact: minor

The new YAML fields are opt-in. Existing group and standalone results,
CLI flags, HTTP routes, JSON, Badger formats, schedules and names remain
compatible. Use fresh gauge names and upgrade both binaries before
enabling these options. The shared version advances from 0.25.0 to 0.26.0.
No new third-party dependency is needed.
