## Why

A cumulative deadlock count tells the DBA little about when an incident
happened. A short burst must remain visible at low chart resolution.

## What Changes

- Add an opt-in delta mode for named counters, multi children and dynamic
  counter families. Reuse the family reset gauge when configured.
- Show observed intervals, sum counts in dense plots and identify gaps.
- Include an example for the Deadlocks panel and check zoom and inspection.

## Non-Goals

No new collection, membership-aware aggregation or inference about a
reset that the source did not report. Leave rates and raw views intact.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ui-config` — validate the mutually exclusive graph transformations.
- `web-dashboard` — derive interval counts and retain coverage through zoom and reduction.
- `project-documentation` — describe event count configuration and interpretation.

## Impact

Version impact: minor

The new graph YAML flag is optional. Existing agent HTTP routes, JSON,
CLI flags, storage, collection schedules and stored counter semantics
are unchanged. Existing dashboards keep their previous defaults. The shared version advances from 0.20.0 to 0.21.0.
No new third-party dependency is needed.
