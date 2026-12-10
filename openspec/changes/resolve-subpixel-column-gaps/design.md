## Context

The existing filter already renders crowded column interiors without background-colored seams. Its activation heuristic compares the center pitch with two physical pixels. On the operator's chart the center pitch is about 2.36 pixels while the gutter is only 0.38 pixels.

## Decision

Measure the leftmost and rightmost painted rectangle edge of each time column or adjacent-column group in `column-paint.js`. Use the existing scale calculation and enable dense paint for a neighboring pair when its edge gap projects to less than one device pixel. Keep the existing rule for an isolated subpixel mark. A column with no painted rectangles contributes no edge to the comparison.

Split runs at resolvable gaps. When opposing dense runs cover parts of every pixel in a visible gap, retain the original coverage on the display pixel at the gap's midpoint. Restrict alpha saturation to the interior using a filter primitive region and combine it with the source. This keeps the correction inside the dense runs and preserves pointer hit regions. Use the shared filter wherever there is already a clear gap pixel.

## Rollout

Build and restart `yama-web` with the existing graph definition. Version the updated embedded script so the browser fetches the new rule.
