## Context

The server and local zoom draw column marks as separate SVG rectangles. A rectangle can be partly covered by one physical pixel even with `fill-opacity: 1`. The existing CSS remains the source of the configured fill opacity.

## Goals and scope

Use solid series colors in the common interior of densely rendered columns at explicit 100% opacity. Keep shape coordinates, chart resolution, transparent hit regions and overlays in their existing roles. The change is in the embedded `yama-web` renderer.

## Decisions

1. Wrap column paint in a layer shared by named and stacked renderers. Identify graphs with an explicit 100% setting from the enclosing panel. Compose the layer on a transparent surface, then use SVG component transfer in sRGB to saturate occupied alpha. Transparent pixels stay transparent. Placing the filter on the layer combines coverage before the grid enters the result. It avoids horizontal expansion of the marks and preserves very narrow positive readings. Simply widening rectangles left seams in Chrome. Pixel snapping can erase subpixel marks.
2. Select the treatment for a positive-width column rect thinner than one device pixel or neighboring painted columns less than two device pixels apart. Use the column layer's screen transform and current device pixel ratio. Group consecutive dense columns so a narrow outlier does not change the paint of separately spaced columns. Cache column geometry per new SVG and refresh the grouping when the chart is replaced, resized or reprojected, and when device resolution changes. This runs only for the explicit setting.
3. Keep the grid, thresholds and crosshair outside the filtered layer. Preserve transparent hit regions and their positions. Use the existing chart refresh hook for both views and for local redraws.

## Trade-offs

The device grid limits how faithfully any display can show a gap or a change narrower than one pixel. The alpha filter rounds coverage to painted pixels in dense mode and can alter the colors of boundary pixels where series meet. Use a screenshot color tolerance for browser rasterization. The filter region follows the chart geometry and stays limited to the column layer.

## Migration

Deploy the rebuilt `yama-web` binary with the existing graph configuration.
