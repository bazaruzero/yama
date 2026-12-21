## Why

DBAs need to budget disk space for several YAMA agents on a PostgreSQL host.
Only self history expires today. Deleting individual keys can add I/O and
leave files allocated until Badger reorganizes them. A shared parent directory
also needs a clear ownership boundary for each agent.

## What Changes

- **BREAKING** Make `storage.data_dir` the parent of `yama-{agent.name}`.
  Create or reopen an agent-owned segmented store. Leave old flat databases
  untouched and start with empty history on first use of the new layout.
- **BREAKING** Replace the two self retention keys with a top-level
  `housekeeping` policy. Default to enabled, 30 days, 1 GB and five-minute
  checks. Apply it to all stored metric kinds and all sources in this
  agent's directory, even when self-monitoring is off.
- Use actual allocated space and retire the oldest closed Badger segments
  in small steps. Allow brief overshoot. Keep active writes and ongoing
  reads safe. Preserve the last known state of sparse series.
- Read segments sequentially, remove duplicate numeric history arrays
  and retain raw API results and existing dashboard calculations.
- Report the reason and measured disk space before and after cleanup,
  including net space reclaimed, at INFO when segments are removed.
- Show live housekeeping status, four built-in charts and historical
  disk limit and cleanup target guides in self-monitoring.
- Update storage accounting, safe diagnostics, examples and operator guidance.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` adds global settings and agent directory selection and
  removes self-specific retention.
- `metric-storage` changes persistence, retention, segment lifecycle,
  sparse state and accounting across restarts.
- `metric-collection` extends allocated disk measurement to the owned layout.
- `metric-api` defines the visible history boundary, state lookups and
  optional live housekeeping fields and self history series.
- `web-dashboard` adds the Housekeeping category, guides and live status.
- `agent-logging` adds safe housekeeping diagnostics and recovery.
- `project-documentation` adds upgrade, sizing and troubleshooting guidance.

## Non-goals

No history import, PostgreSQL rollups, plot endpoint, new graph settings,
additional dashboards, OS quota setup or log rotation changes.

## Impact

Version impact: breaking

Both programs move from 0.14.0 to 0.15.0 under the 0.x policy. YAML, the
directory layout and the lifetime of observations change. HTTP routes,
JSON formats, CLI flags, SQL execution and stored observation types keep
their contracts. No new runtime service or third-party dependency is needed.
The dashboard keeps its diagnostics and existing PostgreSQL plot rules.
New self-monitoring fields are additive. The numeric client and storage
explanations follow the revised agent implementation.

**Upgrade warning.** Stop the old agent, retain its config and flat database,
remove `self_monitoring.retention` and `self_monitoring.retention_check_interval`,
choose a stable unique agent name and check the new limits before starting.
Use the parent path. Old flat files remain outside the new agent's budget.
For rollback, stop the new agent and restore the old binary, configuration
and original flat path. Do not point an old binary at a segment.
