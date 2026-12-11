## Context

The named metric legend in Go and the local zoom renderer in JavaScript both restrict extrema to one visible series. The arithmetic mean already uses each series' selected observations. The table correctly presents unavailable readings as dashes.

## Goals / Non-Goals

Provide independent Min, Max and Mean for every visible named series with usable observations. Keep the existing mean definition, rate derivation, precision, hidden selections and dynamic family behavior. No new settings or requests are needed.

## Decisions

Use the named legend's inputs after window clipping and rate derivation and before display averaging. Remove the series-count condition on extrema in both renderers. A geometry-based calculation would mix stack totals or lose interval peaks. Keep the compensated mean and final formatting. A reset can leave a missing current rate while earlier valid rates still supply all three statistics.

Both named stacked columns and named lines or adjacent columns share these legend paths. Keep presentation and calculation separate. Bump the embedded zoom script version so the same deployment serves matching calculations.

## Risks / Trade-offs

Check zeros, absent observations, negative values, resets and data outside the selection. A hidden series remains selectable without fetching its statistics. The existing empty and error states, timeouts and shutdown behavior are unchanged.

## Migration Plan

Deploy the rebuilt WebUI and reload open pages. The prior executable restores the former behavior. No agent, storage or YAML migration is required.

## Open Questions

None.
