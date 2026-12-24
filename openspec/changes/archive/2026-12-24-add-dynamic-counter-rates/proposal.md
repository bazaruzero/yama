## Why

A DBA can already store transactions by database, but a family chart only
shows cumulative values. It cannot show which database is driving the
current transaction rate. A comparison of counter values alone can also
hide a statistics reset during a busy interval.

## What Changes

- Allow `rate: true` on dynamic counter charts, including grouped outputs.
- Accept an optional `reset_family` with per-key reset times in Unix seconds.
  Use existing verified history to suppress intervals containing a known reset.
- Apply per-key rates before chart reduction, drawing and summary calculation.
  Keep local zoom, a fresh fetch and the standalone chart consistent.
- Document the Databases & Workload stacked area and exercise it in the local
  MET-01 template with its existing three queries.

## Non-Goals

No event deltas, changes to named rates, database identity generation,
aggregate corrections, SQL polling, storage changes or new API routes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ui-config` — extend per-graph rate settings and validate reset references.
- `web-dashboard` — extend family plots and define verified rate and reset behavior.
- `project-documentation` — explain configuration, gaps, diagnosis and upgrades.

## Impact

Version impact: minor

The baseline suite passed at 0.19.0. This compatible feature targets 0.20.0
for both binaries. New graph settings are opt-in. Existing YAML, CLI, HTTP
routes and JSON, recorded metric semantics and on-disk formats are unchanged.
Only yama-web needs the new behavior. An agent serving source-bound dynamic
history and the configured families suffices. No new dependency is required.
