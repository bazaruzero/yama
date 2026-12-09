## Context

`yama-web` validates `graphs.yaml` during startup. Go renders the dashboard, standalone charts and fetched panel fragments. The browser can redraw many ranges and dynamic series selections from verified readings in memory.

## Goals and scope

Add optional visual reference lines for an individual panel. Use the common Y axis and preserve the existing interpretation of metric data, including the relationship between stacked values and their total.

## Decisions

**Validate at startup.** Decode `thresholds` as a sequence of mappings in the graph parser. Keep the field's presence and YAML types during validation so a string, Boolean or null cannot become a number. A present color uses the same format as the series color. Report the file, graph and one-based entry number for entry errors. Use a gray dashed stroke by default.

**Share the graph config across render paths.** Pass the validated list through chart options for all Go renders. Supply the same list as escaped JSON on the stable panel for browser-local renders. The renderers widen the data bounds with the threshold values before applying the existing axis rounding and headroom. Use the existing fit for long tick captions. Draw each line from the left to the right edge of the plot at the value projected by that axis. Paint thresholds as a separate SVG group so plot opacity applies only to measurements. Keep the threshold positions part of the plot when the standalone chart reflows.

**Show details in the plot's tooltip.** Geometric proximity in screen pixels makes a dashed gap as easy to inspect as a painted dash. The lines allow pointer events to reach sample hit areas and zoom handlers. Where both a threshold and a sample are inspected, the tooltip shows both readings. Coincident lines share the hover tooltip. Keyboard focus can inspect each line, and touch can inspect a line and dismiss its detail with a tap elsewhere. Escape closes the threshold detail. Focus handling keeps the active line reachable across panel refreshes.

## Trade-offs

A distant level can compress the vertical changes seen in a short interval. Including it keeps the remaining margin visible. Put its name and value in the tooltip so narrow panels keep their full plot width. Charts with an empty or unavailable interval use the corresponding panel message.

## Migration

Use the new binary and edit the relevant graph, then restart `yama-web` to load the file. Removing the field restores the ordinary data-only scale.
