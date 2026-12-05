## Why

Dragging across a chart currently fetches the selected period even when the browser already holds every original observation. For a DBA investigating an incident, that adds unnecessary latency. Reusing proven complete samples can show the same chart and statistics immediately while retaining the existing fetch path whenever completeness is uncertain.

## What Changes

**Panel-local drag zoom**
- From: every accepted drag fetches the selected period.
- To: redraw locally when all visible series have complete original samples for the selected inclusive bounds; otherwise fetch as before.
- Reason: avoid retrieving data already available without inventing missing detail.
- Impact: non-breaking UI optimization. The URL, history, panel overrides, series visibility, and refresh behavior remain compatible.

Successful panel responses will identify complete sample coverage explicitly. Local redraws recalculate chart scale, summaries, and hover targets, including the normal empty state, while retaining the last successful fetch time. Reset will fetch a fresh original range, as the operator selected.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard`: revise Panel-local drag zoom for complete-sample reuse, conservative fallback, freshness, and fresh Reset.

## Non-Goals

No multi-range cache, extra hidden-series fetches, new controls, chart redesign, agent API changes, YAML fields, CLI flags, storage changes, runtime dependencies, or external assets.

## Impact

The affected code is the web chart renderer's coverage payload, panel view/template, embedded assets, and browser zoom handling. Go HTTP tests and real-browser regressions will cover the response boundary and observable behavior. The existing agent API is sufficient and its JSON shape is unchanged. Deployment still replaces only the standalone `yama-web` binary.
