# Keep a time selection at the plot edges

Starting point on main was `5326954aa8efef5667d39af106cf05a249f3c179`
(0.11.0). The checkout matched origin/main. The baseline Go suite passed.

A DBA selecting a spike at the start or end of the visible period can easily
move a few pixels too far. In Chrome, moving ten pixels past the left edge
or twelve past the right reduced a visible selection to zero width. Moving
back restored it. Releasing outside left the URL and period untouched.
The current zoom requirement and browser test explicitly expect cancellation.

## What should happen at the edge?

Start inside the plot with the primary mouse button. Keep the start fixed.
Moving beyond the first or last instant should show a selection up to that
exact instant. Returning inside should move the endpoint again. Release
should apply the interval once, using the usual shared dashboard or
independent chart behavior. Keep Escape and the eight-pixel minimum.

## Approaches

- Keeping the last position seen inside the plot would preserve the band,
  but a fast mouse movement could miss the edge by many seconds.
- Allowing only horizontal overflow would preserve the previous way to
  cancel above and below the plot. Diagonal movements near a corner could
  still lose a selection.
- Tracking the horizontal position throughout a captured drag would keep
  the selection stable even at a corner. Limit the endpoint to the visible
  time range and let Escape cancel. Measure the minimum width inside the
  plot so moving farther outside cannot enlarge a tiny selection.

## Decision

The maintainer approved the third option for dashboard and standalone
charts. Vertical movement has no effect once the drag starts. The shared
hover and drag-start checks must still exclude labels and margins.
Handle the optional unit label in its own change after review and
completion of this fix.
