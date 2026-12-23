## Purpose

Select due SQL jobs as the local server changes physical role or major version.

## MODIFIED Requirements

### Requirement: Scheduled collection
While connected, the system SHALL organize collection into cycles driven by the global collection interval: at each cycle wake at time X the agent SHALL determine every enabled metric that is due (time since the metric's last due cycle is at least its effective interval) and collect the eligible ones for that cycle. Disabled metrics SHALL NOT be executed. Within a cycle, collections SHALL be executed over at most `max_db_connections` (default 1) concurrent connections; with the default of 1, jobs run serially in configuration order within each ready batch. Unrestricted jobs SHALL be scheduled independently of a pending role check.

All data points produced in a single cycle SHALL carry the same timestamp: the cycle wake time X in UTC, not individual query completion times.

A metric whose effective interval is shorter than the global interval SHALL be collected more frequently than the global cadence: after each cycle the scheduler SHALL set its wake timer to the earliest next due time among all enabled metrics (its own last due time plus its effective interval), so every metric is collected at approximately its own effective interval — never delayed by a grid step or another metric's cadence. A metric whose effective interval is longer than the global interval SHALL only be collected when due — intermediate cycles MUST NOT collect it redundantly.

When a metric's collection from a previous cycle is still queued or executing at the next cycle in which it is due, the system SHALL NOT enqueue a duplicate collection; that metric resumes on its subsequent due cycles. The number of concurrent PostgreSQL connections SHALL NOT exceed `max_db_connections` at any point in time.

#### Scenario: Enabled metric collected on schedule
- **WHEN** a metric is enabled and eligible with an effective interval of 5 seconds
- **THEN** its query is executed approximately every 5 seconds while the agent runs

#### Scenario: Disabled metric never collected
- **WHEN** a metric is defined with the enabled flag set to false
- **THEN** its query is never executed

#### Scenario: Cycle collects all due metrics with a shared timestamp
- **WHEN** a cycle wakes at time X with 3 eligible metrics due and `max_db_connections` is 1
- **THEN** all 3 metrics are collected one by one within the cycle, and all 3 resulting data points carry the identical timestamp X

#### Scenario: Concurrent connections bounded by configuration
- **WHEN** 100 eligible metrics become due in the same cycle and `max_db_connections` is 2
- **THEN** all metrics are collected in that cycle using at most 2 concurrent PostgreSQL connections, and every metric produces a data point

#### Scenario: Default single connection
- **WHEN** `max_db_connections` is not set in the config and many metrics become due in the same cycle
- **THEN** all collections in the cycle are executed serially over at most 1 concurrent PostgreSQL connection

#### Scenario: Shorter per-metric interval collected more frequently
- **WHEN** the global interval is 500ms and a metric overrides its interval to 100ms
- **THEN** that metric is collected roughly every 100ms while metrics on the global interval are collected roughly every 500ms — the short-interval metric is neither skipped nor delayed to the global cadence

#### Scenario: Longer per-metric interval not redundantly collected
- **WHEN** the global interval is 50ms and a metric overrides its interval to 200ms
- **THEN** that metric is collected only about once every 200ms, not on every 50ms cycle

#### Scenario: No duplicate queueing under contention
- **WHEN** a metric's collection job is still queued or running and a later cycle in which it is due fires
- **THEN** no duplicate collection is enqueued for that metric, and its following collection occurs on a subsequent due cycle

#### Scenario: Restricted SQL is waiting for a role
- **WHEN** both unrestricted and restricted parents are due at the same wake
- **THEN** unrestricted jobs can run while role selection is pending subject to the connection ceiling
- **AND** eligible restricted jobs retain the original wake timestamp

### Requirement: One result for a group
The agent SHALL run a due enabled and eligible group once in a single connection slot with one timeout and the cycle UTC timestamp. A queued or running group SHALL skip its next overlapping dispatch. Independent jobs retain their schedules. The result MUST have exactly one row, with each output name appearing once as an exact column alias in any order and no other aliases. Reject SQL NULLs, incompatible types, invalid values, cancellation, deadline, query and final cursor errors before publication. Retry on the existing job schedule.

Gauge and counter outputs SHALL accept finite numbers from native PostgreSQL smallint, integer, bigint, real, double precision and numeric columns. Text SHALL preserve valid UTF-8 strings of the standalone text types. Multi and dynamic outputs MUST be JSONB objects with finite numeric values. Multi keys SHALL exactly match columns. Dynamic keys SHALL satisfy the existing category and snapshot limits including a maximum of 256 keys and 256 UTF-8 bytes per key. An empty dynamic object is a successful empty snapshot. The agent SHALL publish the original output names and multi child names without a group prefix. The group name SHALL identify only the job.

#### Scenario: Consistent observations
- **WHEN** a query returns a numeric column, text, event counts as a dynamic object and type totals as a multi object
- **THEN** all outputs come from that one row and share the source and UTC cycle timestamp even with multiple workers

#### Scenario: Quiet period
- **WHEN** the dynamic object is empty and a multi child is zero
- **THEN** the agent records a successful empty family and the numeric zero

#### Scenario: Invalid result
- **WHEN** a column is missing or duplicated, a second row arrives, a JSONB key has a string value, the cursor fails or the query times out
- **THEN** no output is published and a later poll can succeed

#### Scenario: Slow group
- **WHEN** a group is still running when due again
- **THEN** the scheduler skips that group once without dispatching individual outputs

## ADDED Requirements

### Requirement: Live selection by PostgreSQL recovery state

The agent SHALL determine eligibility with `pg_catalog.pg_is_in_recovery()`
on the monitored instance. False permits `master`, true permits `replica`
and either permits `any`. Unknown role SHALL prevent restricted SQL. Each
cycle with version-compatible restricted jobs due SHALL start or join a single outstanding
cycle check, including when all were previously excluded. A cycle without
due restrictions SHALL require no routine check. Check activity SHALL
respect the same connection ceiling and shutdown as metric SQL.

#### Scenario: A promotion keeps sessions open
- **WHEN** recovery ends between due cycles without reconnecting
- **THEN** the next relevant check permits master jobs and excludes replica jobs, even if only master jobs are configured

#### Scenario: New pool or replacement session
- **WHEN** a host restarts as a replica or a new physical session replaces an old one
- **THEN** the agent confirms the role before restricted SQL on that session and never relies on a previous session alone
- **AND** reconnect starts a fresh schedule without catch-up

#### Scenario: No selector in use
- **WHEN** only unrestricted jobs are enabled
- **THEN** the agent sends no role detection SQL

#### Scenario: Overlapping due cycles
- **WHEN** more restricted work becomes due while a check is running
- **THEN** the agent retains only the first pending wake per parent and shares the result without occupying a worker for each waiting parent
- **AND** no duplicate work or backlog of missed checks is created

#### Scenario: Check failure or cancellation
- **WHEN** a check fails or exceeds `collector.query_timeout` including its connection wait
- **THEN** the role becomes unknown and pending restricted work is discarded until next due while unrestricted work continues
- **AND** connection loss uses normal source recovery and shutdown cancels outstanding checks

### Requirement: Restricted dispatch and health

The agent SHALL discard obsolete queued work before SQL and ignore stale
role results. On the first SQLSTATE `55000` from restricted SQL in a cycle,
it SHALL keep the failure, pause further restricted dispatch and request
one fresh check, coalescing concurrent requests. Excluded and unknown-role
parents SHALL contribute once each to Suspended. A pause SHALL preserve
prior history and incidents and SHALL NOT count as an execution, skip,
success or failure.

#### Scenario: Role changes with queued work
- **WHEN** a newer role decision excludes a job that has not sent SQL
- **THEN** no SQL, zero, empty snapshot, sample or job outcome is produced for that job
- **AND** a suspended group counts once even during an outage

#### Scenario: Reuse of the session that checked the role
- **WHEN** a queued worker waits for the session used by a check that detects a change or fails
- **THEN** the worker cannot use that session to run SQL under the previous decision

#### Scenario: Concurrent recovery state errors
- **WHEN** several restricted statements from one cycle report `55000` while an earlier check is in progress
- **THEN** the failures remain visible, pre-error results cannot resume dispatch and a single fresh check releases only matching pending jobs
- **AND** failed jobs are never retried within their cycle

#### Scenario: State error unrelated to promotion
- **WHEN** a recheck confirms the same role
- **THEN** eligible pending jobs can proceed and only a later successful collection clears the failed parent's incident
- **AND** ordinary errors and unrestricted jobs do not request role rechecks

### Requirement: Select a query for the connected PostgreSQL major

For each verified connection period the agent SHALL choose the one variant
whose inclusive bounds contain the PostgreSQL major, then apply the parent
role. Jobs without variants SHALL retain their existing SQL. Missing major
information or no matching range SHALL suspend the versioned parent once
without sending its SQL or producing a sample, job outcome or synthetic
recovery. A different major SHALL require a fresh selection before SQL.
The agent SHALL detect a restarted source even when all jobs are excluded.

#### Scenario: Upgrade changes the SQL
- **WHEN** a job has ranges 12 through 16 and 17 onward and the server changes from 16 to 17
- **THEN** only the first SQL runs on 16 and only the second on 17 under the original parent name and result contract
- **AND** a role restriction applies to either variant

#### Scenario: Gap, unknown or no variant
- **WHEN** no variant matches or the server did not provide a usable major
- **THEN** independent jobs remain scheduled and the unmatched job is suspended without a role check for that job
- **AND** a later compatible connection resumes it on a fresh cycle with no catch-up

#### Scenario: Worker limit after a version change
- **WHEN** the number of enabled version-compatible jobs changes on reconnect
- **THEN** Self Monitoring reports the smaller of that count and the configured connection limit, including zero when no job is compatible
