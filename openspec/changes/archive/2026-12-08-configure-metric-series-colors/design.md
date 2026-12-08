## Context

The graph loader currently parses series references into an ordered list of names. The frontend uses that order for requests, selection, and rendering. The Go and browser renderers each carry a copy of the same palette. Dynamic chart categories use a separate color assignment.

## Goals

Let an operator set a color for each named series in each panel. Apply the same color on the server and in the browser. Preserve existing graph syntax, chart layout, and palette positions.

## Decisions

1. Keep the ordered `Graph.Metric` names. Normalize a scalar override and list entry overrides to `Graph.MetricColors`, keyed by the full series name. A graph-level override is valid only on the scalar form. A list can mix strings and objects, including a single object. This keeps the structural changes local to the graph loader and binds the color to the named entry when its position changes.
2. Run strict YAML decoding on graph fields, then check the graph form and metric entries. Validate entry keys, names, and `color_hex` values before registering the graph. Reject duplicate entries even if one is a string and one an object. Check that a color is a string with one hash and exactly six ASCII hexadecimal digits. Omitting it leaves no override. Errors from the graph loader include the file and the relevant graph or YAML field. Malformed objects identify their list position. The loader needs no agent connection.
3. Pass the override to `chart.Series.ColorHex`. Resolve the effective color in Go from the override or its original configured palette position. Use it for server SVG and legend markup and include it as `color` for every series in the internal zoom payload. The browser checks the same hex format before applying a payload color. A missing or malformed color makes local coverage unusable and selects the existing server-fetch path. Tooltip markers continue reading their color from the matching legend item.

## Risks and trade-offs

- Mixed entry types make a one-series override convenient. Strict nested field validation catches misspellings, duplicates, and misplaced options.
- Server and browser data use the same resolved colors, including for hidden and empty series. This keeps the palette stable when visibility or the time range changes.
- The agent's public API is independent of the embedded panel payload. Older or incompatible payloads can still use fetched zoom.

## Migration

Keep existing graph files as written. To use overrides, upgrade `yama-web` before adding the new fields. Removing the overrides restores the palette for the affected series. For a rollback to the older binary, restore any edited list entries to the original string syntax.
