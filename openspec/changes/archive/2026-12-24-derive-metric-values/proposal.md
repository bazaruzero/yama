## Why

Stored counters and gauges can answer several questions without another
PostgreSQL poll. Unaligned divisions and a per-member mean can both give
a misleading percentage. Falling gauges need a signed change.

## What Changes

- Add aligned percentages using one counter pair or a sum of compatible
  member contributions. Support division by a total or by both operands added.
- Add a signed gauge change with a bounded lookback and optional time basis.
- Convert stored bytes to decimal display units once and configure precision.

## Non-Goals

No general expressions, automatic recovery of absent history, new SQL poll
per chart or Database Growth panel in the current dashboard.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ui-config` — validate typed calculations, units and precision.
- `web-dashboard` — derive aligned values from original verified observations.
- `project-documentation` — explain the formulas, bounds, unit and migration rules.

## Impact

Version impact: minor

Opt-in graph settings leave previous YAML, HTTP and JSON, CLI flags,
raw history and on-disk storage compatible. Decimal display conversion
requires a byte input. Existing MB observations remain distinct. The shared version advances from 0.23.0 to 0.24.0.
No new third-party dependency is needed.
