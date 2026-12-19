## Context

The scheduler already queues one top-level metric per due time, bounds workers by max_db_connections and records the UTC wake time. Its pool runs each query independently. Matching timestamps cannot align two reads of a backend's current wait event. Both sandbox agents use metrics.yaml, each with a separate graph file.

## Goals / Non-Goals

Share one source result across normal series, validate the entire row before publishing and allow independent jobs on other connections. Preserve existing scalar, multi and dynamic queries, source identity, startup checks, retries, filters and diagnostics. Do not change chart math, synchronize unrelated queries or migrate historical keys.

## Decisions

1. Represent a group as one scheduled metric with a nonempty list of outputs. Only the parent controls enabled, query, interval and query_timeout. Outputs carry name, type, optional changes_only, columns for multi or value_type for dynamic. Reject nulls in output fields, unknown fields, nested groups, collisions and unsupported combinations even when disabled. Reuse the existing file resolver and timeouts. Fail at startup naming the metrics file, group and bad field or output.
2. Match one SQL column to each output by exact name in any order. Use native numeric and text scalars. Decode multi and dynamic JSONB objects with finite numeric values. Enforce exact declared keys for multi, existing category limits for dynamic and a valid empty object for a quiet family. Explicit OIDs keep strings, JSON, arrays and nulls out of numeric outputs. Reject missing, extra or duplicate columns and cursor failures. Preserve SQLSTATE without exposing returned labels, values or raw errors.
3. Flag individual point and family writes for change comparison. Share transaction-level helpers with standalone writes, including name registration, latest comparisons and immutable snapshot replays. Commit all surviving records with one Badger transaction under the bound source, retrying conflicts as a unit while the job is live. Cancellation before publication aborts the batch. A timeout or write error never falls back to separate writes. Use the existing worker shutdown and cancellation path.
4. Log and count a group once under its configured parent name using existing collector events and safe causes, one-minute repeats, recovery after complete success, and source outage handling. Only startup DEBUG may expose opted-in inline SQL. No new fields or events. Dashboard diagnostics and API behavior remain unchanged.
5. Use the sandbox group `postgres_activity` with `connection_utilization`, `sessions_by_state`, `sessions_by_user`, `wait_event_types`, `wait_events` and `autovacuum_workers`. Keep existing child names except for curr, which becomes current to make the sandbox label self-explanatory. Rename tx to transactions and dt to dead_tuples. Retain existing non-activity definitions and labels, threshold settings and colors. A single MATERIALIZED CTE (PostgreSQL 12+) reads only the required columns. The two wait outputs use the same non-idle rows. Preserve existing PID and state filters and the CPU label convention. Explain that CPU indicates no reported wait. Keep the agent configuration strict with a commented example pointing to the separate metrics file.

## Risks / Trade-offs

JSONB adds encoding work and one invalid output loses the shared observation. Use small aggregate objects, bound dynamic families and avoid grouping unrelated metrics. Each SQL author must arrange to read volatile inputs once. A captured row set cannot freeze all server processes simultaneously. Independent chart averages can differ. A Badger transaction that exceeds the engine limit fails as a unit.

## Migration Plan

Upgrade the agent before enabling groups. Use descriptive names in both example dashboards and document the mapping. Retain matching names across SQL, outputs and panels for old history. To roll back, restore standalone definitions and their corresponding graph files before downgrading. No storage conversion.

## Open Questions

None blocking. The maintainer approved the six-column approach and requested readable names and full examples.
