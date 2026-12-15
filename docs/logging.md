# Agent logging

[Documentation](README.md) · [Run the agent](agent.md)

With the [example configuration](../configs/config.yaml.example), look for
`ready` after startup and `stats` every minute in the
[current log](#find-the-current-log). Check stderr for early startup or
log file errors. These settings apply to `yama` only.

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
filename identity. The label is independent of PostgreSQL `application_name`
and the source ID used to read metric history.

Restart to apply changes. Use positive durations like `30s` or integer
seconds. Retention also accepts whole days of 24 hours. Use positive whole
sizes with decimal `B`, `KB`, `MB` or `GB`. Unknown fields, invalid types,
out-of-range values and overflow stop startup.

## Find the current log

With the default mask, the first files on 2026-12-15 UTC would be
`yama-monitor-5432-2026-12-15-1.log` on a host named `monitor` with the
shipped example settings, and `yama-sandbox-2026-12-15-1.log` and
`yama-agent-uat-2026-12-15-1.log` for the two sandbox agents.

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

For the [sandbox launcher](development.md#build-and-test), run the same
commands from `sandbox/` with `agent=sandbox` or `agent=agent-uat` in the
first line. Use the configured directory in both paths if you changed
`log.dir`. If rotation changes the marker or the file while you read it,
run the commands again. A single `tail -F` on a numbered path will not
follow the next numbered file. With rotation disabled, find the plain log
opened by the running agent in `log.dir`, for example with `lsof -p` and
the agent's PID on Linux.

## Investigate a missing sample

Match the [sample time](api.md#read-a-series) to the collection schedule.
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
| `connection_lost` | Check the PostgreSQL source and network. Confirmed connection failures share one incident with an `affected_metrics` count. A timeout alone stays metric-specific. |
| `skipped` above zero in `stats` | A previous job was still queued or running when due. Use DEBUG to find `collection_skipped` and its metric. Review [intervals and concurrency](agent.md#how-collection-is-scheduled). |
| `slow_query` | The job succeeded. Client query time reached the configured percentage of its effective timeout, excluding storage. At 80%, 800 ms qualifies with a 1 s timeout. Set `slow_query_threshold_pct` to an integer from 0 to 100. Zero disables detection. |

The first failure and each changed cause appear immediately. At INFO and
ERROR, identical failures accumulate into one-minute notices with `repeats`
(`collection_failure_repeated` or `connection_unavailable`). INFO also
reports the first slow success and groups further slow successes by minute.
DEBUG shows each occurrence. These rules work independently of statistics.

At INFO and DEBUG, `collection_recovered` and `connection_restored` give
`failed_attempts` and `outage_ms`. A successful job with a query completed
after the latest loss confirms connectivity. A faster success emits
`query_performance_recovered` after a slow period.

## Read a report

```json
{"time":"2026-12-15T09:11:00.000Z","level":"INFO","event":"stats","instance":"monitor:5432","component":"collector","interval":"1m0s","final":false,"metrics_enabled":2,"success":5,"failed":1,"skipped":0,"timeouts":0,"slow_queries":0,"query_avg_ms":12,"query_max_ms":18,"slowest_metric":"sessions","collection_avg_ms":14}
```

Each window reports elapsed `interval` and enabled metric count, then
resets the counters. Count each completed job once. A persisted multi
query or empty dynamic snapshot counts as one success. Timeouts are part
of `failed`, slow queries are part of `success`, and skips are separate.
Grouped errors still count individually.

Only successes contribute to client query average, maximum, slowest metric
and average full collection time including storage. Without successes the
timing fields disappear. Empty windows still produce reports. On SIGINT or
SIGTERM the agent drains workers, excludes shutdown cancellations and
reports the partial window with `final=true`. Set `log.stats.enabled` to
`false` to suppress periodic and final reports.

## Enable detail safely

The first nonempty setting wins in order of `YAMA_LOG_LEVEL`, `log.level`,
then `info`. Both configured levels must be valid.

- `error` emits failures. Enabled INFO statistics still appear at every level.
- `info` adds startup identity, configuration summaries, service state,
  slow queries, recoveries and shutdown.
- `debug` adds `cycle_started`, skips and per-job details. Compare
  `query_ms` with `collection_ms` in `collection_completed` and check
  `query_source` for inline or file SQL.

Keep `include_sql: false` and restart with
`YAMA_LOG_LEVEL=debug ./bin/yama` for a diagnostic run. Normal records
and errors exclude credentials, DSNs, result values and SQL. Only DEBUG
with `include_sql: true` prints escaped inline SQL once per enabled inline
metric at startup. Literals and comments can expose secrets in logs and
archives. [File queries](metrics.md#queries-in-sql-files) expose metadata
only, even with this option enabled.

## Use one writer per log

Use a private, writable directory on a local filesystem with OS locking.
In a shared directory, give each concurrent agent a distinct `agent.name`
and reserve disjoint filename namespaces for their masks, gzip archives and
support files. Check for overlaps on the target filesystem, including case
folding. Keep other files out of these reserved names.

YAMA acquires a nonblocking lock on `.yama-<agent>.yama-lock` before choosing
a file and holds it through rotation. The lock is per directory and filename
identity, independent of the mask. YAMA also locks the active regular file
by identity and claims its replacement before releasing it. Log files with
symbolic links or multiple hard links are rejected. Read-only followers
such as `tail` can still read the log.

If the destination is busy or its locks are unavailable, YAMA emits
`logging_failed` on stderr with `log.dir` and the conflicting path or cause.
It exits with status 1 before opening storage or connecting to PostgreSQL.
Stop the other writer or choose a distinct destination. Leave the lock file
in place across restarts. The OS releases locks on exit, including after a
crash. Unix locks are advisory. Linux can detect an existing writer where
read leases work, and a program that ignores locks can still write later.
Keep external writers and rotation tools away. Use `output: stderr` when
another service manages the destination.

## Manage archives

YAMA creates missing log directories and uses the resolved directory for
the active log, support files and archives. Synchronous writes to a slow
destination can delay collection. Keep custom paths out of version control.

With rotation enabled, YAMA changes files on the first write on a new UTC
day. It also changes files before writing to a nonempty log if its age
since the first write has reached `interval` or the next record would
exceed `max_size`. A single oversized record stays intact. The sequence
starts at 1 for each agent and UTC day.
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

Preserve `.yama-<agent>.yama-start` to carry the first-write time across
restarts. When adopting a nonempty file without a matching marker, YAMA
uses the file's modification time. The agent publishes a complete marker
atomically. Leftover `.yama-start-*` files from a crash do not block
restart. A malformed marker fails startup before a log is allocated and
remains available for inspection. With the agent stopped, move the invalid
marker aside before restarting so YAMA can derive the age from the file.
Marker publication needs a rename without replacement or hard links.

At startup and after rotation, a background worker handles archives whose
names match the current agent and mask exactly, with an optional lowercase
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
and byte limits. On shutdown, the worker has a bounded time to finish or
cancel compression and clean up its temporary file.
On Windows, an open reader without delete sharing can delay removal of a
closed archive.

## Handle startup and disk errors

Invalid agent settings produce `startup_failed` on stderr. A configured
`sql_dir` must already exist before YAMA creates log directories.
With `sql_dir` and file or both output, YAMA needs the complete list of
SQL inputs before it can open the log safely. If it cannot load the metric
definitions, it reports one `startup_failed` error on stderr and exits with
status 1. Check the metrics path and correct the reported error.

Keep the log directory separate from configuration and SQL files. If a
generated destination identifies either input YAML or an enabled metric's
`query.file`, including through a hard or symbolic link, YAMA reports
`logging_failed` on stderr and exits with status 1. Path checks also prevent
creating a missing SQL input as a log, support file or directory.

Once the destination opens, check it for SQL file, storage, connection
and API startup failures. Startup errors include build identity even at ERROR.
Keep stderr available for `logging_failed`. Failure to create, open,
write, rotate or close the active log causes a controlled exit with
status 1 even in `both` mode. Check permissions and free space before
restarting. Compression or cleanup errors emit `archive_maintenance_failed`
and service continues.

## Upgrade or downgrade

Use [agent version](agent.md#check-the-agent-version) 0.2.0 or later for
these settings. Configurations without `log.output` continue to use stderr.
Update filters to use `event` and use `stats` for routine successes.

If an unreleased development build used `log.file`, stop it and remove that
key. Set `log.dir` to the desired directory and use the default numbered
names or set `log.file_mask`. Keep legacy files as historical logs outside
the new filename namespace. Update any followers or shippers to use the
numbered files and restart with the new settings.

Before downgrading, remove the `agent` and `log` sections and restart with
the older binary. History requires no migration.
