# Selecting metrics by PostgreSQL server role

Starting commit `bf50b6d3de953430d137ee4ddd80fbba42d24156` on `main` (YAMA 0.17.1).

## Decisions with the maintainer

Each host runs one agent connected directly to its local PostgreSQL instance.
The agent stays on that host through switchovers. A DBA should be able to
deploy one metrics file to both hosts without generating SQL errors on the
replica or having to restart YAMA on promotion.

- Put `role` only on a top-level entry in `metrics.yaml`. Use `master`,
  `replica` or `any`. Omission means `any`. A group runs as one job, so
  its role covers every output. The same rule covers every column of a
  multi metric and every member of a dynamic family.
- A `master_only` flag would leave replica-only queries unprotected.
  Role selectors inside version ranges would need additional precedence
  rules. The maintainer chose one role per job.

## Scope confirmed during Apply

The maintainer expanded this change to include working `pg_version`
variants in the metrics template and sandbox. Use `min`, `max` and
`query` with inclusive major versions and optional bounds. Omission
keeps the existing version-independent `query`. The project's own SQL
definitions specify a minimum version explicitly. The parent's `role`
applies to every version. Include a role-specific metric. Configure
`zstd-1` only in the two corresponding agent configuration files.

During review the maintainer requested matching panels in the graph
template and sandbox. Keep them aligned with the example metrics so the
operator can inspect both roles and the version-dependent counter.

## Agreed behavior

Accept the three exact lowercase strings. Reject `primary`, empty or null
values, duplicate keys, other types and misplaced selectors at startup,
including on disabled definitions. Identify the file, metric and field.
Preserve the existing SQL file checks. An enabled job needs its file even
when initially ineligible, since its role may become active later.

For example, only the local master can run this query.

```yaml
metrics:
  - name: current_wal_lsn
    type: text
    role: master
    query: "SELECT pg_catalog.pg_current_wal_lsn()::text"
```

### How to detect a change

Checking only at login misses [promotion with open sessions](https://www.postgresql.org/docs/current/hot-standby.html).
Checking before every metric adds a round trip per job. Share a check across the
role-specific jobs due in a cycle, including those excluded last time.
Check both roles even when every due job was excluded. Otherwise an idle
pool could miss a server restart indefinitely. Configurations containing
only enabled `any` jobs need no role checks.

Use `SELECT pg_catalog.pg_is_in_recovery()`. True means `replica`, false
means `master`. The agent's read-only session setting and its optional
`server_role` history cannot determine eligibility. Use the existing pool,
connection ceiling and cancellation rules. Bound the shared check by
`collector.query_timeout`. Schedule `any` jobs independently. They still
share the same connection budget.

Allow only one outstanding cycle check per pool. If another cycle starts
while it runs, newly due restricted parents can share that check. Retain
only the first pending due time per parent, including its original UTC
cycle timestamp. Never build a queue of missed checks or occupy a worker
per waiting parent. On timeout, discard pending restricted work and try
again when next due.

Start with unknown role after a disconnect. Confirm the role before any
restricted SQL on a new or replacement session. A session's first check
can satisfy the cycle check. Recheck queued work against the latest
confirmed role before dispatch. Discard obsolete work and ignore stale
check results. Keep normal due times, cycle timestamps and deduplication.
Send no catch-up queries. Preserve the existing fresh cycle on reconnection.

Promotion can race with SQL already sent. PostgreSQL uses
[SQLSTATE 55000](https://www.postgresql.org/docs/17/errcodes-appendix.html)
for [recovery state errors](https://doxygen.postgresql.org/xlogfuncs_8c_source.html)
and other conditions. Keep the failure visible. On the first such error
from restricted SQL in a cycle, pause further restricted dispatch and
request one fresh check. Coalesce concurrent requests and ignore results
that predate the error. Resume only matching pending jobs. A new exclusion
never turns an earlier failure into success. Other statement errors keep
their ordinary handling. Never retry a failed metric within its cycle.

### Failure handling and visibility

- A missing role result pauses only restricted work. Retry at the next
  relevant cycle. A lost connection follows normal source recovery.
- Exclusion produces no SQL for that metric, samples, synthetic zeros,
  empty snapshots, successes, failures or in-flight skips. Preserve prior
  history and outstanding incidents until a real success.
- Report the initial selection and changes at INFO with the role and job
  counts. Avoid per-cycle exclusion messages. Group role check errors
  under one PostgreSQL incident, with safe causes, SQLSTATE when available,
  at most one reminder per minute and recovery on a successful check.
- Count paused parents once under the existing Suspended health series.
  Explain role exclusions in Metric Health help and report their count
  separately in the agent selection log. Keep web diagnostics, history
  formats, source identity and HTTP contracts unchanged.

Test both switch directions, promotion with an open session, replacement
connections, queued work, all jobs excluded, slow and failed checks, and
`55000` with and without a role change. Verify SQL actually sent with one
and multiple connections. Stop after Apply for DBA review before finalization.
