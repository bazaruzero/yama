## Why

Operators need to see the remaining margin before a metric reaches a level that requires attention. For example, a DBA watching connection utilization should be able to compare the latest reading and recent peaks with an 80 percent warning threshold, including during a quiet interval.

## What Changes

- Set horizontal reference lines with an optional `thresholds` list on a graph in `graphs.yaml`. Set each line's value and optionally its label, hex color and stroke style.
- Fit the plot to the visible data and the configured levels. Reveal threshold details on hover, keyboard focus or touch. Use the plot width for data and reference lines.
- Support named and dynamic displays on the dashboard and standalone chart through refreshes and zoom.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ui-config` gains a requirement for validating optional per-graph thresholds.
- `web-dashboard` gains a requirement for displaying and inspecting horizontal reference lines.

## Impact

This change covers frontend configuration, the SVG renderers and the chart tooltip. Existing graph configs load with the default plot behavior. Threshold crossings are visual guides. The README and example graph config describe the new fields.
