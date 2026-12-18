## Why

A DBA investigating a past failover needs the role and version known at
the end of the incident. Numeric charts omit text and can show empty
windows between changes. Loading an entire busy month to inspect a few
recent readings can transfer hundreds of thousands of records.

## What Changes

- Add a full-width `format: table` panel to `graphs.yaml` for named text,
  gauge, counter and multi child readings, with table-only `display_name`.
- Support Boolean `category: false` for charts and tables above all collapsible sections.
- Show the last stored value through the panel end and its original time.
- Open a right-hand drawer on demand with fixed bounds, opening and closing
  state and all stored observations in pages of 25, newest first.
- Add a bounded, source-checked v1 scalar history read. Keep existing
  clients and the default chart view working unchanged.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `metric-storage` adds bounded reverse reads across scalar kinds.
- `metric-api` adds paged scalar history for a fixed window.
- `ui-config` supports ungrouped panels and validates table-only fields.
- `web-dashboard` adds ungrouped panels, table snapshots, drawer navigation and request diagnostics.
- `project-documentation` adds table setup, investigation and upgrade guidance.

## Impact

Version impact: minor

Baseline `make test` passed on main at 0.6.0. Both binaries advance to
0.7.0. Boolean `false` was previously rejected for `category`, so
the new opt-out preserves every valid YAML category name. Existing
routes and JSON, CLI options, storage encodings, polling intervals
and metric semantics are unchanged. Before downgrading, remove the
new table definitions and any Boolean `category: false` settings.
The overview requires agent 0.6.0 or later.
Paged history requires agent 0.7.0 or later. Reuse safe agent read errors
and dashboard request reporting. No new dependency.

## Non-goals

No changes to collection, chart aliases, dynamic tables, color rules,
aggregation, historical source browsing, retention or release publication.
