# Named metric series colors

The operator approved optional `color_hex` values in `graphs.yaml` and chose the format that keeps a series name and its display settings together. The main use case is giving the outputs of one `multi` query recognizable colors, such as green commits and red rollbacks.

## Approaches considered

- A map from a series name to a color keeps the current list compact and duplicates each overridden name in the map.
- An object with `name` and optional `color_hex` keeps each override next to its series identifier. The operator selected this form for list entries.
- A parallel list of colors is short. Moving or inserting a series can silently associate an override with the wrong series.

## Agreed behavior

- Keep graph-level `color_hex` for the scalar `metric` form. For a metric list, put any override in the series object.
- A custom color applies to the line and its gradient, the series' column, and its legend and tooltip markers. The same series can use different colors in different graphs.
- A missing override leaves the series on the existing palette at its position in the full list. Hiding other series or receiving no data for them keeps that position.
- Dynamic family panels continue to assign category colors at runtime. Reject `color_hex` on a family graph.

## Syntax decisions

Allow plain series names and objects in the same list, so an operator can add one override without rewriting the other entries. Allow a list with one entry and use the entry form to set its color. A top-level color is valid only with a scalar metric. This avoids a precedence rule between a graph value and entry values.

Use quoted `#RRGGBB` strings, with either case for hexadecimal letters. Strict startup validation applies to both forms and uses only the local file. Unknown fields and duplicate names are errors.

## Implementation note

The Go renderer and browser currently compute palette colors independently. Send each series' effective color in the local zoom data to keep both renderers consistent. Preserve chart types and the series point API.
