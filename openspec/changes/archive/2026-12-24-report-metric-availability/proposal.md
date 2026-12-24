## Why

A disabled checksum feature, a successful empty result and a failed
query can all appear as an empty graph. Partial size coverage also looks
complete if the collector cannot explain which readings are unavailable.

## What Changes

- Make availability explicit for optional dynamic group outputs through
  a dedicated text status column and a closed set of known states.
- Store observed reasons atomically and record known suspension and
  poll failure metadata independently of measurements.
- Display the last confirmed state at the selected cutoff and the time
  it was recorded. Add checksum and size examples.

## Non-Goals

No guessing causes from silence, nullable required fields, fabricated
samples on suspension, new dashboard probes or unrestricted row text.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` — bind optional dynamic outputs to unique sibling text statuses.
- `metric-collection` — validate states and record version, role and failure evidence.
- `metric-storage` — retain observed statuses atomically in ordinary source history.
- `agent-logging` — keep diagnostic metadata distinct from job accounting.
- `ui-config` — accept a source-bound status reference on family graphs.
- `web-dashboard` — display a dated, verified state without overwriting data.
- `project-documentation` — explain optional outputs, query examples and upgrade steps.

## Impact

Version impact: minor

Opt-in YAML uses the existing text and family APIs, JSON, CLI and storage.
Required groups keep their strict result shape. Existing schedules and
recorded observations keep their meanings. Use new names for status data. The shared version advances from 0.24.0 to 0.25.0.
No new third-party dependency is needed.
