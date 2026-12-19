## Why

A DBA trying to select the beginning or end of a chart loses the entire
selection if the mouse moves past the edge. This makes it hard to zoom
to the full extent of a spike without cutting off some of its readings.

## What Changes

- Keep a mouse selection visible up to the first or last displayed instant
  when the pointer leaves the plot. Only horizontal movement matters once
  the selection starts. Moving back adjusts the selection as usual.
- Apply the indicated period on release, including outside the plot.
  Keep Escape and the eight-pixel minimum on the visible selection.
- Explain this behavior in the dashboard guides and graph example.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` changes the existing panel-local drag zoom requirement
  for a drag in either direction on the dashboard or a standalone chart.

## Non-goals

No changes to hover, input devices, range sharing, Reset, graph units,
collection, data retrieval or rendering of the readings.

## Impact

Version impact: patch

The baseline `make test` passed at 0.11.0. This compatible interaction fix
targets 0.11.1 for both programs. HTTP routes, JSON, links, YAML, CLI flags,
storage and metric semantics stay unchanged. The embedded dashboard script,
its asset revision, tests and guidance change. No new dependencies or
agent version requirements apply. Diagnostics for both programs, including
cancellation and incident reporting, stay unchanged.
