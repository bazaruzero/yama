## Why

DBAs comparing PostgreSQL charts see rows of routine status, coverage
and calculation text. The next plot starts at a different height and
a poll failure has the same visual weight as a healthy observation.

## What Changes

- Put diagnostic details and aggregate or ranking explanations in the
  existing title popover on dashboard and standalone charts.
- Mark incomplete coverage and failures with compact, accessible
  warning and error indicators. Explain disabled checksums in empty plots.
- Keep layout stable and the details synchronized through range changes,
  body refreshes, failures and recovery. Document the interactions.

## Non-Goals

No new collection, configuration, alerting, API, table behavior,
chart calculations or logging changes. Preserve agent and history limits.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` — present chart context and dated diagnostics on demand, with visible attention states.
- `project-documentation` — guide operators through status, coverage and chart details.

## Impact

Version impact: minor

This adds a compatible dashboard interaction. HTTP routes, JSON,
YAML, CLI flags, storage, metric semantics and collection remain unchanged.
No migration or new agent is required. The shared version advances from 0.31.0 to 0.32.0.
No new third-party dependency is needed.
