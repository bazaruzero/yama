## Context

The screenshot uses device pixels. `getBoundingClientRect()` gives a grid coordinate in CSS pixels, and a stroke can cover neighboring raster rows. The first grid element in DOM order is the baseline.

## Decisions

- Use the rendered line bounds, stroke width and device pixel ratio to select a small strip of physical pixel rows with room for antialiasing. Sample several X coordinates inside the column band.
- Pick an exposed grid line from its position above the column plot. Read both strips with the lines visible and hidden at identical coordinates. Restore the line presentation after capture.
- Compare the grid signal for omitted, half, zero and full opacity. Exercise the original and quarter-pixel-shifted layouts at both device scales. Keep the existing fill color and gap comparisons, including comparisons at matching X coordinates for adjacent series.
