## Why

At `transparency: 100`, dragging into an intermediate range can restore the light vertical seams that the opacity fix removed from a wide range. The centers of the red Lock columns can be far enough apart to disable dense paint even though the gap between their edges is too small to resolve cleanly.

## What changes

Use the actual spacing between painted column edges in display pixels to decide whether the existing dense paint applies. Keep meaningful gaps apparent as the user zooms further in.

## Capabilities

- Modified `web-dashboard`, **Chart presentation and inspection**.

## Non-goals

Data selection, time bounds and inspection, graph configuration, and the drag selection indicator.
