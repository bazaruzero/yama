## Why

DBAs need to edit and test long PostgreSQL queries in SQL files. A common metrics template can serve multiple hosts when each host carries only the query files required by its enabled metrics. Disabling a metric with a missing file lets the operator recover collection for the rest of the host.

## What Changes

- Add optional top-level `sql_dir` in the agent configuration. Validate it whenever it is set.
- Accept `query: {file: we.sql}` alongside existing inline SQL. Validate both forms for every metric and load file contents at startup for enabled metrics.
- Read regular files confined to `sql_dir`, including eligible symbolic links. Apply the UTF-8 and 1 MiB file rules and report loading through startup logs.
- Preserve metric names, scheduling, result contracts and stored history when moving a query to a file.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` gains a SQL directory option and explicit file queries, including startup validation, scope of file checks and diagnostics.

## Impact

The change affects agent configuration loading and startup in `yama`, plus the README and both agent configuration examples. Existing inline configurations, CLI options, API responses and stored data remain compatible.

## Non-goals

Dashboard changes, hot reload, automatic discovery, multiple SQL roots, SQL templating or version tracking, script execution features, and a standalone configuration-check command.
