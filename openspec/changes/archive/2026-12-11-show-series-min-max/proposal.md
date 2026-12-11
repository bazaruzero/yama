## Why

An operator comparing several named series sees a current value and mean but cannot compare their minima and maxima without isolating one series at a time. This affects counter rates as well as sampled values such as wait counts.

## What Changes

- Show each visible named series' minimum and maximum over the effective panel range, regardless of how many series are selected.
- Check Min, Max and Mean against the same original readings or valid rates before display averaging. Preserve measured zeros and leave missing statistics unavailable.
- Keep the dashboard, standalone chart, refreshed panels and local zoom consistent.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` extends the named legend's range summaries to all visible series.

## Impact

The server-rendered legend, local zoom renderer, regression tests and operator guide change. The agent API, YAML, CLI, storage format, source checks and request count stay unchanged. No new dependencies are required.

## Non-goals

Keep dynamic families, series selection, legend disclosure, rounding, rate calculations, stack geometry and chart resolution unchanged.
