## Why

A new database with a reused name can inherit another baseline.
Differencing a stored total can mistake membership changes for work or
hide a reset behind another member's activity.

## What Changes

- Optionally carry a stable source-local identity and generation alongside
  a readable family label and match reset markers on that identity.
- Sum compatible per-member increases or rates and expose partial totals.
- Identify charts backed by precomputed totals with uncertain membership.

## Non-Goals

Do not infer an unavailable PostgreSQL creation time or change the API,
stored records, collection limits, schedules or raw chart defaults.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ui-config` — validate family key, reduction and aggregate warning settings.
- `web-dashboard` — calculate and inspect member changes by stable identity.
- `project-documentation` — document the key convention, limitations and migration.

## Impact

Version impact: minor

Graph configuration is opt-in. CLI flags, HTTP routes and JSON, storage
and existing metric semantics stay compatible. A query adopting the new
key convention needs a matching graph and reset mapping. The shared version advances from 0.21.0 to 0.22.0.
No new third-party dependency is needed.
