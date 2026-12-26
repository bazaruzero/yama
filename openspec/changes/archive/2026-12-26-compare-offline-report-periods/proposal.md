## Why

A DBA comparing PostgreSQL incidents currently opens two files and manually
aligns independent scales, zoom levels and sample times. This makes it easy
to attribute a change to the wrong part of the workload.

## What Changes

- Add an optional second range in Export HTML. Preserve the default
  one-period workflow. Trim the longer range at the end.
- Capture all panels for both periods in one bounded, offline file.
- Pair each chart side by side with consistent scaling, common visibility,
  a comparison legend, synchronized zoom and report-wide dashed crosshairs.
  Show A, B and their difference together in the shared legend.
- Keep table readings, record snapshots and history scoped to their period.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` extends the export editor, complete capture and offline investigation.
- `project-documentation` covers choosing and investigating a comparison.

## Non-Goals

No live comparison, cross-agent comparison, persistent server reports,
additional export formats, scheduling or new monitoring queries.

## Impact

Version impact: minor

The compatible addition targets 0.38.0 for both programs. The dashboard
POST accepts optional comparison bounds on the existing route. Existing
request bodies and one-period filenames remain valid. The dashboard binary
and embedded reader change. The agent HTTP API and JSON, YAML configuration,
CLI, storage and metric semantics stay the same. Existing agents that support
the selected panels and their history reads continue to work.

Both programs retain their existing logging policy and events. Reuse
current safe operation diagnostics for each history read. No dependency,
configuration migration or extra service is required.
