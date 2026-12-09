## Context

The server and local redraw code emit the same SVG classes for plotted marks. Both page views use the shared dashboard template. Panel refresh and local drawing replace content within a persistent panel section.

## Goals / Non-Goals

Apply one graph-level opacity to the data marks in all five layouts. A saved graph definition supplies the value. Per-series styling continues to select the base color through the existing palette and `color_hex`.

## Decisions

1. Store the optional value as `Graph.Transparency *int`. The YAML loader checks the graph name, then checks the supplied node for an integer from 0 through 100 before resolving metric or family details. The existing error wrapper supplies the config path and graph name. An explicit invalid value receives a message naming `transparency` and its allowed range. The existing metric entry decoder reports a misplaced field.
2. Set a numeric CSS custom property on the enclosing panel in `dashboard.tmpl` when the integer is present, including zero. Share it between the server and browser render paths through CSS inheritance. A panel with the field omitted uses existing SVG paint attributes.
3. Set solid bar and stack layer fill opacity from the property. Use element opacity for line strokes, the existing line gradients, and stack sample marks. Keep the plot controls and inspection overlays outside these selectors. Hover uses the configured opacity on columns and the existing highlight when the field is omitted. The same cascade applies after fragment updates or local redraws.

## Risks / Trade-offs

- Applying opacity to the entire SVG would also dim the axes and crosshair. Target the existing series marks and verify computed paint opacity in Chromium.
- An update can replace every painted SVG element. Keep the setting on the persistent section and exercise refresh, local zoom, filtering and the standalone route.

## Migration Plan

Upgrade `yama-web` before adding the optional field. Restart the frontend to reload `graphs.yaml`. Removing the field restores the chart type's default opacity.
