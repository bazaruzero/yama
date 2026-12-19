## Why

A chart value of 50 can mean 50 percent, 50 sessions or 50 calls per
second. Operators need a quick way to identify the scale of a chart
without opening its description or repeating the unit at every tick.

## What Changes

- Accept an optional free-form string named `unit` on each chart in a
  graphs file. An absent or blank string keeps the current appearance.
- Show the text vertically to the left of the Y-axis numbers in dashboard
  and standalone charts, including after zoom, refresh and compact mode
  changes.
- Document the field and demonstrate it on two existing sandbox charts.
  Show `%` only on the Connection Utilization axis and `tx/sec` on
  Transaction Rate.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ui-config` adds the optional chart unit and its validation rules.
- `web-dashboard` adds the placement and persistence of unit text and
  updates the compact Y-axis requirement to allow that independent label.

## Non-goals

No automatic units, per-series settings, table captions, value conversion,
new controls or changes to title rendering, legends, tooltips or rate calculations.

## Impact

Version impact: minor

The baseline `make test` passed on 0.11.1. A backward-compatible addition
to chart YAML targets 0.12.0 for both binaries. Existing files remain
valid. Only yama-web needs an update to use the new field. HTTP routes,
JSON, URLs, CLI flags, storage and metric semantics are unchanged.

The graph loader, panel rendering, embedded assets, tests, examples
and guides change. No new dependencies are required. Both binaries keep
their logging behavior. The dashboard uses existing safe startup errors
for invalid configuration.
