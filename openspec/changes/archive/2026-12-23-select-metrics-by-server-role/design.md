## Context

A local YAMA agent follows one PostgreSQL instance through role changes.
Promotion can preserve sessions. The collector already shares a bounded
pool and starts a fresh schedule after reconnect. Each top-level metric is a
job, even when it produces many series.

## Goals / Non-Goals

Prevent avoidable wrong-role SQL and repeated errors while preserving the
cadence, history and observability of unrestricted jobs. Select SQL by major
release while keeping one logical metric and one role per parent. Failover
orchestration is out of scope.

## Decisions

### Validate the job before connecting

Decode the selector as an exact YAML string. Treat omission as `any` and
reject malformed, duplicate or misplaced selectors with the metrics path,
parent and field. Apply this to disabled definitions too. Keep effective
timeout validation and startup SQL file loading for every enabled job.
A boolean would leave standby-specific SQL unprotected.
Reject YAML aliases between inline SQL and job names, result identifiers
or enabled file references when either job uses a selector. This avoids
exposing SQL in diagnostics while preserving existing scalar aliases in
configurations without selectors.

### Resolve version variants before applying role restrictions

Accept exactly one query source per parent, either the original `query`
or a nonempty `pg_version` list. Each item contains only a required
`query` and optional positive integer `min` and `max`. Omitted bounds
are open. Both endpoints are inclusive. Reject reversed or intersecting
ranges regardless of order. Gaps are useful for unavailable statistics.
All variants inherit type, output schema, role, timing and storage policy.
Run existing SQL validation, input isolation and startup loading over
all enabled variants. A version change therefore needs no file reads.

Use PostgreSQL's immutable per-session [server_version startup
parameter](https://www.postgresql.org/docs/17/protocol-flow.html) to
identify the major. Read the major prefix, including normal distribution
suffixes. This avoids a per-metric round trip or dependence on a polling
query. Refresh on reconnect. A new session reporting a different major
must start a fresh period before metric work can use it. Never send
versioned SQL when the major is unknown or unsupported. When no job is
eligible by version, retain bounded connectivity checks at the configured
cadence so a restarted server can still be discovered.

Select an execution copy of each compatible job before role scheduling.
Retain the original variants for future periods. Count incompatible
parents in Suspended once and log version selection separately from role
selection. A check failure or exclusion never creates a history point.

### Select work per connected period

Use `SELECT pg_catalog.pg_is_in_recovery()` on the existing pool. Map true
to `replica` and false to `master`. Read-only session settings and optional
metric history cannot establish the physical role. A login-only decision
would miss promotions. A probe per metric would multiply database load.

For a cycle with due restricted jobs, remember each first outstanding wake
time and start or join one bounded asynchronous check. Advance all due
clocks normally. Dispatch unrestricted work independently in its original
order. Bound the check, including pool acquisition, by
`collector.query_timeout`. Waiting parents occupy no workers. Keep one
entry per parent across checks and dispatch. Drop pending work on failure.
Cancel and drain checks and workers before pool close. Begin each connected
period with unknown role and a fresh cycle.

### Guard the last step before SQL

A shared check confirms the physical session it used. Keep that session
until dispatch has applied the result or invalidated the previous decision.
Release it before writing log events. Verify any previously unchecked
session on first restricted use and keep that session through the query.
Recheck eligibility after acquiring it. Keep the normal query
deadline, connection ceiling and connection failure supervision. Invalidate
obsolete work on a change or failed check. Distinguish invalidated checks
from current results so that a delayed response cannot reverse a newer
decision.

A restricted statement returning SQLSTATE `55000` remains a failed job.
Pause restricted dispatch and request one fresh check for that cycle,
coalescing concurrent requests. Ignore older results. Resume only matching
pending work. An unchanged role is possible because this code also covers
other state errors. Other statement failures keep their existing handling.

### Make pauses visible

Use the existing Suspended health series for each paused parent exactly
once. Keep prior health and open failures available for resumption. Record
no job outcome or history on exclusion. The agent's `postgres` component
reports initial selection and changes at INFO with role and parent counts.
Group safe check errors at ERROR and report recovery at INFO. Connection
loss follows the existing outage policy. Role selection needs no additional
dashboard probes or statistics fields.

### Display the examples with existing panels

Group the three SQL examples under **WAL and Checkpoints**. Show the text LSN
in a table with its sample time, since the last master reading can survive a
role change. Plot the replica pause request as a gauge. Plot the checkpoint
counter as milliseconds of write time per second using one series across
versions. Keep the panels optional in the template and active in the main
sandbox. The agent chooses SQL. The dashboard reads stored observations
through its existing API and does not infer the current role.

## Risks / Trade-offs

- Promotion after dispatch can still reject SQL already in flight. Preserve
  the failure and recheck before further restricted dispatch.
- Under pool contention even unrestricted work can wait for capacity.
  Bounded checks use the configured ceiling. All-unrestricted deployments
  incur no role check traffic.
- The detection delay depends on restricted intervals. Keep probing when
  only excluded jobs are due and avoid a background polling interval.

## Migration Plan

Upgrade the agent before opting in. Add selectors to jobs that need them
and restart with the same file on both hosts. Restore a single compatible
`query` and remove both selectors before
downgrading to a strict older loader. No data conversion is needed.

The metrics template and sandbox illustrate the selector. The paired
agent configurations set `storage.compression_method` to `zstd-1`. The strict
metrics schema accepts only `metrics` at the root. Omission in an existing
agent configuration still selects Snappy.

## Open Questions

None.
