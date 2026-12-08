## Why

A DBA should be able to recognize the outputs of a PostgreSQL query by color. The dashboard currently assigns colors by list position, so reordering a panel can change what its colors represent. A per-series override lets an operator consistently show commits in green and rollbacks in red.

## What Changes

- Add optional `color_hex` to a scalar metric graph and to named objects in a metric list. Accept ordinary series and individual children of `multi` queries using the same syntax.
- Validate six-digit hexadecimal colors and metric entry fields at startup using the local graph file.
- Use each override for the line, its gradient, the column, and the legend and tooltip markers through refresh, series selection, and zoom.
- Preserve existing graph files and assign the current palette color by configuration position when an entry has no override.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ui-config` adds optional color overrides and validates the new metric entry form.
- `web-dashboard` applies a graph's series colors to server and browser rendering.

## Non-Goals

Chart layout and stacking, dynamic family color overrides, global palette settings, and a browser color picker are outside this change.

## Impact

The change covers the `yama-web` graph loader, chart rendering, embedded local zoom data, tests, and configuration examples. Existing configuration files work with the new frontend as written. The new fields require an updated `yama-web` binary. There are no new dependencies or changes to the agent, its API, or stored data.
