## Context

Named-series responses contain timestamps and values. The PostgreSQL source is verified before the chart or its browser-local sample cache is established. The server renders the initial view and every fetched panel fragment. The browser reuses complete original readings for covered zooms.

## Goals

Deliver a per-graph rate setting for named counters and the existing named chart types. Use the same range and reset rules for the server renderer and browser zoom. Preserve the graph's chart type, series colors, threshold semantics, and source attribution.

## Decisions

- Follow the existing strict graph validation for optional Booleans. Accept `rate: false` on either graph form and require `metric` for `rate: true`. Treat type selection as a declaration by the DBA. Report invalid local configuration with the file, graph, and field.
- Clip each named series to the effective inclusive range before deriving rates. Record the timestamps of discontinuities and pass valid rates to the existing chart resolution and stacking paths. In averaged line views, check for resets across the plotted interval centers and the original rates contributing to adjacent intervals.
- Build summaries from valid rates pre-aggregation. A latest reading with an undefined rate leaves the current slot empty of a numeric value. Preserve full decimal precision for inspection of individual rates so a small rate stays distinguishable from zero. Label inspected and summarized rates in units per second.
- Keep original samples in the bounded zoom payload and include the chart's opt-in mode. Apply the same derivation after the browser clips a locally reused period. An interval-only view or missing complete original coverage uses the existing fetch path. Source changes use the established invalidation rules.

## Risks and trade-offs

The first reading inside each effective range establishes a baseline. Consequently, selecting a narrower period can remove a rate shown at its first reading in a wider period. Exact sample timestamps, a finite-rate check, and server/browser comparison tests guard the calculation.

## Migration

Deploy the frontend and enable `rate: true` on selected counter graphs. To return to cumulative display, remove the field or set it to `false` and restart `yama-web`.
