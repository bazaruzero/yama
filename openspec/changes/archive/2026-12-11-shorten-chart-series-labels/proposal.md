## Why

Prominent prefix repetition in the legend and sample tooltip makes related PostgreSQL metrics harder to scan. The panel already provides the context for grouped readings such as transactions or wait event types.

## What Changes

- Use the part after the last dot as the display label when a graph configures two or more named series with the same nonempty parent and every series has a nonempty suffix.
- Use those labels in the legend and sample inspection, including their accessible text, on the dashboard and in standalone charts.
- Choose labels from every configured series. The display follows the same rule for full and filtered views, refreshes, and local and fetched zooms.
- Use full names for single and mixed named panels. Display dynamic categories with their recorded names.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` adds a series display label requirement to existing legend and sample inspection behavior.

## Non-Goals

Changes to metric collection, the YAML schema, graph layout, storage, and URL parameters are outside the scope of this change.

## Impact

The dashboard's named series renderer and browser-local redraw carry the display label alongside the existing identity. Agent requests and links use the configured full names.
