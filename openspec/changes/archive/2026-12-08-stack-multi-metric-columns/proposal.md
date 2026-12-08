## Why

A DBA uses a multi query to show how CPU, IO, and Lock readings contribute to a total at one sampling time. Adjacent bars show each series independently. A shared stacked column makes the total and each contribution visible together, as on a dynamic wait chart.

## What Changes

- Use a stacked column at each timestamp for a column panel containing two or more named series with the same multi parent naming convention.
- Put the first listed series at the bottom and add the others in configuration order. Preserve colors, exact sample times, and individual values in the legend and tooltip.
- Use the same stacking on the main dashboard, focused charts, refresh, and covered browser-local zoom.
- Omit the visible marker for recorded zeros in stacked columns. Keep zeros available in hover readings and summaries.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ui-config` defines how a graph identifies a named multi group from its series list.
- `web-dashboard` defines the stacked column and its handling of missing readings and invalid totals.

## Non-Goals

Explicit segment numbering, type discovery from the agent, and changes to dynamic category order are outside this change.

## Impact

Existing graphs remain valid. Column panels following the shared parent convention adopt stacked columns when running the updated frontend. This change builds on `configure-metric-series-colors`. Synchronize the color delta first so the dashboard requirement retains both behaviors.
