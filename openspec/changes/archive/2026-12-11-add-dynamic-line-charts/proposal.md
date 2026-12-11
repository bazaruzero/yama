## Why

DBAs need to follow the measured value of each dynamic category over time. For example, when several PostgreSQL users hold sessions, independent lines make each user's count and changes in rank directly visible.

## What Changes

- Accept `chart: line` on a graph that references a dynamic `family`. Existing YAML continues to select its current display mode. Conflicting explicit display settings fail at startup.
- Plot each category at its own reading or interval mean with the gradient fill used on named lines. Preserve the semantics of absent categories, successful empty snapshots, actual zeros and isolated readings.
- Carry the line mode through dashboard and standalone chart operations, including refresh, selection, local zoom and data fetches.

## Capabilities

### New Capabilities

### Modified Capabilities

- `ui-config` accepts and validates the new family display setting.
- `web-dashboard` defines independent family lines and extends the existing rules for chart resolution, inspection, opacity and thresholds to those lines.

## Impact

The change is additive in `yama-web`. It uses existing dynamic snapshots, configuration loading, SVG output, embedded JavaScript and browser test fixtures. Deploy the dashboard binary to use the new mode with previously collected family history.

## Non-goals

Collector, SQL configuration, storage, agent API, calculation of rates and in-browser mode selection are outside the scope.
