## Context
The current renderer emits one circle and title per sample and replaces each panel body on every successful poll.

## Decisions
Keep the plot, bounds, hit geometry and displayed readings server-rendered. Embed UTC timestamps and configured series identity. JavaScript reads the hit target for pointer inspection. Keep hover coordinates in the live page across swaps. Distinguish gradients per panel and series. Use accessible descriptions and a wrapping legend. Document reusable warm-theme CSS tokens.

## Risks and verification
Measure markup bytes for 360 points, exercise flat and sparse data, inspect multi-series overlap and test narrow and wide layouts. Preserve error and recovery paths.

## Inspection and refresh
Go partitions plot space at the midpoints between sample times. Samples sharing a timestamp can share a column, with vertical boundaries based on their plotted values. Each transparent target carries the display text and crosshair position. Browser hit testing selects a target directly, including in the empty space beside the first and last observations. The client keeps only pointer coordinates for refresh restoration.

## Compatibility
Keep the one-hour window and configured polling interval. Each graph uses its own gradient identifiers so a dashboard can contain several charts with overlapping palette positions. Associate legend entries and painted curves with the ordered metrics in the graph configuration, including empty series. The web server continues to produce no-data and connectivity states through the existing panel endpoint.
