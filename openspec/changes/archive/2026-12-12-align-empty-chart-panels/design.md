## Context

A populated dashboard SVG has a responsive aspect ratio and sits above a collapsed legend. Today a fixed minimum height replaces the SVG for an empty window. The named renderer also omits a lone empty series. The standalone layout resizes its SVG to the available viewport. Local zoom and dynamic filtering can produce empty windows without a server response.

## Goals / Non-Goals

Keep the same plot geometry, time labeling and collapsed row height during every supported state. Keep independent legend disclosure and the distinction between absence, error and zero. Preserve the existing source and cache contracts. Leave the agent, graph schema, chart values and active gestures on populated plots unchanged.

## Decisions

### Empty frame and time bounds

Draw horizontal rules and the existing time axis in an inert SVG with the regular chart coordinates. Reuse the tick formatting, endpoint handling and browser localization of populated plots. Keep the status as readable HTML centered over the grid with sufficient contrast. Do not create a zero-valued series or a numerical Y domain. A distinct frame avoids activating inspection, zoom, thresholds or compact-axis calculations for fabricated data.

Use the exact selected bounds of each server request or local redraw. For first loading or a transport failure without a response, derive the window from the effective picker and view selection, including panel overrides. Keep server-rendered standalone content readable without scripting. Include empty frames in the standalone time-label layout. Reuse existing embedded assets and update their cache keys.

### Legend and state

Use the normal named legend for successful empty results, even for a single series. Preserve the placeholder cells for missing statistics and the existing disclosure preference through redraws. Keep real dynamic entries and recovery actions. Leave an inert gap at the bottom of a dashboard plot without entries. An empty divider or a fake series would invite a useless action. Keep the established loading, error and source-verification messages and freshness behavior. Only successful responses can advance freshness.

### Row sizing

Size the plot like its populated counterpart. Balance wrapping headers between the two cards of a wide row and reserve the same space below each plot for a collapsed legend or its gap. Expanded tables grow independently. Stretching whole cards to the tallest legend would create unwanted empty space. Reset row balancing when stacking panels and recalculate when sizing or header content changes. Keep dashboard alignment local to a category. Use the regular flexible standalone sizing without a disclosure spacer.

## Risks / Trade-offs

- Different local and fetched views could disagree. Check both render paths, including rate graphs, fixed dates, rolling overrides, dynamic filtering and empty zoom.
- Long titles and notices can wrap. Measure the rendered cards and axes around the breakpoint and on a phone. Keep actions accessible without masking labels.
- A placeholder could look like a successful result. Keep history, source checks, cancellation, cache eligibility and timeouts independent of drawing. This change adds no background requests, configuration, worker or shutdown path.

## Migration Plan

Rebuild and restart the web binary and reload the page. Existing configuration and data stay valid. Rollback uses the previous binary.

## Open Questions

None for Apply. Operator testing precedes final verification, archive and the single commit.
