## Context

Dynamic panels read verified snapshots that record category membership at each successful collection. Server rendering and local redraws already preserve that membership for stacks.

## Goals / Non-Goals

**Goals** include per-panel selection of independent family lines, snapshot-aware gaps, equivalent server and browser rendering, and compatibility with valid graphs YAML.

**Non-goals** include changes to the collector, SQL, storage, API, rate display and dashboard controls.

## Decisions

### Display selection

Normalize `chart: line` to `FamilyLines` in the graph configuration. Propagate it as a rendering option and as `data-family-lines` on the panel container used by browser-local redraws. Parse `column_chart` under the existing strict Boolean rules first. If `chart: line` and a valid explicit Boolean both appear, return an error naming both fields through the graph loader's existing file and graph context. A valid stack mode retains the current precedence rule for `column_chart`. Reusing the family chart field gives operators a single name for each mode.

### Series geometry

Use the existing dynamic accumulator for verified frames, adaptive plot limits and original-observation statistics. In line mode fitness for plotting depends on the individual readings. Include negative finite readings, and require one observed base type per window. Use the compact-aware value axis with displayed extrema and configured thresholds. Use the same family digest, legend and source constraints across display modes.

Build paths over consecutive frame indexes for each category. The frame sequence contains successful empty snapshots and empty display intervals, so a category that is absent from a frame cannot have a continuous path across it. Use the named line stroke, interpolation and gradient fill for each run, with a small stroke mark for single points. Use the same per-panel gradient identifiers and opacity scaling as named lines. Inspection uses the existing per-frame hit bounds and groups the actual readings for that frame. Keep bounded rendering and cancellation checks when walking the frames and assembling SVG.

### Browser redraws

Use the panel attribute when rebuilding from verified original coverage. Use the browser's named line path helper and the existing family colors, legend, axis, thresholds and inspection geometry. The local coverage format is bounded by the raw limits, so an interval display uses the existing fetch path to obtain exact data on zoom. Focused chart requests use the same graph config and panel template.

## Risks / Trade-offs

- Exact raw gaps are easy to lose when observations are grouped by category. Use the common frame indexes in both renderers and verify a three-frame disappearance and return at the same value.
- Coincident readings still need inspectable values. Bind hits to frame timestamps or interval bounds and give the shared tooltip all visible observations at that instant.
- The feature adds one display mode. Keep the stack renderer and the named-series path scoped to their current data and requirements.

## Migration Plan

Upgrade `yama-web` and set `chart: line` on a selected family graph. Remove that setting or select an existing stacked mode to return to the previous display. Restore an existing chart setting before rolling back to an older binary.

## Open Questions

The intent and exploration resolved the display selection and missing-observation rules. Implementation details follow the current rendering conventions.
