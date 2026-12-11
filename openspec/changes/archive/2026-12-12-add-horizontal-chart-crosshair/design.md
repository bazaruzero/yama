## Context

The existing hover path selects a reading from SVG hit regions and places a vertical guide at its time. Both the server and the browser draw charts. The standalone layout can transform the plot independently of its labels. Panel replacement and resize already re-evaluate inspection using the stored screen pointer.

## Goals / Non-Goals

- **Goal** Display one matching horizontal guide at the actual pointer height across the inspected plot. Preserve the sample or interval time and readings.
- **Non-goals** Pointer-value labels, a new control, a new dependency or a configuration migration.

## Decisions

- Create the horizontal line beside the vertical line in the same SVG plot group during inspection. Use the chart's plot edges for its endpoints and share the vertical line's CSS for its paint. Keep the line decorative and exclude it from pointer hit testing.
- Convert screen coordinates with the plot's current SVG transform. Update the horizontal line on each pointer inspection, including when the hit region and tooltip readings stay the same. Reuse the plot projection for drag coordinates.
- Clear the horizontal line with sample inspection. Keyboard focus and touch can continue to inspect threshold details without creating a hover guide. The existing pointer restoration path handles replacement, window resize, scroll and zoom.
- A scrollable tooltip keeps its reading anchor. Use the current pointer position to check whether the guides should be visible when the pointer is over that tooltip. Apply the same check during scroll and refresh restoration.

## Risks / Trade-offs

Caching pointer height against the inspected reading can freeze the line within one hit region. Test vertical motion within a single region. Standalone reflow uses a transformed plot group. Verify endpoints and height in screen coordinates on the resized chart, through a fragment replacement and after zoom.

## Migration Plan

Deploy the updated `yama-web` binary. Version the changed embedded stylesheet and script so a loaded page requests the matching assets.
