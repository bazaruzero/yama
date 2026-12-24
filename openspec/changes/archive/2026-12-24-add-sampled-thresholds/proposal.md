## Why

A changing freeze setting should explain past XID ages without consuming
a database series or using the current value for earlier observations.

## What Changes

- Accept a gauge metric as an alternative to a fixed reference value.
- Read source-verified setting history including sparse boundary state.
- Draw and inspect historical steps independently of chart series.

## Non-Goals

No interpolation, new storage format, graph-triggered PostgreSQL work,
expression language or change to collection schedules.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ui-config` — accept one threshold source, static or sampled.
- `web-dashboard` — resolve, draw and inspect sampled gauge references.
- `project-documentation` — explain sparse settings, source verification and XID examples.

## Impact

Version impact: minor

The new graph field is optional. Existing literals, HTTP APIs and JSON,
CLI flags, storage and metric meanings are unchanged. A new gauge needs
history collected before it can explain a past window. The shared version advances from 0.22.0 to 0.23.0.
No new third-party dependency is needed.
