## Why

PostgreSQL databases and temporary write rates span many orders of
magnitude. A single fixed MB caption makes a small database hard to read
after the operator hides the largest one. DBAs need a scale that follows
the selection while retaining comparable values on a shared axis.

## What Changes

- Extend typed PostgreSQL line conversions with automatic binary and
  decimal targets, including rates, deltas and signed gauge changes.
- Use one scale for visible results, summaries, inspection and threshold
  values. Recompute it for each selection and preserve fixed behavior.
- Publish the working template with portable settings and raw byte SQL
  outputs. Align optional configs/ examples, checks and operator guidance.
  Select binary units in the supplied graphs.

## Non-Goals

No duration or stacked chart changes, renaming stored data, API unit
metadata, new dependencies, collection behavior changes or new logging.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ui-config` modifies typed conversion and threshold input rules.
- `web-dashboard` modifies derived chart presentation and coverage.
- `project-documentation` adds a portable working template and automatic
  byte conversion guidance.

## Impact

Version impact: minor

Additive YAML targets require an updated dashboard and template checker.
The existing HTTP routes, JSON, CLI flags, file format and metric semantics
stay compatible. Old graphs remain valid. New example output names prevent
mixing decimal MB with bytes. No automatic migration of previous history.
The shared version moves from 0.32.0 to 0.33.0. Baseline `make test` passed
on main at `d2e9d5f388dceb787a2fb851f0202bb03dfe0858`.
