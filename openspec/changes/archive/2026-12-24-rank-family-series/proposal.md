## Why

Tables, indexes and query identifiers can generate hundreds of lines.
An operator needs the same participants while inspecting the range,
including the real history and gaps of any newly selected member.

## What Changes

- Add optional top results by maximum or mean with a literal label
  filter to PostgreSQL family graphs.
- Choose one set over the entire verified period using calculated
  observations before display reduction. Preserve exact identities and
  clickable visibility, including refresh and standalone charts.
- Provide a reusable PostgreSQL table activity example.

## Non-Goals

No new collection process, SQL text keys, per-timestamp rank slots,
programmatic expression language or changes to the default dashboard.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ui-config` — validate range ranking and literal label filters.
- `web-dashboard` — rank verified members and preserve interaction and rendering rules.
- `project-documentation` — explain stable identities and table, index and query examples.

## Impact

Version impact: minor

Ranking is opt-in on the dashboard. Agent YAML, stored observations,
HTTP routes, JSON, CLI and storage are unchanged. Existing graph settings
and legend behavior remain available. Remove rank before downgrading. The shared version advances from 0.26.0 to 0.27.0.
No new third-party dependency is needed.
