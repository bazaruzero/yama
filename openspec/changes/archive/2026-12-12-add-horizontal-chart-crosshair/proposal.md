## Why

A DBA can locate the time of an inspected reading using the vertical dashed guide. A matching horizontal guide helps trace the cursor's level to the value axis and compare that level across the plot.

## What Changes

- Add a horizontal dashed guide that follows the pointer's height while a sample or interval is being inspected.
- Use the same line style as the vertical guide. Display both within the plot on dashboard panels and standalone charts.
- Keep the vertical guide aligned to the sample timestamp or interval midpoint. Show observed readings or interval means in the tooltip.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` updates **Chart presentation and inspection** with the horizontal guide's geometry, lifetime and interaction with tooltip and zoom.

## Non-Goals

- A numerical pointer-height readout, a toggle or a graph configuration field.
- Changes to metric data, threshold definitions or zoom selection.

## Impact

Shared browser chart inspection, embedded assets, browser coverage and the dashboard usage documentation. Existing deployments gain the guide with the updated dashboard binary.
