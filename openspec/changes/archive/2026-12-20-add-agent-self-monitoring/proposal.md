## Why

DBAs need to compare the CPU and storage cost of YAMA builds with the amount of
work each did, including when PostgreSQL is unavailable. The current job report
resets at each log window and cannot show process resources or persistent trends.

## What Changes

- Collect a low-overhead process snapshot and independent job statistics, with
  configurable intervals and retention. Support an ordinary Linux account.
- Serve current state and range data from an agent-owned namespace. Add an
  optional capability header to the existing directory check.
- Offer an icon in Agents and a built-in page with 30 described charts,
  incidents, restarts and outage context. Keep normal dashboard controls.
- Compare the logical sizes of self history and each registered PostgreSQL
  source without exposing earlier metric readings.
- Track sizes from the first write even when the page or panel is disabled.
  Save periodic checkpoints and replay only unaccounted series tails after a
  crash. Keep the breakdown unavailable on older stores without recovery data.

## Capabilities

### New Capabilities

None. The current capabilities cover each part of the feature.

### Modified Capabilities

- `agent-config` adds the optional strict self_monitoring section.
- `metric-collection` adds process sampling, job accounting and connection state.
- `metric-storage` adds self history and retention rules.
- `metric-api` adds capability discovery and read-only self endpoints.
- `agent-logging` adds safe monitoring diagnostics.
- `web-dashboard` extends the directory and adds the built-in investigation page.
- `project-documentation` adds operator instructions for sampling and troubleshooting.

## Impact

Version impact: minor

Both binaries advance from 0.13.0 to 0.14.0. Original HTTP v1 routes and JSON,
existing YAML, CLI, metric semantics and stored points remain compatible. New keys
are separate from database histories. Default-on monitoring adds bounded work and
new files only as part of normal Badger operation. Agents advertising the new header
support the page. No new dependency, web setting or license change is needed.

## Non-goals

No monitoring of the web process, host-wide metrics service, regular metric cleanup,
chart configuration, privilege changes, publication or change to ordinary graph data.
