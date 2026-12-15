# Running the PostgreSQL agent

[Documentation](README.md)

[Version](#check-the-agent-version) · [Settings](#agent-settings) · [Start and stop](#start-and-stop) ·
[Schedule](#how-collection-is-scheduled) · [Storage](#keep-history-across-restarts)

Run one `yama` process per PostgreSQL target. It executes
[metric queries](metrics.md), stores samples locally and serves the
[HTTP API](api.md). The [dashboard](dashboard.md) is optional.

## Check the agent version

Run `./bin/yama --version` on the host with the binary. The flag prints
one line and exits before loading settings, opening storage or using the
network. For example, a clean build prints
`yama 0.1.0 (commit: 4f8a2bc, api: v1)`.

The product number identifies the executable. `api: v1` identifies the
HTTP contract separately. The commit field shows the first seven characters
of the Git revision, or `unknown` if revision metadata is unavailable.
In a build with recorded local changes, `-dev` and `dirty` mark a review
build and its commit identifies the base revision. After reading agent
settings, `yama` logs its identity at INFO to the selected destination.
Startup failures include the identity even at ERROR.

Before upgrading an agent in a mixed deployment, check that the dashboard
can use the capabilities it needs from that agent. See
[dashboard upgrades and rollback](dashboard.md#upgrade-and-rollback).

## Configuration files

The binaries load their YAML files at startup. Paths default to the process
working directory. Use spaces for indentation. Unknown configuration fields
are rejected.

| File | Template | Reload by restarting |
| --- | --- | --- |
| `config.yaml` | [Agent settings](../configs/config.yaml.example) | `yama` |
| `metrics.yaml` | [Metric definitions](../configs/metrics.yaml.example) | `yama` |
| `webui.yaml` | [Dashboard settings](../configs/webui.yaml.example) | `yama-web` |
| `graphs.yaml` | [Panel definitions](../configs/graphs.yaml.example) | `yama-web` |

On a new checkout, run `make build` and copy the two agent examples
from the repository root. Preserve any existing local configuration.

```sh
cp configs/config.yaml.example ./config.yaml
cp configs/metrics.yaml.example ./metrics.yaml
```

Set `postgres.host`, `postgres.user` and the database connection details
for the monitored instance. The example binds `api.listen` to `:8080` on
all interfaces. Set it to `"127.0.0.1:8080"` for local access only. Match
the agent address and port in `webui.yaml` if using a dashboard.

## Agent settings

| Field | Default | Meaning |
| --- | --- | --- |
| `agent.name` | Local hostname and PostgreSQL port | Log instance label and filename identity |
| `log` | INFO text on stderr | [Agent logging](logging.md) including statistics and rotation. The example selects file output. |
| `log.dir` | Required for `file` and `both` | Log directory relative to the working directory, or an absolute path. The example uses `./logs`. |
| `log.file_mask` | `yama-{agent.name}-{date}-{seq}.log` | [Filename template](logging.md#choose-a-destination) with the agent identity, UTC date and numeric sequence. |
| `postgres.host` | Required | Monitored PostgreSQL host |
| `postgres.port` | `5432` | PostgreSQL port from 1 to 65535 |
| `postgres.database` | `postgres` | Database used for collection |
| `postgres.user` | Required | Role with permission to execute the configured queries |
| `postgres.password` | `PG_PASSWORD` if empty or omitted | Connection password |
| `postgres.sslmode` | `prefer` | PostgreSQL connection SSL mode |
| `postgres.application_name` | `PGAPPNAME`, then `yama monitoring` | Session name in `pg_stat_activity` |
| `postgres.max_db_connections` | `1` | Maximum concurrent PostgreSQL connections, integer at least 1 |
| `collector.interval` | `10s` | Default collection interval |
| `collector.query_timeout` | `3s` | Default timeout per metric query |
| `sql_dir` | Unset | Optional directory for query files, relative to the working directory if the path is relative |
| `storage.data_dir` | `./data` | Writable Badger directory, relative to the working directory |
| `api.listen` | `:8080` | HTTP listen address for the agent |

Use positive durations such as `5s` or integer seconds. The global timeout
must fit within the global interval. A metric's effective
`query_timeout` must be at most its effective `interval`, after applying
any overrides. For example, use `interval: 1s` and `query_timeout: 1s`
together when the global timeout is `3s`.

## Start and stop

Use a monitoring role that can connect to the selected database and read
the views needed by the enabled SQL. Run the queries as that role to check
what it can see. For example, a successful `SELECT 1` says nothing about
which other sessions are visible in `pg_stat_activity`.

If the file omits the password, set `PG_PASSWORD` in the process
environment when authentication requires it. Both flags below show
their default paths.

```sh
./bin/yama --config ./config.yaml --metrics ./metrics.yaml
```

The agent validates both files and loads enabled SQL files before opening
Badger and checking the PostgreSQL connection. A startup error exits the
process. Check stderr for agent settings and log file errors. Once logging
starts, [find the current log](logging.md#find-the-current-log) and check
for `startup_failed` or `ready` at the default level. After startup,
[check the sample time](api.md#read-a-series) and
[investigate gaps](logging.md#investigate-a-missing-sample).
A failed query leaves a gap and the scheduler tries again when due.

Use Ctrl+C or send SIGTERM to stop. Wait for the process to exit before
restarting it or copying the data directory. Shutdown cancels collection,
waits for workers and closes storage.

## Finding agent sessions

At startup, `yama` uses the first nonblank value from `postgres.application_name`,
`PGAPPNAME`, and `yama monitoring`, in that order. It sends the name on every
PostgreSQL connection, including replacements. Restart `yama` to apply a new
name. Changing the name alone preserves the source ID and metric history.

Run this query on the monitored instance to find sessions using the default name.

```sql
SELECT pid, application_name
FROM pg_stat_activity
WHERE application_name = 'yama monitoring';
```

For a custom name, filter on the value shown in `pg_stat_activity`. To avoid
truncation or escaping on standard PostgreSQL builds, use at most 63 printable
ASCII characters.

## How collection is scheduled

The first cycle starts immediately. On each wake the scheduler queues
all enabled metrics that are due. Each inherits `collector.interval`
unless it sets its own `interval`. Every sample in a cycle carries the
same UTC wake time, even if some queries finish later.

With `postgres.max_db_connections: 1`, queries run serially. Watch query
durations and the `skipped` count in [statistics](logging.md#read-a-report).
If jobs regularly overlap
their next due time, tune the SQL, lengthen intervals or raise the connection
limit if PostgreSQL has capacity.
Budget for up to `postgres.max_db_connections` connections per agent
alongside the application's normal load and other monitoring clients.

- The scheduler sets its timer for the earliest due metric. A metric with
  `interval: 1s` and a timeout of at most `1s` is due about every second,
  even when other metrics inherit a longer global interval.
- A **longer** per-metric interval (e.g. 30s inside a 5s global) collects
  only when due — every 30s — with no redundant work.
- If a metric's previous collection is still queued or running when it comes due
  again, the scheduler skips that metric (no queue pile-up) and it resumes on its
  next due cycle.

## Keep history across restarts

Reuse the same `storage.data_dir`. Badger separates history by the exact
effective PostgreSQL host, port and database. Even switching between
`localhost` and `127.0.0.1` changes the source ID. Restoring the original
settings brings its history back into view. Replacing a cluster behind an
unchanged address continues the same history. Use a separate directory
for each concurrent agent and assign distinct API ports on the same host.

YAMA writes samples without an expiration time and has no automatic
retention setting. Monitor free space on the data volume. For example,
one series collected every ten seconds adds 8,640 points per full day
of uninterrupted collection. A shorter chart window leaves stored data intact.

Before upgrading older installations, review
[backup and rollback steps](dashboard.md#upgrade-and-rollback).
