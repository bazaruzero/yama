## Context

The browser already captures the pointer. The same plot hit test screens
hover, mouse down, movement and release. Outside the plot it returns no
position, which collapses the band and cancels the zoom on release.

## Goals / Non-Goals

Keep a captured selection aligned with the time axis through overshoot,
vertical motion, reversal and release. Keep hover and starting a drag
inside the plot. Preserve the current shared and independent zoom paths,
including their precision, refresh handling and cancellation.

## Decisions

Map screen coordinates through the existing plot surface transform. Keep
the strict two-dimensional test for hover and mouse down. For a captured
drag, constrain the horizontal endpoint to the plot limits on both move
and release. Recalculate from the event so fast movement can reach the
exact boundary even when there was no intermediate event near it. Keeping
only the last in-bounds point would miss that boundary. Ignoring vertical
motion prevents diagonal gestures from failing at corners.

Measure the eight-pixel minimum in screen coordinates after limiting the
endpoint. Feed the ordered plot coordinates to the existing time conversion
and zoom handler. Keep real pointer coordinates for inspection after release.
Update the embedded script revision for existing browser caches.

## Risks / Trade-offs

- An off-plot release used to cancel. Document Escape for cancellation.
- A scaled or reflowed chart can have different plot and screen widths.
  Test both layouts, exact dates, and short selections near the edges.
- If geometry is unavailable, discard the invalid gesture through existing
  cleanup. Preserve capture loss, focus loss and invalidation handling.
  This adds no startup checks, background work, timeouts, requests or
  diagnostics to either binary.

## Migration Plan

Rebuild and restart `yama-web`, then reload the page. The previous binary
restores the previous behavior. No data or settings need migration.

## Open Questions

None.
