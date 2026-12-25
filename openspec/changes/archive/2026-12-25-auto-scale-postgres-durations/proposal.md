## Why

Fixed millisecond labels hide short PostgreSQL waits and make long operations
difficult to compare. A DBA needs one readable unit for the selected data.

## What Changes

- Add an explicit duration conversion for PostgreSQL lines and line families.
- Display the same unit in the plot, summaries, inspection and thresholds.
- Document the settings and provide optional checkpoint examples.

## Non-Goals

No new default queries, history migration, inferred units, non-line plots
or changes to self-monitoring and OS charts.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ui-config` extends typed settings and threshold inputs.
- `web-dashboard` extends automatic presentation to durations.
- `project-documentation` describes the duration options and rollout.

## Impact

Version impact: minor

Additive YAML support moves both programs from 0.33.0 to 0.34.0.
HTTP routes and JSON, CLI flags, on-disk formats, existing graphs and
metric semantics remain compatible. No new dependency or logging path.
