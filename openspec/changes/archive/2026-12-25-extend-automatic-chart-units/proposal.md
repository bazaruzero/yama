## Why

DBAs comparing named PostgreSQL inputs or looking at a stack currently
have to choose a fixed scale or switch to a different graph. They need
a readable common scale when isolating series and changing the time range.

## What Changes

- Allow automatic IEC bytes, SI bytes and duration units on multiple
  named lines, single or adjacent columns, stacked columns and stacked areas.
- Scale stack geometry, legends, thresholds and inspection together.
- Add checked examples to both sets of public configurations and
  describe selection, compatibility and rollback in the guides.

## Non-Goals

No changes to the API, collection or storage, unit inference, mixed
dimensions, ratio support, standalone precision rules, OS charts, tables,
signed stacking or default polling.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ui-config` accepts automatic conversions across PostgreSQL chart forms.
- `web-dashboard` selects one scale for a comparison or stack.
- `project-documentation` describes multi-series choices and examples.

## Impact

Version impact: minor

This is additive YAML support in both programs, from 0.34.0 to 0.35.0.
Existing configurations retain their meanings. HTTP routes and JSON,
CLI flags, on-disk data, metric semantics and dependencies are unchanged.
