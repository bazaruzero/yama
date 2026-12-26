# Agent and dashboard logging

[Documentation](README.md) · [Run the agent](agent.md) · [Dashboard logging](#dashboard-logging) · [File ownership](#use-one-writer-per-log)

With the [agent example](../configs/config.yaml.example), look for
`ready` after startup and `stats` every minute in the
[current log](#find-the-current-log). Check stderr for early startup or
log file errors. The agent and dashboard use separate configurations.
Both programs share the same [archive rules](#manage-archives).

## Read check results

The [template and fixture checks](agent.md#check-monitoring-files) in
`yama` 0.31.0+ print plain text to stdout. They report the first failure
on stderr and exit nonzero. Service log level, format, destination and
`include_sql` do not change this output. There are no repeat or recovery
events. For example, on PostgreSQL 16 two jobs might produce

```text
job=1 status=checked
job=2 status=skipped reason=role
mode=fixture status=ok graphs=1 major=16 checked=1 skipped=1
```

Job and graph numbers start at 1 in YAML order. `checked` counts only
successful fixture statements. `disabled`, `version` and `role` explain
skips. An unknown major appears as `major=0` and excludes versioned jobs.
Offline checks report `executed=0`.

On failure, use `file=config`, `file=metrics` or `file=graphs` to find the
input selected by that flag. Look for a YAML `line` number, entry or
field when available. For example, `field=query.file` calls for checking `sql_dir`,
filenames and permissions, including unselected variants. For database
errors, match the job and any `sqlstate` to the fixture. The reports omit
credentials, connection strings, SQL, driver messages, returned aliases,
row values and extension names.

## Choose a destination

The example selects `file` and sets `log.dir` to `./logs`. Choose `both`
for identical records on stderr and disk. Both file modes require a nonblank
`log.dir`. Relative directories are resolved from the agent's working
directory. Omit `log.output` to use stderr. If the entire `log` section is
omitted, the agent writes INFO text on stderr and needs no log directory.

```yaml
agent:
  name: ""

log:
  level: info
  output: file
  dir: "./logs"
  file_mask: "yama-{agent.name}-{date}-{seq}.log"
  format: text
  include_sql: false
  slow_query_threshold_pct: 80

  stats:
    enabled: true
    report_interval: 1m

  rotation:
    enabled: true
    interval: 24h
    max_size: 100MB
    retention: 7d
    max_total_size: 1GB
    compress: true
```

The optional `log.file_mask` defaults to `yama-{agent.name}-{date}-{seq}.log`.
Use each placeholder exactly once in any order. When `{agent.name}` and
`{seq}` are neighbors, separate them with at least one non-digit character.
`{date}` is the UTC opening day in `YYYY-MM-DD` form. `{seq}` is a positive
decimal number without leading zeros. For example, the mask
`{date}_{agent.name}_{seq}.log` with name `primary` produces
`2026-12-15_primary_3.log` for sequence 3.

The filename identity and rendered basename may use ASCII letters, digits,
dots, underscores and hyphens. Both must avoid leading or trailing dots and
Windows device names such as `NUL` and `COM1`. The rendered name must be a
single filename with no path separators or `.gz` suffix, in any letter case.
The 255-byte limit includes room for a 20-digit sequence and the archive's
`.gz` suffix. If `agent.name` is blank or omitted, the filename identity is
the local hostname and effective PostgreSQL port joined with a hyphen, such
as `monitor-5432`. The `instance` field uses `monitor:5432` for that fallback.
Set an explicit portable `agent.name` if the hostname produces an invalid
filename identity. The same portable identity selects the storage child
regardless of the log destination. The label is independent of PostgreSQL `application_name`
and the source ID used to read metric history.

Restart to apply changes. Use positive durations like `30s` or integer
seconds. Retention also accepts whole days of 24 hours. Use positive whole
sizes with decimal `B`, `KB`, `MB` or `GB`. Unknown fields, invalid types,
out-of-range values and overflow stop startup.

## Find the current log

With the default mask, the first files on 2026-12-15 UTC would be
`yama-monitor-5432-2026-12-15-1.log` on a host named `monitor` with the
shipped example settings, and `yama-agent-example-2026-12-15-1.log`
for the sandbox agent.

For a running agent with rotation enabled, the second line of its age
marker contains the active basename after the first record is written.
Run this in Bash from the working directory of the agent using the shipped
example. Change `5432` if you set a different `postgres.port`.

```bash
agent="$(hostname)-5432"
if active=$(tail -n 1 -- "./logs/.yama-$agent.yama-start") && [ -n "$active" ]; then
  tail -n 30 -- "./logs/$active"
fi
```

For the [sandbox launcher](development.md#sandbox-https), run the same
commands from `sandbox/` with `agent=agent-example` in the
first line. Use the configured directory in both paths if you changed
`log.dir`. If rotation changes the marker or the file while you read it,
run the commands again. A single `tail -F` on a numbered path will not
follow the next numbered file. With rotation disabled, find the plain log
opened by the running agent in `log.dir`, for example with `lsof -p` and
the agent's PID on Linux.

## Investigate a missing sample

Match the [sample time](api.md#read-a-series) to the collection schedule.
For [`changes_only`](metrics.md#save-only-changes), an old timestamp can
reflect an unchanged result. A successful unchanged poll counts once in
`stats` and can clear a collection failure. Check job statistics and
failure, skip and recovery events for polling health. A failed comparison
or write follows the usual `collection_failed` reporting and retry rules.
For a job with `pg_version` or `role`, [check selection](#check-version-and-role-selection)
before looking for a failed query.
For `extensions`, [check the selected database](#check-extension-requirements).

For a [group](metrics.md#grouped-queries), search the agent log for the
parent, such as `metric=postgres_activity`. A failure in one output leaves
all outputs without a new sample. Check the reported cause and SQLSTATE
when present. For an invalid result, run the SQL as the monitoring role
and check the [whole row](metrics.md#group-result-contract). Runtime logs
omit returned aliases, object keys, values and raw driver errors.
For [records](metrics.md#record-vacuum-progress), check the parent job
for a malformed row, duplicate key or size limit. The agent reports
the group failure without disclosing the row or storing a partial set.
Repeated failures and recovery follow the same rules below for the
whole job. A verified connection outage still covers the source. In
[dashboard logs](#diagnose-an-agent-request), look for the series or
family that the panel requested.

For a [bounded family](metrics.md#bound-large-families), a positive
omission count is a successful result when the selection is full.
For `collection_failed`, check the count's integer type and range, the
declared limit and the keys of outputs sharing a count. An invalid
selection leaves all measurements unchanged. Counts and row values
stay out of the logs.

For a [family with a status metric](metrics.md#family-availability), a
rejected group can still record a separate reason in its text history.
Only a successful group resolves a collection failure. If a standalone
reason cannot be stored, look for `component=collector` and the parent
`metric`. **`availability_write_failed`** (ERROR) reports a storage failure
at most once per minute, including at DEBUG. A reminder includes `repeats`.
**`availability_write_recovered`** (INFO) reports `failed_attempts` and
`outage_ms` once a later marker or complete group succeeds. These events
add no job outcomes or statistics. Check the last status timestamp because
history can still contain an earlier reason. Shutdown cancellation alone
opens no incident.

For a sparse series, use [a cutoff](api.md#read-the-latest-value) to find
the last stored state before or at the end of a window. An empty
[text range](api.md#read-text-history) can be normal. A failed storage
read on `/latest`, `/data` or [`/history`](api.md#page-through-metric-history)
logs `metric_read_failed` at ERROR in `component=api` with a safe cause.
The same event covers a non-finite number in a latest value or history
page. A text range or history page over the limit returns HTTP 422
without a storage failure event. Try shorter periods. Splitting cannot
retrieve a single sample whose encoded response exceeds 32 MiB. If you
know its timestamp, `/latest?to=<sample-time>` returns the last scalar
written at that instant, which may be numeric if timestamps tie.

Each record has a UTC time with millisecond precision, uppercase level,
event name, instance and component. Choose `format: text` for key-value
lines or `format: json` for one object per line. In this example, check
the monitoring role's permissions for the `sessions` query.

```text
time=2026-12-15T09:10:00.123Z level=ERROR event=collection_failed instance=monitor:5432 component=collector cause="insufficient privilege" sqlstate=42501 metric=sessions
```

| Signal | What to check |
| --- | --- |
| `collection_failed` | Check `metric`, safe `cause` and PostgreSQL `sqlstate` when available. Check `query_timeout_ms` for a timeout. Query, validation and storage failures leave the job unsuccessful. Scheduling continues. |
| `connection_lost` | Collection is paused. [Follow the source outage](#follow-a-postgresql-outage) and check the planned retry. A metric timeout alone stays metric-specific. |
| `skipped` above zero in `stats` | A previous job was still queued or running when due. Use DEBUG to find `collection_skipped` and its metric. Review [intervals and concurrency](agent.md#how-collection-is-scheduled). |
| `slow_query` | The job succeeded. Client query time reached the configured percentage of its effective timeout, excluding storage. At 80%, 800 ms qualifies with a 1 s timeout. Set `slow_query_threshold_pct` to an integer from 0 to 100. Zero disables detection. |

For metric failures and source outages, the first failure and each changed
cause appear immediately. At INFO and
ERROR, identical failures accumulate into one-minute notices with `repeats`
(`collection_failure_repeated` or `connection_unavailable`). INFO also
reports the first slow success and groups further slow successes by minute.
DEBUG shows each occurrence. These rules work independently of statistics.

At INFO and DEBUG, a later successful job emits `collection_recovered`
for that metric with `failed_attempts` and `outage_ms`. A faster success
emits `query_performance_recovered` after a slow period.

### Check a database job

With [agent 0.29.0+](metrics.md#choose-a-database-for-a-job), look up the
`metric` in the metrics YAML to identify its database. The agent omits the
selector value from diagnostics. An alternate database that refuses
`CONNECT` (`42501`), is missing (`3D000`), disallows connections
(`55000` during login) or terminates the session (`57P01` or `57P04`)
produces `collection_failed` for the parent. Check the database name,
availability and privileges as the monitoring role.

The job counts as a failed poll and can publish a configured
[family status](metrics.md#selection-and-poll-failures). Other jobs
continue. The same repeat rules apply. Only a later successful poll of
that parent produces `collection_recovered` at INFO or DEBUG.

For a startup conflict, find `startup_failed` with `component=config`,
`metrics_file` and `field=database`. Count definitions from 1, including
disabled jobs, to locate the reported metric number. Restore its previous
target or choose [new published names](agent.md#keep-history-across-restarts).

### Check extension requirements

With [agent 0.30.0+](metrics.md#require-postgresql-extensions), an ERROR
event `collection_failed` with `component=collector` and
`cause="required PostgreSQL extension missing"` means the catalog check
confirmed at least one missing name. Look up the parent `metric` in
`metrics.yaml` and compare its list with the query below in that database
as the monitoring role. The diagnostic omits extension values and SQL.

```sql
SELECT extname FROM pg_catalog.pg_extension ORDER BY extname;
```

This costs one failed job in `stats` and leaves other jobs running. At
INFO and ERROR, repeats for that parent are grouped by minute. DEBUG
shows each failure. The next eligible poll checks again. Only a complete
success emits `collection_recovered` at INFO or DEBUG. A status write
alone leaves the incident open.

For `sqlstate=42501`, check access to the catalog and to the configured
query's objects. If the extension is installed, verify its preload
requirements and schema, then test the query as the monitoring role.
A catalog error or a failing query retains its own safe cause and
available SQLSTATE. The dashboard uses its existing status read and
[request diagnostics](#diagnose-an-agent-request).

### Check version and role selection

In the agent log, filter for `component=postgres`. Compare the job's
[version and role](metrics.md#select-sql-by-version-and-role) with the
latest decisions. Each group counts once, regardless of output count.

| Event | What it means |
| --- | --- |
| `version_selected` (INFO) | When any enabled job uses variants, each verified pool reports `major` and counts of `eligible` and `excluded` enabled jobs before role filtering. |
| `version_unavailable` (ERROR) | The major is unknown (`major=0` in the selection event). Reported once per affected pool. Only jobs with a single parent `query` can run. |
| `role_selected` (INFO) | The first successful check and subsequent role changes report `role`, `eligible` and `excluded`. These counts cover only version-compatible jobs and include `any` jobs in `eligible`. |
| `role_check_failed` (ERROR) | The role is unknown. Check the safe `cause`, available `sqlstate` and `query_timeout_ms` on timeout. All affected jobs share one incident with at most one reminder per minute, even at DEBUG. |
| `role_check_recovered` (INFO) | The next successful check closes the check incident once, with `failed_attempts` and `outage_ms`. A failed metric still needs its own successful poll to recover. |

There is no per-cycle exclusion log. Checks and exclusions add no successes,
failures or skips to [statistics](#read-a-report). A restricted query that
actually fails with `sqlstate=55000` still counts as a failure and prompts
a role recheck. For lost connectivity follow the source outage below.

## Follow a PostgreSQL outage

Look for `component=postgres` in the **agent** log. At INFO, `connected`
means the initial connection check passed. The agent's `ready` event
can also appear while PostgreSQL is unavailable. Check the
[latest sample timestamp](api.md#read-a-series) of a metric saved every
poll to confirm collection.

| Signal | Meaning |
| --- | --- |
| `connection_lost` (ERROR) | First temporary failure or changed cause. One incident covers the source. `affected_metrics` counts suspended metrics. `retryable=true`, `retry_in_ms` and `connect_timeout_ms` show the planned wait and attempt budget. |
| `connection_unavailable` (ERROR) | At INFO or ERROR, a [minute reminder](#read-a-minute-reminder) groups repeated failures and shows the retry schedule. |
| `reconnecting` (INFO) | A retry is starting. [Compare the planned and actual waits](#check-the-wait-before-a-retry) even when the agent groups repeated failures. |
| `connection_restored` (INFO) | One verified recovery. `outage_ms` measures the incident and `failed_attempts` counts source failures, including failed reconnects. A late storage write cannot confirm recovery. |
| `startup_failed` or `connection_failed` (ERROR) | A permanent PostgreSQL error on the initial attempt or a later attempt respectively. `retryable=false` and `exit_status` identify the decision immediately, even during repeat suppression. |

At DEBUG, the collector adds `collection_interrupted` for each job that
fails due to the outage. It includes `metric`, timings, timeout and query source.
Use the PostgreSQL event's `cause` and available `sqlstate` to
[diagnose the failure](postgres-connections.md#when-the-agent-stops).
Connection diagnostics exclude credentials, DSNs, parameter values, raw
driver and server messages, SQL and row contents. Keep
[SQL disclosure disabled](#enable-detail-safely).

### Diagnose a rejected session parameter

From **0.5.0**, look for `config_file` and `field` on the PostgreSQL error.
For example, this typo stops the agent before the API opens.

```text
time=2026-12-17T09:10:00.123Z level=ERROR event=startup_failed instance=monitor:5432 program=yama version=0.5.0 commit=unknown dirty=false api=v1 sqlstate=42704 config_file=config.yaml field=postgres.session_params.maxx_parallel_workers_per_gather component=postgres cause="unknown PostgreSQL session parameter" retryable=false exit_status=78 connect_timeout_ms=5000
```

Correct the key to `max_parallel_workers_per_gather` in the named file,
restart and check a new sample. An unregistered dotted setting can fail
without a `sqlstate` because the lookup succeeded but found no entry.

The agent logs one ERROR in text or JSON at any level. A rejection during
recovery, expansion or replacement produces `connection_failed` and closes
the API. Session setup adds no metric jobs to [statistics](#read-a-report).

For `42501`, check the phase. An anchor login denial exits 77. A denied
[session setting](agent.md#postgresql-session-parameters) exits 78 and
identifies the field. In `collection_failed` check `CONNECT` on the
alternate database and privileges required by the query.

### Check the wait before a retry

At INFO and DEBUG, the agent logs one `reconnecting` event just before
each retry. DEBUG also shows each temporary failure. ERROR hides retry
starts. The initial connection and a wait canceled by shutdown produce
no `reconnecting` event.

| Field | Meaning |
| --- | --- |
| `retry_attempt` | Retry number within this outage. It starts at 1, continues across changes of cause and resets after verified recovery. |
| `planned_delay_ms` | Wait selected after the previous failure, including any jitter. When that failure has a `connection_lost` record, this matches its `retry_in_ms`. |
| `actual_delay_ms` | Elapsed milliseconds from that failure to this retry. A slow log write or a scheduling delay can extend the wait. Connection time is separate. |

If the log rotates during an outage, check the previous files for the
same `instance` as well as the [current file](#find-the-current-log).
Rotation leaves the retry number and outage totals intact.

### Read a minute reminder

Only `connection_lost` gives the relative delay in `retry_in_ms`. A minute
reminder can arrive partway through that wait. Use the following fields
in `connection_unavailable` to see how far the outage has progressed.

| Field | Meaning |
| --- | --- |
| `repeats` | Additional failures with the same cause in this window. A reminder or a change of cause starts a new window. A window with no repeats produces no reminder. |
| `failed_attempts` | All failed attempts in this outage, including the initial loss and failures after a change of cause. |
| `outage_ms` | Milliseconds from the initial loss to this reminder, including time spent waiting. |
| `last_attempt_at` | UTC time when the most recent failed attempt finished, to the millisecond. |
| `next_attempt_at` | Scheduled UTC start of the retry following that failure, to the millisecond. The [delay includes jitter](postgres-connections.md#retry-timing) when enabled. |

For example, set both delays to `30s` and disable jitter. PostgreSQL is
starting up and returns `57P03` twice. The first retry starts at
`09:10:30.000Z` and takes 250 ms to fail. At INFO the PostgreSQL events
through the first minute look like this.

```text
time=2026-12-15T09:10:00.000Z level=ERROR event=connection_lost instance=monitor:5432 component=postgres cause="PostgreSQL connection unavailable" sqlstate=57P03 retryable=true connect_timeout_ms=5000 affected_metrics=2 retry_in_ms=30000
time=2026-12-15T09:10:30.000Z level=INFO event=reconnecting instance=monitor:5432 component=postgres retry_attempt=1 planned_delay_ms=30000 actual_delay_ms=30000
time=2026-12-15T09:11:00.000Z level=ERROR event=connection_unavailable instance=monitor:5432 component=postgres cause="PostgreSQL connection unavailable" sqlstate=57P03 retryable=true connect_timeout_ms=5000 affected_metrics=2 repeats=1 outage_ms=60000 failed_attempts=2 last_attempt_at=2026-12-15T09:10:30.250Z next_attempt_at=2026-12-15T09:11:00.250Z
```

At ERROR only the first and last lines appear. At the reminder, only
250 ms remain until the scheduled start of retry 2. If a retry
is already running, `next_attempt_at` can be in the past. Both timestamps
stay paired until the attempt finishes. A verified recovery closes the
outage and resets the totals for the next one. If the next login returns
`28P01`, expect `connection_failed` and exit 77.

## Diagnose housekeeping

At INFO or DEBUG, find `component=storage` and `event=storage_opened` once
per successful storage open at startup. Check `data_dir` for the absolute
agent directory and `compression_method` for the selected [table compression](storage-compression.md).
ERROR filtering hides this INFO event. Check `component=housekeeping` separately. These events
are independent of sampling and collector statistics.

| Event | Level | Meaning |
| --- | --- | --- |
| `housekeeping_checked` | DEBUG | Duration in `elapsed_ms`, configured `limit_bytes`, `removed_segments` and the last successful `measured_bytes` for this pass when available |
| `housekeeping_cleaned` | INFO | One summary per pass that removed at least one segment, including a pass that later encountered an error. |
| `housekeeping_failed` | ERROR | A maintenance operation failed. The first occurrence and each changed cause appear immediately. An unchanged cause repeats at most once per minute per operation. |
| `housekeeping_recovered` | INFO | The affected operation succeeded after a failure. |

For example, this pass removed three segments and reduced the agent's
disk allocation by 100 MiB.

```text
time=2026-12-21T08:00:00.000Z level=INFO event=housekeeping_cleaned instance=production component=housekeeping reason=age_and_size removed_segments=3 elapsed_ms=48 before_bytes=1048576000 after_bytes=943718400 freed_bytes=104857600
```

The `reason` is `age` for expired history, `size` for disk pressure or
`age_and_size` when both caused removals in the same pass. A segment held
by a reader counts in the pass that removes it, with its original reason.
A check that removes nothing produces no cleanup summary.

`before_bytes` and `after_bytes` measure allocated space in the agent
directory, including during age-only cleanup. `freed_bytes` is the net
decrease. Concurrent writes can offset part or all of the space released.
If allocation grows, the summary reports zero freed bytes and shows the
growth in the two measurements. When either reading is unavailable, the
summary includes `measurement=unavailable` and omits the missing reading
and `freed_bytes`.

The [live housekeeping block and charts](self-monitoring.md#check-housekeeping)
use worker observations at every log level. An age cleanup can measure
space for self-monitoring even when the INFO event is filtered out.
Sampling adds no periodic directory scan for housekeeping.

For `operation=measurement`, check Linux allocation support, permissions and the
contents of the managed directory. A failed scan suspends size deletion
for this pass. For `rotation` or `removal`, check free space and permissions.
A `segment_pinned` cause can clear when readers finish. For `capacity`
with `no_progress`, check the active segment, protected state and remaining
space. Raise the target if the files that must stay exceed it. Keep all
segment files together and let YAMA retry pending operations. Avoid manual
removal of individual files. See [storage and housekeeping](agent.md#storage-and-housekeeping).

## Diagnose Linux host sampling

For [OS metrics](os-metrics.md), look for `component=os_metrics` in the
agent log. INFO `os_metrics_identity` reports `kind=fqdn` or `kind=short`
when a usable identity first appears or changes. A switch between kinds
opens a different history. Check the local hostname and `/etc/hosts` if
you expected a qualified name.

ERROR `os_metrics_failed` identifies the affected `operation` and `cause`.
For `identity` check the hostname. For `host_info`, `cpu`, `memory`,
`network` or `io` inspect what the service can read in its namespace.
`unavailable` means an input could not be read, `invalid_data` flags
unexpected content, `limit` indicates a size or count bound and `timeout`
means the cycle ran out of time. For `persist` or `history` with `storage`,
check disk space, access and [storage diagnostics](#diagnose-housekeeping).

An unchanged failure repeats at most once per minute per operation.
A changed cause appears immediately. A later successful operation logs
INFO `os_metrics_recovered` once. OS events omit host readings, addresses
and raw errors. Counter resets and quiet disks can produce gaps without
errors. OS sampling does not contribute to SQL statistics.

## Diagnose self-monitoring

For gaps across multiple charts, look for `component=self_monitoring`
and `event=self_monitoring_failed` at ERROR. The `operation` identifies
`launch`, `sample`, `usage` (size snapshots), `usage_checkpoint` (periodic
checkpoints including any coincident snapshot) or `history`. Check free space and the
agent's access to its data directory. Each operation logs at most once
per minute during a continuous failure and emits `self_monitoring_recovered`
at INFO on its next success. A single missing line can instead indicate
an [unavailable measurement](self-monitoring.md#diagnose-missing-iops).
Sampling and current failures are independent of `log.stats.enabled`.

The same failure event identifies one-time operations. Check
`usage_restore` for missing or damaged recovery metadata in a nonempty
directory, `usage_replay` for errors reading recent data and `usage_save`
for errors at orderly shutdown. Each runs at most once per start or stop
and has no periodic retry. A restore or replay failure leaves the logical
size chart **Unavailable**. Other collection continues. A failed save
leaves the previous checkpoint in place. See the
[recovery instructions](self-monitoring.md#compare-sources).

For dashboard requests, follow [agent diagnostics](#diagnose-an-agent-request)
with `operation=self_status` or `operation=self_history`. A 404 gives
the DEBUG result `unavailable` and a 422 gives `range_limit`. Check the
directory hint for the former and shorten the period for the latter.
An older agent can reject `storage_by_source` with 400. The dashboard
reports this as `unavailable` for that panel only.

## Read a report

```json
{"time":"2026-12-15T09:11:00.000Z","level":"INFO","event":"stats","instance":"monitor:5432","component":"collector","interval":"1m0s","final":false,"metrics_enabled":2,"success":5,"failed":1,"skipped":0,"timeouts":0,"slow_queries":0,"query_avg_ms":12,"query_max_ms":18,"slowest_metric":"sessions","collection_avg_ms":14}
```

Each window reports elapsed `interval` and enabled metric count, then
resets the counters. Count each completed job once. A persisted multi
query or empty dynamic snapshot counts as one success. A six-output
group adds one to `metrics_enabled` and contributes one success and one
timing observation per successful run. A failed run adds one to `failed`
even when several outputs are invalid. Timeouts are part of `failed`,
slow queries are part of `success`, and skips are separate.
Each failure still counts during repeat suppression. Reporting continues during
outages, including empty windows. Connection attempts, discarded work and
unscheduled cycles add no jobs or skips. Recovery starts no new report
window and produces no final report.

Only successes contribute to client query average, maximum, slowest metric
and average full collection time including storage. Without successes the
timing fields disappear. On SIGINT or SIGTERM the agent drains workers,
excludes shutdown cancellations and
reports the partial window with `final=true`. Set `log.stats.enabled` to
`false` to suppress periodic and final reports.

## Enable detail safely

The first nonempty setting wins in order of `YAMA_LOG_LEVEL`, `log.level`,
then `info`. Both configured levels must be valid.

- `error` emits failures. Enabled INFO statistics still appear at every level.
- `info` adds startup identity, configuration summaries, service state,
  PostgreSQL retry starts, slow queries, cleanup summaries, recoveries
  and shutdown.
- `debug` adds `cycle_started`, skips and per-job details. Compare
  `query_ms` with `collection_ms` in `collection_completed` and check
  `query_source` for inline or file SQL.

Keep `include_sql: false` and restart with
`YAMA_LOG_LEVEL=debug ./bin/yama` for a diagnostic run. Normal records
and errors exclude credentials, DSNs, result values and SQL. Only DEBUG
with `include_sql: true` prints escaped inline SQL once per enabled query
at startup, including each inline version variant even if excluded on
this host. Literals and comments can expose secrets in logs and
archives. [File queries](metrics.md#queries-in-sql-files) expose metadata
only, even with this option enabled.

## Dashboard logging

One `yama-web` process logs for all its [configured agents](dashboard.md#configure-multiple-agents).
The [example](../configs/webui.yaml.example) enables managed files.
Omitting `log` and leaving `YAMA_WEB_LOG_LEVEL` unset gives INFO text on
stderr without creating files. For managed files the following settings
in `webui.yaml` give the example's defaults. Restart after editing.

```yaml
ui:
  name: ""
  listen: ":19269"
log:
  output: file
  dir: "./logs"
```

| Setting | Default | Choices |
| --- | --- | --- |
| `log.level` | `info` | `error`, `info`, `debug` |
| `log.output` | `stderr` | `stderr`, `file`, `both` for identical records on disk and stderr |
| `log.dir` | Unset | Nonblank path required for `file` or `both`, absolute or relative to the process working directory |
| `log.format` | `text` | `text` for key-value lines or `json` for one object per line |
| `log.file_mask` | `yama-web-{ui.name}-{date}-{seq}.log` | One portable filename |
| `log.rotation.enabled`, `log.rotation.compress` | Both `true` | Booleans |
| `log.rotation.interval`, `log.rotation.retention` | `24h`, `7d` | Positive durations or integer seconds. Retention also accepts whole days. |
| `log.rotation.max_size`, `log.rotation.max_total_size` | `100MB`, `1GB` | Positive whole decimal `B`, `KB`, `MB` or `GB` |

Use `YAMA_WEB_LOG_LEVEL=debug ./bin/yama-web` for a diagnostic run. A
nonempty override takes priority. Both level settings must be valid.
`YAMA_LOG_LEVEL` controls the collector separately. Unknown or duplicate
keys, nulls, wrong types and out-of-range values fail startup. The dashboard
rejects collector options `log.stats`, `log.include_sql` and
`log.slow_query_threshold_pct`.

### Find the dashboard log

Set `ui.name` to a stable string such as `ops` to use it as `instance` and
the filename identity. A blank or omitted name uses the local hostname
and the configured `ui.listen` port. On host `lab` both the example and
the [sandbox](../sandbox/configs/webui.yaml) use `instance=lab:19269` and
`yama-web-lab-19269-2026-12-15-1.log` for the first file on 2026-12-15 UTC.
When [changing ports](dashboard.md#migrate-network-ports) with no explicit
name, update collectors that match the instance, filenames or
`.yama-start` marker path. Manage [archive retention](#manage-archives)
for the previous identity separately.

Even with stderr alone and no file mask, a nonblank `ui.name` may contain
only Unicode letters, marks and numbers, ordinary spaces, periods,
underscores, parentheses, commas, plus signs and hyphens. A single `%`
may follow those characters at the end. For example, `ops (west)` works
with stderr alone, while `ops:west` fails startup because it contains a colon.

Use `{ui.name}`, `{date}` and `{seq}` exactly once each in any order.
Separate neighboring `{ui.name}` and `{seq}` with at least one non-digit.
For example, `{date}_{ui.name}_{seq}.log` gives `2026-12-15_ops_1.log`.
`{agent.name}` is reserved for the collector. The same
[portable name, length and suffix rules](#choose-a-destination) apply
to dashboard files and whenever a mask is supplied, even for stderr. Set
an explicit portable `ui.name` if the hostname is unsuitable for filenames.

With rotation enabled, run this in Bash from the dashboard working directory
after the first record. For the sandbox, run it from `sandbox/`.
Set `ui=ops` for that explicit name. Adjust both paths if you changed
`log.dir`.

```bash
ui="$(hostname)-19269"
if active=$(tail -n 1 -- "./logs/.yama-web-$ui.yama-start") && [ -n "$active" ]; then
  tail -n 30 -- "./logs/$active"
fi
```

Repeat after a rotation to find the new file. With rotation disabled the
dashboard skips this marker. Inspect its open files, for example with
`lsof -p` and the dashboard PID on Linux.

### Diagnose an agent request

Look for `agent_id` matching the directory entry. Each record also has
UTC millisecond `time`, uppercase `level`, `event`, `instance` and `component`.
A healthy refresh writes nothing at INFO. For example, these two entries
show the first failed read of one series and eventual success after four
failed attempts.

```text
time=2026-12-15T09:10:00.123Z level=ERROR event=agent_request_failed instance=ops agent_id=east component=agent operation=series graph=Load metric=busy cause=http_status http_status=503 scope=operation
time=2026-12-15T09:10:20.456Z level=INFO event=agent_recovered instance=ops agent_id=east component=agent operation=series graph=Load metric=busy scope=operation failed_attempts=4
```

| Event | Meaning |
| --- | --- |
| `agent_request_failed` (ERROR) | First failure or changed cause, including a changed HTTP status. |
| `agent_failure_repeated` (ERROR) | The next identical failure after at least one minute reports `repeats` since the previous notice. No timer sends idle notices. |
| `agent_recovered` (INFO) | A matching operation started after the last failure and succeeded. `failed_attempts` includes grouped failures. |
| `agent_request` (DEBUG) | Each attempt with `duration_ms` and `result` of `success`, `failure`, `canceled`, `source_changed`, `host_changed`, `queued`, `unavailable` or `range_limit`. |

- For `scope=connection`, check the agent's listener and network.
  `connection_refused` and `connection_failed` affect one agent across all
  tabs and operations. Any successful operation on that agent can confirm
  contact again.
- For `scope=operation`, check the affected `operation`. `source` covers
  discovery and directory checks, `series` reads a chart series and `family`
  reads one dynamic history. `timeout`, `invalid_response`, `http_status`,
  `dynamic_busy` and `dynamic_unsupported` stay local to that operation and
  configured metric or family. A numeric `http_status` helps diagnose HTTP
  failures. Only a matching success clears the incident.
- A split family read counts once. Every part must succeed. Expected range
  splitting, verified source changes, canceled requests and time spent
  waiting for a local slot do not open incidents. Late completions cannot
  reverse newer transitions.

For a [family rate chart](graphs.md#rates-by-database) with `reset_family`,
each requested history has its own `operation=family` entry at DEBUG.
If the counter read fails first, the reset read can be skipped. A failure
in either history leaves the panel unavailable. A successful empty reset
history supplies no reset evidence and opens no incident.

For [derived charts](graphs.md#derived-values), look for `operation=history`
per named input and `operation=family` per dynamic input, including a
ratio denominator or reset gauge. A page failure withholds the required
history. A local page limit gives `range_limit` at DEBUG. Shorten the range
or lookback. If reads succeed but the chart has gaps, check the stored
types, timestamps, membership and denominator. An undefined result alone
opens no incident.

For [sampled thresholds](graphs.md#sampled-thresholds), `operation=history`
covers all pages of one configured gauge in a panel request. A missing
reading in a verified empty history is a success. A failed page discards
the entire reference. A wrong type gives `invalid_response`. The local
page budget appears as `range_limit` at DEBUG and leaves incidents unchanged.
The chart can still display the observations and other references.

An [omission count](graphs.md#family-omissions) uses the same
`operation=history` policy and shares the sampled threshold budget.
An invalid count gives `invalid_response`. A missing opening count
alone opens no incident. A failed page discards the entire count history
for that request. Only a later complete read can confirm recovery. A
verified source change invalidates the panel without opening an incident.

For [OS panels](graphs.md#os-panels), `os_history` reads a
chart, `os_info` reads the table and `os_info_history` reads a drawer page.
Operation failures are tracked per agent, graph and applicable metric
or family. Only a later complete success for that operation clears one.
Host changes, disabled groups, missing capability, local queue waits and
range limits do not open incidents. Check the [agent's OS events](#diagnose-linux-host-sampling)
if a reading is missing despite a successful request.

For [family status](graphs.md#family-status), `operation=latest` identifies
the configured text metric. A verified absence is a successful read.
An unknown code or wrong type gives `cause=invalid_response`. These failures
follow the ordinary operation repeat and recovery rules. The chart keeps
verified readings and reports **No confirmed status** in the
[title details](charts.md#open-chart-details). A stored **Poll failed**
can accompany a successful latest read. Check the agent's logs for the
collection failure. A source conflict
invalidates the entire panel. Logs omit returned values and status text.

For a SQL [metric table](charts.md#inspect-metric-history) or
[records panel](graphs.md#records-panels), look for
`component=agent` with `operation=latest` for a row or `operation=history`
for a drawer page. A confirmed missing value or empty page counts as a
successful read. A plain 404 on `/latest` cannot confirm absence. A 404
on `/history` can mean the agent needs upgrading. A successful row refresh
leaves a history incident open until a later page request succeeds for
the same agent and metric. For `cause=timeout`, check
[`agents.<id>.timeout`](dashboard.md#configure-multiple-agents) (default `5s`).

For records, `cause=invalid_response` can mean a non-text point or an
invalid envelope. Check the [snapshot format](api.md#read-records-snapshots)
at the affected cutoff or on the entire page, including both endpoints.
The dashboard withholds an invalid page and keeps field names and values
out of diagnostics. A successful empty snapshot is a valid reading.

These are observations of existing API calls. The dashboard adds no probes,
access log or statistics. A recovery confirms neither PostgreSQL connectivity
nor the duration of an outage. Check [sample freshness](api.md#read-a-series)
and [collector errors](#investigate-a-missing-sample) separately. Restarting
the dashboard clears incident counts.

Diagnostics include plain configured `graph`, `metric` and `family` names
when safe. Display labels, cursors, request URLs, browser arguments,
credentials, raw errors, response bodies and sample values stay out of
these records even at DEBUG. Use non-sensitive identifiers and
configuration paths.

### Check dashboard startup and shutdown

INFO adds `startup` with `program`, `version`, `commit`, `dirty` and `api`,
then `ready` with `scheme` (`http` or `https` from 0.36.0), `address`,
`agents` and `refresh_interval_ms`. At ERROR,
successful startup is silent. Use `yama-web --version` offline at any level.
Invalid system settings or unresolved input paths produce `startup_failed`
on stderr. After logging opens, check the selected destination for TLS,
graph and bind errors. Startup failures carry build identity. Use local paths for
`--config`, `--graphs`, agent graph overrides and `log.dir`. Diagnostics hide
paths that look like URLs or contain credentials or query strings.

Keep stderr available. A busy file, conflicting input, or failure to open,
write, rotate or close output reports `logging_failed` there and exits
with status 1, including in `both` mode. Keep `webui.yaml`, TLS inputs,
`--graphs` and all per-agent graph files out of the log directory. The writer protects
those inputs during creation and maintenance. An archive cleanup or
compression failure emits `archive_maintenance_failed` and service continues.

For [direct HTTPS](dashboard.md#serve-https-directly), a bad certificate,
key or CA causes one ERROR `startup_failed` with `component=config` and
the relevant setting. Check file permissions, the PEM chain, matching key,
server purpose and validity dates. The dashboard exits before listening.
TLS handshake failures can produce ERROR `server_error` with `component=http`.
Check the client's trust store, hostname and TLS version. These records
omit raw TLS errors and private input. They have no repeat or recovery events.

`render_failed`, `zoom_encoding_failed`, `response_failed` and `server_error`
describe local rendering, response or HTTP server failures. On SIGINT or
SIGTERM the dashboard logs `shutdown_requested` with `reason=signal` at
INFO, stops accepting requests and allows ten seconds for HTTP shutdown.
Look for `status` on `shutdown_completed` at INFO. `serve_failed` and
`shutdown_failed` indicate an abnormal exit. Output closes after HTTP
shutdown. See the
[upgrade and rollback steps](dashboard.md#dashboard-logging-in-030).

## Use one writer per log

Use a private, writable directory on a local filesystem with OS locking.
In a shared directory, give each agent and dashboard a distinct identity.
Reserve disjoint names for their masks, gzip archives and support files.
Check for overlaps on the target filesystem, including case folding.
An overlapping custom mask could bring another process's closed archives
under the wrong retention policy.

| Process | Identity lock | First-write marker |
| --- | --- | --- |
| Agent | `.yama-<agent>.yama-lock` | `.yama-<agent>.yama-start` |
| Dashboard | `.yama-web-<ui>.yama-lock` | `.yama-web-<ui>.yama-start` |

Here `<agent>` and `<ui>` are the filename identities. Reserve `web-<ui>`
for the dashboard. For example, `agent.name: web-ops` conflicts with
`ui.name: ops` in the same directory even with different masks.
YAMA takes a nonblocking identity lock before choosing a file and holds
it through rotation. The lock is per directory and identity, independent of
mask, date and sequence. YAMA also locks the active regular file
by identity and claims its replacement before releasing it. Log files with
symbolic links or multiple hard links are rejected. Read-only followers
such as `tail` can still read the log.

If the destination is busy or its locks are unavailable, YAMA emits
`logging_failed` on stderr with `log.dir` and the conflicting path or cause.
It exits with status 1 before the agent opens storage or the dashboard listens.
Stop the other writer or choose a distinct destination. Leave the lock file
in place across restarts. The OS releases locks on exit, including after a
crash. Unix locks are advisory. Linux can detect an existing writer where
read leases work, and a program that ignores locks can still write later.
Keep external writers and rotation tools away. Use `output: stderr` when
another service manages the destination.

## Manage archives

YAMA creates missing log directories and uses the resolved directory for
the active log, support files and archives. Synchronous writes to a slow
destination can delay collection, dashboard requests and shutdown. Keep
custom paths out of version control.

With rotation enabled, YAMA changes files on the first write on a new UTC
day. It also changes files before writing to a nonempty log if its age
since the first write has reached `interval` or the next record would
exceed `max_size`. A single oversized record stays intact. The sequence
starts at 1 for each filename identity and UTC day.
New files use the next available number above the occupied sequence for that
day, counting both plain and `.gz` names. Closed files keep their basenames.

At restart, YAMA looks for the highest numeric sequence on the current UTC
day. It appends if that entry is a suitable plain file. If there is a `.gz`
at the highest sequence, YAMA opens a new file, even if the plain file also
exists. Sequence `10` sorts after `2`, and gaps stay closed. Set
`rotation.enabled` to `false` for append-only operation. This selects the
latest entry by UTC date then sequence, even across days, and appends if
that entry is a suitable plain file. If the latest entry is compressed, it
allocates a new file on the current UTC day. Append-only mode still takes
the locks and skips age markers, size and time rotation, compression and
cleanup.

Preserve the [first-write marker](#use-one-writer-per-log) to carry the
first-write time across restarts. When adopting a nonempty file without
a matching marker, YAMA uses the file's modification time. The writer
publishes a complete marker
atomically. Leftover `.yama-start-*` files from a crash do not block
restart. A malformed marker fails startup before a log is allocated and
remains available for inspection. With the writer stopped, move the invalid
marker aside before restarting so YAMA can derive the age from the file.
Marker publication needs a rename without replacement or hard links.

At startup and after rotation, a background worker handles archives whose
names match the current identity and mask exactly, with an optional lowercase
`.gz` suffix. It skips the active file, protected inputs, links, busy files
and unrelated names. It first expires archives by last write time, then
optionally compresses the remaining plain archives, adding `.gz` and
preserving their modification time. If their total on-disk bytes exceed
`max_total_size`, it removes the oldest by UTC date and numeric sequence
until they fit. Allow extra space for the active file and temporary files.

Gzip publication requires hard links in the log directory. Set
`rotation.compress: false` if the filesystem lacks support. The original
stays recoverable during compression until a complete gzip archive has been
published. An original left by failed compression still counts toward age
and byte limits. On shutdown, the worker has up to two seconds to finish or
cancel compression and clean up its temporary file.
On Windows, an open reader without delete sharing can delay removal of a
closed archive.

## Handle startup and disk errors

For `yama-web`, see [dashboard startup and shutdown](#check-dashboard-startup-and-shutdown).

On Linux, `credential_imported` at INFO with `component=config` confirms
that the local password was saved, verified and removed from the settings
file. It does not confirm a successful login. Normal reuse is silent.
For a local credential error, check the single ERROR `startup_failed`,
the configuration file, field and safe cause. Exit 78 occurs before login.
Check permissions and [restore access or re-enter the password](agent.md#local-postgresql-passwords).
Keep configuration contents and private files out of support bundles.

Missing or invalid agent settings produce `startup_failed` on stderr and
exit 78. For missing settings `yama-web` still exits 1. A configured
`sql_dir` must already exist before YAMA creates log directories.
With `sql_dir` and file or both output, YAMA needs the complete list of
SQL inputs before it can open the log safely. If it cannot load the metric
definitions, it reports one `startup_failed` error on stderr and exits with
status 78. Check the metrics path and correct the reported error.

Keep the log directory separate from configuration and SQL files. If a
generated destination identifies either input YAML or an enabled metric's
`query.file`, including through a hard or symbolic link, YAMA reports
`logging_failed` on stderr and exits with status 1. Path checks also prevent
creating a missing SQL input as a log, support file or directory.

Once the destination opens, check it for SQL file, storage, connection
and API startup failures. Startup errors include build identity even at ERROR.
Keep stderr available for `logging_failed`. Failure to create, open,
write, rotate or close the active log causes a controlled exit with
status 1 even in `both` mode. A permanent login or session setup failure keeps
its status 77 or 78 if logging also fails. Check permissions and free
space before restarting. Compression or cleanup errors emit `archive_maintenance_failed`
and service continues.

## Upgrade or downgrade

For `yama-web`, follow the [dashboard migration steps](dashboard.md#dashboard-logging-in-030).
For the removed `postgres.application_name` key in 0.5.0, PostgreSQL
retries and exit statuses, follow the
[agent migration steps](agent.md#upgrade-and-rollback).

Use [agent version](agent.md#check-the-agent-version) 0.2.0 or later for
managed log files. Configurations without `log.output` continue to use stderr.
Update filters to use `event` and use `stats` for routine successes.

If an unreleased development build used `log.file`, stop it and remove that
key. Set `log.dir` to the desired directory and use the default numbered
names or set `log.file_mask`. Keep legacy files as historical logs outside
the new filename namespace. Update any followers or shippers to use the
numbered files and restart with the new settings.

Before downgrading below 0.2.0, remove the `agent` and `log` sections and
restart with the older binary. History requires no migration.
