## Why

The deployment header divider sits to the right of the gap between the two chart columns. Aligning those boundaries gives a DBA a consistent layout when scanning the monitored database and its charts.

## What Changes

- Give the source and service sections equal width wherever they sit side by side.
- On the two-column dashboard, align the divider with the center of the chart gap as the viewport changes.
- Keep the source visually prominent and retain the existing stacked layout at phone widths.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` updates **Deployment context in chart headers** to define the even split and its alignment with the chart columns.

## Non-Goals

Chart sizing, source discovery and attribution, endpoint formatting, and dashboard controls are outside the scope of this change.

## Impact

The shared dashboard stylesheet and its cache key change. Browser checks cover both views and the README describes the new alignment. The change is compatible with existing deployments and configurations.
