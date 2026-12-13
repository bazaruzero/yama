## Why

A DBA cannot reliably distinguish YAMA from other clients of the same database when the agent opens unnamed sessions. A predictable application name lets operators filter `pg_stat_activity` across the entire pool.

## What Changes

- Add optional `postgres.application_name` in `config.yaml`. Prefer the first nonblank value from configuration, `PGAPPNAME`, then `yama monitoring`.
- Identify every agent session at connection time, including connections opened as demand grows or after a disconnect.
- Document how to choose a deployment-specific name and verify it from PostgreSQL.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` extends the agent configuration file requirement with application name resolution and validation.
- `metric-collection` extends PostgreSQL connectivity to send the effective name on each connection.

## Impact

Changes affect `internal/config`, `internal/postgres`, their tests, the agent configuration example and README. Existing YAML remains valid. Sessions without a configured or environment name gain a visible default. The agent API, CLI, storage format and dependencies stay unchanged.

## Non-goals

No changes to source identity, monitoring queries, connection limits, retry behavior, the dashboard or configuration reload.
