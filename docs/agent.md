# Running the PostgreSQL agent

[Documentation](README.md)

[Version](#check-the-agent-version) · [Check files](#check-monitoring-files) · [Settings](#agent-settings) · [Start and stop](#start-and-stop) ·
[PostgreSQL outages](postgres-connections.md) · [systemd](#run-as-a-systemd-service) ·
[Schedule](#how-collection-is-scheduled) · [Storage](#keep-history-across-restarts) · [Upgrades](#upgrade-and-rollback)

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
from the repository root. The metrics template uses [version selection](metrics.md#select-sql-by-version-and-role)
and requires agent 0.18.0+. Preserve any existing local configuration.

```sh
cp configs/config.yaml.example ./config.yaml
cp configs/metrics.yaml.example ./metrics.yaml
```

Set `postgres.host`, `postgres.user` and the database connection details
for the monitored instance. An omitted or empty `api.listen` binds to
`:19260` on all interfaces, as in the example. Set it to
`"127.0.0.1:19260"` for local access only. For additional agents on
the same host, try 19261–19268 or choose other available
[TCP ports](../README.md#network-ports). Match each agent's address
and port in `webui.yaml` if using a dashboard.

## Check monitoring files

Use **`yama` 0.31.0+** to test one agent and one graph file before deployment.
Build with `make build`. From the repository root, try the examples offline.

```sh
./bin/yama --check-template --config configs/config.yaml.example \
  --metrics configs/metrics.yaml.example --graphs configs/graphs.yaml.example
```

Expect `status=ok`, one enabled job and `executed=0`. With no path flags,
the checks read `config.yaml`, `metrics.yaml` and `graphs.yaml` from the
working directory. Relative `sql_dir` paths also start there. Supply the
actual [graph file](graphs.md#graph-fields) for each agent. Use
`graphs: []` in a separate file if you have no panels. On `yama`,
`--graphs` requires exactly one check mode. Run `--version` separately.

Both modes load the YAML and all enabled SQL files, including every
[version variant](metrics.md#select-sql-by-version-and-role). They enforce
timeout limits and check graph inputs against published names and types.
The offline mode makes no network connections. Neither mode opens history,
imports a password, edits files, writes service logs, listens or schedules
work. A pass gives no assurance about stored history, filesystem write
permissions, available ports or the settings in `webui.yaml`.

### Test the SQL

Use trusted queries on a **disposable PostgreSQL fixture**. Prepare a
private `fixture.yaml` from the agent settings. Set the fixture host, port,
database and user. Check every job's `database` override. Give the role
`CONNECT` on the anchor and target databases and only the privileges
needed to read the monitored objects and apply the configured session
settings. Use realistic timeouts. The check uses that file's password or
the normal environment fallback. It cannot read a password saved in the
agent's data directory. With `postgres.password` omitted, run in Bash.

```bash
(
  IFS= read -rs -p 'Fixture PostgreSQL password: ' PG_PASSWORD
  echo
  PG_PASSWORD="$PG_PASSWORD" ./bin/yama --check-fixture \
    --config fixture.yaml --metrics metrics.yaml --graphs graphs.yaml
)
```

Only after the file checks pass does the agent connect. It uses the
configured connection limit and connect timeout, with one worker and
no retry loop. Each selected job gets its effective query timeout for
acquisition, any role and extension checks and the statement. The same
session runs these checks and the query in a read-only transaction.
YAMA rolls back and discards the results. Read-only mode blocks ordinary
persistent writes. Functions can still have external effects and queries
can consume resources or take locks.

Read the [check results](logging.md#read-check-results) before deploying.
Repeat on each relevant PostgreSQL major and role. A skipped job has
no SQL coverage. Test representative rows as well as empty results.

### Deploy or roll back

1. Keep a private copy of the last working YAML and SQL files. Follow the
   [backup guidance](#upgrade-and-rollback) before changes to stored data.
2. Run both checks on the candidate files, then run the offline check
   again with the intended service settings. Keep fixture credentials
   separate. A failed check leaves the running processes unchanged.
3. Install the validated files. Restart `yama` for changed settings,
   metrics or SQL and `yama-web` for changed dashboard files. Verify a
   [fresh sample](api.md#read-a-series) and the affected panels.
4. If verification fails, restore the working files, restart the affected
   processes and repeat the sample and panel checks. YAMA loads files at
   startup. There is no live reload or automatic rollback. These checks
   require no YAML or history migration.

## Agent settings

| Field | Default | Meaning |
| --- | --- | --- |
| `agent.name` | Local hostname and PostgreSQL port | Log instance label, filename identity and storage directory name |
| `log` | INFO text on stderr | [Agent logging](logging.md) including statistics and rotation. The example selects file output. |
| `log.dir` | Required for `file` and `both` | Log directory relative to the working directory, or an absolute path. The example uses `./logs`. |
| `log.file_mask` | `yama-{agent.name}-{date}-{seq}.log` | [Filename template](logging.md#choose-a-destination) with the agent identity, UTC date and numeric sequence. |
| `postgres.host` | Required | Monitored PostgreSQL host |
| `postgres.port` | `5432` | PostgreSQL port from 1 to 65535 |
| `postgres.database` | `postgres` | Anchor for startup, source identity, cycle role checks and [jobs without a database](metrics.md#choose-a-database-for-a-job) |
| `postgres.user` | Required | Role with permission to execute the configured queries |
| `postgres.password` | Omitted | On Linux, a nonempty value starts [local import or rotation](#local-postgresql-passwords). Without a local credential, empty or omitted uses `PG_PASSWORD`. |
| `postgres.sslmode` | `prefer` | PostgreSQL connection SSL mode |
| `postgres.session_params` | Inherit settings except for the application name | [Overrides for each new PostgreSQL session](#postgresql-session-parameters) |
| `postgres.session_params.application_name` | `PGAPPNAME`, then `yama monitoring` | [Session name in `pg_stat_activity`](#finding-agent-sessions) |
| `postgres.max_db_connections` | `1` | Maximum concurrent PostgreSQL connections across all databases, integer at least 1 |
| `postgres.connect_timeout` | `5s` | Time limit for one connection attempt, including session setup and the initial ping |
| `postgres.reconnect.initial_delay` | `2s` | First retry delay before jitter |
| `postgres.reconnect.max_delay` | `30s` | Retry delay cap, at least `initial_delay` |
| `postgres.reconnect.jitter` | `true` | Randomize each wait between half and all of the current delay |
| `collector.interval` | `10s` | Default collection interval |
| `collector.query_timeout` | `3s` | Default timeout per metric query |
| `os_metrics` | All groups off | [Linux host information and performance](os-metrics.md) on the machine running `yama` |
| `sql_dir` | Unset | Optional directory for query files, relative to the working directory if the path is relative |
| `storage.data_dir` | `./data` | Writable parent of `yama-{agent.name}`, relative to the working directory |
| `storage.compression_method` | `snappy` | Compression for new Badger tables. The template selects `zstd-1`. Choose `none`, `snappy`, `zstd-1`, `zstd-3`, `zstd-6` or `zstd-10` and restart the agent. |
| `api.listen` | `:19260` | HTTP listen address for the agent |

Use positive durations such as `5s` or integer seconds. The global query
timeout must fit within the global interval. A metric's effective
`query_timeout` must be at most its effective `interval`, after applying
any overrides. For example, use `interval: 1s` and `query_timeout: 1s`
together when the global timeout is `3s`. The [connection and retry timers](postgres-connections.md#retry-timing)
are independent and can exceed the collection interval.

### Local PostgreSQL passwords

**Linux agent 0.19.0 and later.** For unattended password authentication,
use a private copy of `config.yaml`. On other platforms the inline
password stays in the file.

1. Stop the agent. Use a settings file owned by the service account,
   mode `0600`, in a dedicated writable directory, mode `0700`. Keep
   metrics, SQL and executables out of that directory. The service
   account must own both the file and its directory. Neither may be
   writable by the group or others. Avoid links to the file or directory.
   Do not edit the file while YAMA starts.
2. Add a nonempty `password` under `postgres` in that file. Use a
   quoted scalar and avoid anchors, aliases, merge keys and extra
   YAML documents. Keep the value out of comments, shell history,
   editor backups, deployment templates and version control. Local
   import limits the decoded password to 16 MiB to bound memory use
   when reading a damaged credential file.
3. Start the agent. It saves and verifies the credential, then removes
   the `password` entry. YAMA adds no setting or comment. For an ordinary
   single-line entry, only that line disappears. Flow mappings and
   multiline values may require YAML reformatting.
   This happens before login, even during an outage. If startup fails,
   check the file privately. A failure before replacement leaves the
   original password in place.
4. Look for `credential_imported` at INFO and check that the password
   is gone from the file. Verify a fresh metric and restart once to check
   reuse. The settings file can be read-only during reuse.

An imported file contains a `postgres` section like this one.

```yaml
postgres:
  host: localhost
  port: 5432
  database: postgres
  user: yama
```

The agent keeps the key in `.pg.k` (0400) and the encrypted password in
`.pg.e` (0600). Both files live in
`storage.data_dir/yama-{agent.name}/` (0700), owned by the service user.
These files stay beside the catalog across segment rotation and cleanup.
The key file holds random bytes. YAMA derives the encryption key using
the Linux machine ID and HKDF-SHA-256, then uses AES-256-GCM with the
exact configured host, effective port and role. Changing only the database
keeps the credential and selects [different history](#keep-history-across-restarts).
Changing the agent name or default hostname-port name selects another directory.

**Protect the entire directory and backups as secrets.** A copied directory
on a machine with a different ID fails normal reuse. Anyone with both files
and the original machine ID can recover the password. This includes a full
clone that retains that ID. File permissions cannot protect against root
or processes running as the agent. Rotate credentials exposed in earlier
copies. Removing a YAML field does not erase previous revisions.

#### Rotate, recover or change authentication

- To rotate, stop YAMA, add a new `password` under `postgres` and
  restart. Use the same procedure after a changed host, port, role or
  machine ID, or loss of a file. Fix unsafe paths and permissions first.
  Verification checks the saved value. PostgreSQL can still reject that
  value with [exit 77](postgres-connections.md#when-the-agent-stops).
- Either private file selects local storage on Linux.
  An incomplete, damaged or incompatible pair gives exit 78 before
  login. The agent will not try a password from the environment instead.
  An explicitly supplied nonempty inline password takes precedence.
- If a write was interrupted, keep the settings file private and restart
  with the inline password. The agent checks any `.pg.k.tmp` or
  `.pg.e.tmp` file before retrying. Treat these files as secrets
  too. Resolve interrupted writes before switching authentication methods.
- To leave local mode, stop the agent, secure a backup, remove any
  inline password and move both credential files together to a secure
  location outside the agent directory. Keep the history files in place.
- **Losing both files has the same effect.** With no credential files
  left, the agent can use `PG_PASSWORD` or driver
  defaults such as `PGPASSFILE`, or connect with peer authentication.
  Environment and driver credentials are never imported. Prefer a protected
  passfile or peer authentication for a service with immutable configuration.

### Storage and housekeeping

Each agent opens one directory under `storage.data_dir`. With a common
parent, two agents can use these settings in their respective files.

```yaml
agent:
  name: production       # use a different name, such as uat, in the second file
storage:
  data_dir: /srv/yama/data
housekeeping:
  enabled: true
  retention: 30d
  retention_max_size: 1GB
  check_interval: 5m
```

This creates or reopens `/srv/yama/data/yama-production`. The second
agent would use `/srv/yama/data/yama-uat`. The limits apply independently
to each child. Give the service account write access to the parent. Keep
configuration, SQL, logs and unrelated files outside the managed children.
Two processes cannot open the same child. Use distinct API ports.

A blank name selects the local hostname, a hyphen and the effective
PostgreSQL port. Choose an explicit stable name to keep history through
host or port changes. Use a portable filename component of at most 250
bytes using ASCII letters, digits, dots, underscores or hyphens. Avoid
leading or trailing dots and reserved Windows device names. See the
resolved path in the `storage_opened` event. Renaming the
agent selects another store. Its former directory still consumes space.

The example shows all four defaults. Restart the agent after editing YAML.

| Field | Effect |
| --- | --- |
| `enabled` | Set to `false` to suspend new deletions and age filtering. Collection and segment rotation continue. |
| `retention` | Keep the last 30 days by default. Accept positive durations such as `12h`, integer seconds, or whole 24-hour days. Use integer `0` to disable the age limit. |
| `retention_max_size` | Target allocated bytes across SQL, self and OS history. Use positive whole `B`, `KB`, `MB` or `GB` units. `1GB` is 1,000,000,000 bytes. Use integer `0` to disable the size limit. |
| `check_interval` | Periodic check interval as a positive duration or integer seconds. Checks also run at startup and after rotation. |

Both limits set to `0` have the same effect on new deletions as disabling
housekeeping. Validation still applies. To keep 14 days with no size limit,
set `retention: 14d` and `retention_max_size: 0`. For a size-only policy,
set `retention: 0` and `retention_max_size: 2GB`. Log rotation has its own
[retention settings](logging.md).

The worker first removes closed Badger segments entirely older than the
cutoff. Reads hide older records immediately and include the cutoff itself.
A partially expired segment can remain on disk. Lengthening the window
can reveal records that are still present. Once a segment retires, raw
history through its last timestamp stays unavailable across all sources,
including late writes. YAMA preserves the last scalar or dynamic value for
change detection and current state. It never inserts a graph point for
that value.

On Linux YAMA measures allocated file blocks in the agent directory.
The history size limit excludes the two local credential files.
At or above the size limit it removes the closed segment with the earliest
last observation, remeasures and repeats down to 95% of the limit. Size
pressure can therefore shorten the time window. This is a target with
temporary overshoot. Leave headroom for bursts, in-flight requests, the
active segment, compaction and retained state. No fixed percentage is
guaranteed. A reader can delay physical removal. An interrupted deletion
can finish even after disabling the policy. If the size limit stays the
same, the agent remeasures after that deletion and resumes the previous
size cleanup toward 95% while it can still reclaim space.

If a scan fails, the platform lacks Linux allocation counters or no safe
progress is possible, the agent reports the problem and keeps collecting.
Age cleanup can still operate without disk measurements. See
[housekeeping diagnostics](logging.md#diagnose-housekeeping) and
[Badger Disk Usage](self-monitoring.md#compare-storage-with-linux).

### Self-monitoring settings

By default YAMA collects agent health every 5s. Housekeeping applies the
same limits to PostgreSQL, self-monitoring and OS history. To opt out of
self sampling, add
`self_monitoring: {enabled: false}` at the top level of `config.yaml`
and restart the agent. To hide just the storage breakdown and stop
recording its samples, set `self_monitoring.storage_by_source.enabled`
to `false`. Internal accounting continues with either setting. Use
`self_monitoring.storage_by_source.checkpoint_interval` to control how
often counters are saved (default 60s, minimum 10s). See
[self-monitoring](self-monitoring.md) for recovery requirements, visibility,
Linux permissions and cleanup behavior.

### Linux host settings

With agent 0.16.0 or later, set `cpu: true` inside the example's
`os_metrics` section and restart `yama` to record CPU time and load.
Performance groups inherit `collector.interval` (10s by default) unless
you set `os_metrics.interval`. The minimum is 1s. The separate `host_info`
switch includes all visible IP addresses and checks every minute.
Review [access, filters and collection costs](os-metrics.md) before enabling
more groups. SQL collection and self-monitoring run independently.

## PostgreSQL session parameters

From **0.5.0**, edit `session_params` inside the existing `postgres` section
and restart `yama`. The [template](../configs/config.yaml.example),
[sandbox](../sandbox/config.yaml) and [UAT sandbox](../sandbox/config_uat.yaml)
enable the same three settings. The template leaves five more commented out.

```yaml
postgres:
  host: localhost
  user: yama
  session_params:
    application_name: "yama monitoring"
    max_parallel_workers_per_gather: 0
    default_transaction_read_only: on
    # work_mem: "16MB"
    # statement_timeout: "30s"
    # lock_timeout: "2s"
    # jit: off
    # search_path: "pg_catalog,public"
```

The explicit name takes precedence over `PGAPPNAME`. The other two settings
disable parallel query and make new transactions read-only by default.
Queries that write may now fail. Keep the monitoring role's grants limited
to what it needs. A transaction default alone cannot enforce those limits.

**Omitted settings inherit the session's normal values.** Omitting the map,
using `session_params: {}` or setting only the name leaves parallelism and
transaction mode under PostgreSQL control. The [application name](#finding-agent-sessions)
always has a fallback.

Use any session parameter the server and monitoring role allow. Each name
must start with an ASCII letter or underscore and continue with letters,
digits or underscores. The same rule applies to each part of a dotted name.
Names must be unique regardless of case. Use strings, booleans or numbers.
The agent passes their text to PostgreSQL, including units and quoted
whitespace. The application name requires a string. Nulls, nested values
and NUL bytes fail local validation before storage or login.

The agent sends the name at login, then applies the other settings in file
order before the first metric on each connection. Extra, replacement and
recovered connections follow the same sequence. Reusing a session skips
setup, so avoid changing its settings in metric SQL. Only the agent's
sessions change. The source ID and stored history stay the same.

For a dotted extension setting, the name must already be visible in
`pg_catalog.pg_settings` in that session. YAMA does not load extensions.
If the server is offline, validation against PostgreSQL waits for a
successful login. A confirmed rejection [stops the agent with exit 78](postgres-connections.md#when-the-agent-stops).

PostgreSQL's `statement_timeout` can cancel a statement before the agent's
deadline. A longer value cannot extend a metric's `query_timeout` or
the [connection budget](postgres-connections.md#retry-timing).

## Start and stop

Use a monitoring role that can connect to the anchor and each selected database and read
the views needed by the enabled SQL. Run the queries as that role to check
what it can see. For example, a successful `SELECT 1` says nothing about
which other sessions are visible in `pg_stat_activity`.

For a temporary run without a [local credential](#local-postgresql-passwords),
you can supply `PG_PASSWORD` in the process environment when required.
Both flags below show their default paths.

```sh
./bin/yama --config ./config.yaml --metrics ./metrics.yaml
printf 'yama exit status %s\n' "$?"
```

The agent validates both files, loads enabled SQL files and opens Badger.
It tries PostgreSQL once before opening the API. A temporary failure
keeps the process running with readable history. During an outage at
startup or later, collection waits for a verified connection, then starts
a fresh cycle. Missed samples remain gaps. Even with `ready` in the log
and **UP** on the dashboard, [check the latest sample time](api.md#read-a-series)
of a series saved on every poll, such as the default `select_1`.

| Exit | What to do |
| --- | --- |
| `0` | Normal stop. Start again when needed. |
| `1` | Check operational failures such as an unwritable log, unavailable storage or a busy API port. |
| `77` | PostgreSQL rejected authentication or denied access to the anchor. Check the role, password, database access and applicable server rules before restarting. |
| `78` | Check the reported configuration or session parameter, required SQL files, database name, certificate verification or another permanent connection error. |

Check stderr for early failures and [the current log](logging.md#find-the-current-log)
for [connection events](logging.md#follow-a-postgresql-outage). Use the
[PostgreSQL scenarios](postgres-connections.md) to identify the cause.
After exit 77 or 78, fix it before running the command again. Each launch
makes a fresh attempt. The agent reads credentials only at startup.

Use Ctrl+C or send SIGTERM to stop. Wait for the process to exit before
restarting it or copying the data directory. Shutdown interrupts retries,
cancels collection, waits for workers and closes storage.

## Run as a systemd service

For a **new** Linux installation, create a dedicated system user and group
named `yama` with no interactive login. From the built checkout, install
the binary, protected inputs and writable data and log directories.
Preserve existing files when [upgrading](#upgrade-and-rollback).

```sh
sudo install -o root -g root -m 0755 bin/yama /usr/local/bin/yama
sudo install -d -o root -g yama -m 0750 /etc/yama /var/lib/yama
sudo install -d -o yama -g yama -m 0700 /var/lib/yama/settings
sudo install -o yama -g yama -m 0600 configs/config.yaml.example /var/lib/yama/settings/config.yaml
sudo install -o root -g yama -m 0640 configs/metrics.yaml.example /etc/yama/metrics.yaml
sudo install -d -o yama -g yama -m 0700 /var/lib/yama/data /var/lib/yama/logs
```

Edit `/var/lib/yama/settings/config.yaml` as the service user. Set the
host, SSL mode, database and least-privilege PostgreSQL role. Follow the
[one-time import instructions](#local-postgresql-passwords) if needed.
Keep secrets out of the unit,
[service environment](https://man7.org/linux/man-pages/man5/systemd.exec.5.html),
command line and shell history. Set `api.listen` to `"127.0.0.1:19260"` for
local use and `log.output` to `stderr` for the journal. With file output,
the example's `./logs` resolves under `/var/lib/yama`, as does `./data`.
Give the service read access to any [SQL files](metrics.md#queries-in-sql-files)
and their directory.

Save the following as `/etc/systemd/system/yama.service` owned by root.

```ini
[Unit]
Description=YAMA PostgreSQL monitoring agent
After=network.target

[Service]
Type=simple
User=yama
Group=yama
WorkingDirectory=/var/lib/yama
ExecStart=/usr/local/bin/yama --config /var/lib/yama/settings/config.yaml --metrics /etc/yama/metrics.yaml
Restart=on-failure
RestartSec=10s
RestartPreventExitStatus=77 78
UMask=0077

[Install]
WantedBy=multi-user.target
```

Start the agent directly so systemd sees its exit status. Under these
[restart rules](https://manpages.debian.org/trixie/systemd/systemd.service.5.en.html),
an operational failure triggers a restart after ten seconds, subject to
start limits. Exits 77 and 78 leave the unit **failed** without automatic
restart. Keep them out of `SuccessExitStatus` so the failure remains visible.

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now yama.service
sudo systemctl status yama.service
sudo systemctl show yama.service -p Result -p ExecMainStatus -p NRestarts
sudo journalctl -u yama.service -b -n 50 --no-pager
```

On failure, inspect `ExecMainStatus` and the journal or configured file.
Correct the cause using the [exit table](#start-and-stop). Run
`sudo systemctl daemon-reload` after unit edits, then
`sudo systemctl restart yama.service`. Check status, logs and a fresh sample.
Use `sudo systemctl stop yama.service` for a planned stop.

**A manual start or a reboot with the unit enabled can try the same credentials
again.** If repairs must wait across a reboot,
[disable boot startup](https://man7.org/linux/man-pages/man1/systemctl.1.html) with
`sudo systemctl disable --now yama.service`. After repair, enable and start
it again. Check other supervisors and clients sharing the role separately.

## Finding agent sessions

At startup, `yama` uses the first nonblank value from
`postgres.session_params.application_name`, `PGAPPNAME` and
`yama monitoring`, in that order. Omit the nested name or leave it blank
to let the environment supply it. The agent sends the name on every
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

`SHOW` in a separate `psql` connection reports that client's settings.
To check an agent session, add a temporary [gauge](metrics.md#metric-types)
with the query `SELECT current_setting('max_parallel_workers_per_gather')::int`.
Restart the agent and check for a fresh sample of `0` with the template
settings. Remove the test metric and restart when finished.

## How collection is scheduled

The first cycle starts immediately after PostgreSQL verification. On each
wake the scheduler queues eligible jobs that are due. Each inherits
`collector.interval` unless it sets its own `interval`. Every sample in a cycle carries the
same UTC wake time, even if some queries finish later.

With [version and role selection](metrics.md#select-sql-by-version-and-role),
the scheduler first excludes incompatible versions. A cycle with restricted
jobs due starts or joins one shared role check. With only unrestricted
jobs there is no role check SQL. The check uses the existing pool and
`collector.query_timeout`, including the wait for a connection. A physical
session still unverified at first restricted use needs an additional check
within the job's own timeout, on the same connection as its query.

For [database-specific jobs](metrics.md#choose-a-database-for-a-job), the
cycle check uses `postgres.database`. The job verifies a new session in
its own database before executing restricted SQL. All sessions share
one pool. Switching a slot to another database closes the old connection
and repeats login, major version verification and session setup. The
job's timeout includes waiting for that slot. Keep related work together
where practical and group compatible outputs to reduce switches.

For [jobs with `extensions`](metrics.md#require-postgresql-extensions),
each eligible poll adds one catalog query. The wait for a slot, any
first-use role check, the catalog read and the configured SQL share the
job's deadline. All run on the same session. A missing extension counts
as a failed poll. The job stays on its own schedule.

Waiting for the shared check holds no worker. Unrestricted jobs can run
as capacity permits. During a slow check the scheduler keeps only the first
pending wake time per job. Excluded jobs keep their normal due times.
Reconnection starts a fresh cycle without replaying missed polls.

A [group](metrics.md#grouped-queries) occupies one worker and one connection
slot for one query. Its `interval` and `query_timeout` each inherit the
corresponding `collector` setting unless the group overrides it. One
deadline applies to the group. If the next poll comes due while the job
is queued or running, the scheduler skips the whole group once. Other
jobs keep their schedules and can use the remaining slots.

With `postgres.max_db_connections: 1`, queries run serially. Watch query
durations and the `skipped` count in [statistics](logging.md#read-a-report).
If jobs regularly overlap
their next due time, tune the SQL, lengthen intervals or raise the connection
limit if PostgreSQL has capacity.
Budget for up to `postgres.max_db_connections` connections per agent
alongside the application's normal load and other monitoring clients.

- The scheduler wakes when the next version-compatible job is due. A job with
  `interval: 1s` and a timeout of at most `1s` is due about every second,
  even when other metrics inherit a longer global interval.
- A **longer** per-metric interval (e.g. 30s inside a 5s global) collects
  only when due — every 30s — with no redundant work.
- If a metric's previous collection is still queued or running when it comes due
  again, the scheduler skips that metric (no queue pile-up) and it resumes on its
  next due cycle.

[`changes_only`](metrics.md#save-only-changes) only affects storage. The
query keeps its interval, timeout and connection budget. An unchanged value
counts as a successful poll even though the stored timestamp stays the same.

## Keep history across restarts

Reuse the same parent directory and agent identity. Badger separates SQL readings by
the exact effective PostgreSQL host, port and anchor database. Even switching between
`localhost` and `127.0.0.1` changes the source ID. Restoring the original
settings brings the retained history back into view. Replacing a cluster
behind an unchanged address continues the same history. For capacity
planning, one series saved every ten seconds adds 8,640 points per full
day. A shorter chart window leaves stored data intact.

A job's `database` leaves that source ID unchanged. Each published name
within the source belongs to one database. This includes scalar and
records readings, individual multi children, dynamic families, status
outputs and omission counts. The same name on a different source has
its own history.

At startup the agent checks all enabled jobs together, before login,
version or role selection and API service. It treats existing readings
without an explicit binding as anchor data, including sealed segments
and comparison values kept after retention. It reserves names for
alternate databases even if the first query never runs. These reservations
survive disabling or removing a job, rotation, retention and restart.
A conflicting assignment exits 78. Choose a fresh output name or a
separate directory instead of editing the catalog. Use the same precaution
if a database is recreated under its old name or a proxy changes clusters.

[OS history](os-metrics.md#identify-the-host) follows the agent host within
that directory. Set a stable `agent.name` before changing the PostgreSQL
port to keep the same directory. Self history spans the entire directory.

## Upgrade and rollback

**Extension checks require agent 0.30.0+.** Upgrade before adding
[`extensions`](metrics.md#require-postgresql-extensions). Upgrade
`yama-web` to 0.30.0+ for the dated missing extension label. To revert,
remove the optional panels and jobs or remove `extensions` wherever
the SQL is safe to run unconditionally. Remove the field even from
disabled jobs. Restart each affected program. The setting alone leaves
the storage format unchanged. Existing markers remain text history.

**Database selection requires agent 0.29.0+.** No dashboard upgrade is
needed. Jobs using the default database, including an explicit match for
`postgres.database`, keep the existing storage format.

1. Before enabling another database, stop the agent and save a protected
   copy of the binary, configuration and entire closed agent directory.
2. Upgrade `yama`, add [distinct database jobs](metrics.md#choose-a-database-for-a-job)
   and restart. The first registration of an enabled alternate database
   upgrades the directory catalog to version 2, even if login then fails.
   Older agents reject the directory.
3. To stop targeting a database on the current version, disable or remove
   its jobs and restart. Keep the directory to read retained history.
4. To run an older binary, stop the agent, preserve the upgraded directory
   separately and restore a matching configuration without per-job
   `database`. Use the pre-upgrade backup or a fresh directory. Readings
   collected since the backup stay in the upgraded directory.

For [records group outputs](metrics.md#record-vacuum-progress), upgrade
both programs to 0.28.0 or later. Remove the panel, output and SQL column
before reverting to an earlier version. Retained observations remain
readable as [text history](api.md#read-records-snapshots).

**0.19.0 changes Linux startup with an inline PostgreSQL password.**
Stop the service and save a protected copy of the old binary, settings
and complete closed data directory, including hidden files. For the
previous systemd setup, put the agent settings in the [private writable
directory](#run-as-a-systemd-service), update `--config` and run
`sudo systemctl daemon-reload`. Keep the metrics file under root control.
Securely retire any original plaintext configuration after migration.
Alternatively, remove the inline password and use external authentication.
Check the [import and restart](#local-postgresql-passwords) before rollout.

Older agents reject the new files in the store. To roll
back, stop the agent and restore the matching old configuration, unit,
binary and closed store. Preserve the newer directory separately. The
restored copy only includes readings through the backup time.

**0.18.0 adds optional [version and role selection](metrics.md#select-sql-by-version-and-role).**
Existing single-query jobs still run on either role. Upgrade each agent
before deploying `role` or `pg_version`. To roll back, restore the previous
metrics file or remove both selectors and keep one compatible `query` per
job. Disable or remove SQL unsafe for either role before restarting the
older agent. History needs no conversion.

**0.17.0 adds optional storage compression.** Omit the key to keep Snappy.
To change methods, keep the existing directory, restart the agent and check
`compression_method` in the INFO `storage_opened` event. Earlier tables
remain readable. Remove the key before switching back to 0.16.0.
See [disk, write and read measurements](storage-compression.md).

**0.16.0 adds optional Linux metrics.** Existing 0.15.0 files still work.
Before enabling OS collection, stop the agent and back up its complete
closed directory and YAML. Older agents may reject stores containing OS
series. Follow the [upgrade and rollback steps](os-metrics.md#upgrade-and-rollback)
to preserve a compatible copy.

**0.15.0 starts a new history.** There is no automatic migration. The
old flat Badger files remain in place and use additional disk space.

1. Stop the previous agent. Preserve its binary, YAML and original directory.
2. Remove `self_monitoring.retention` and
   `self_monitoring.retention_check_interval`. The new agent rejects both.
   Use `housekeeping.retention` and `housekeeping.check_interval` for the
   whole store. Check `retention_max_size` before starting.
3. Choose a stable `agent.name` and a writable parent. The former path
   can remain the parent. Start the agent, check `storage_opened` and
   verify that fresh readings arrive under its `yama-` child.
4. To roll back, stop 0.15.0 and restore the original agent, YAML and
   flat store. Keep the new child intact for a later upgrade. Never point
   the older process at that child or an individual segment.


**Rolling back across the 0.14.0 boundary.** Agents older than
0.14.0 can add series without registering them in the catalog.
This can silently undercount [storage by source](self-monitoring.md#compare-sources)
after you upgrade again.

1. Stop the agent and leave the original data directory untouched.
2. Remove the entire `self_monitoring` section, even if disabled. Set
   `storage.data_dir` to a separate empty directory before starting the older agent.
3. When upgrading again, stop the older agent and restore the original
   directory path and configuration. History collected during rollback
   stays in the separate directory.

**0.11.0 adds grouped queries.** Upgrade `yama` before adding any
`type: group` entries to `metrics.yaml`. Save the previous definitions,
SQL files and graph files. For the 0.11.0 upgrade, keep the same storage
directory and PostgreSQL target. See the [name mapping](metrics.md#keep-or-rename-existing-series)
before adopting the sandbox files. The existing v1 API and dashboard
work with the usual series and family names.

Before downgrading the agent, restore the standalone definitions and
their SQL files, including any that the group replaced. Remove every group
and `outputs` entry, even on disabled jobs. Restore the matching dashboard
files and restart the affected processes. Check the [latest sample](api.md#read-a-series)
under the original name. History needs no conversion.

**0.8.0 changes the default API port from 8080 to 19260.** To keep the
old default, set `api.listen` to `":8080"` before upgrading. Preserve any
explicit address, including a loopback binding such as `"127.0.0.1:8080"`.
To move the API, update the dashboard, other clients, proxies and
firewall rules with it. [Check a recent sample](api.md#read-a-series)
after restarting. For rollback, restore the previous addresses on both
ends before reverting the binary. See [mixed-version upgrades](dashboard.md#migrate-network-ports).

**0.6.0 adds text metrics, change-only storage and latest reads.** Install
agent 0.6.0 or later before adding `type: text` or `changes_only` to
`metrics.yaml` or using [latest reads with an optional cutoff](api.md#read-the-latest-value)
and [text history](api.md#read-text-history).
For the 0.6.0 upgrade, reuse the existing data directory and check
[collection](../README.md#2-check-collection-in-terminal-2)
after restarting. See the [role and version examples](metrics.md#record-server-role-and-version)
to opt in.

Before starting an older agent, remove all `changes_only` fields and all
`type: text` definitions, including disabled ones. Stop clients from calling
`/latest` and requesting `/data?type=text`. Agents before 0.6.0 leave
existing text records alone. Gaps from filtered
collection remain in numeric and snapshot history. To resume saving every
poll on 0.6.0, remove the flag or set it to `false` and restart.

**0.5.0 removes `postgres.application_name`.** Stop the agent and save the
current binary and protected configuration. Move the old value under
`postgres.session_params.application_name` and delete the former key.
Leaving the old key directly under `postgres` causes exit 78 even if
the new key is present. If you relied on `PGAPPNAME` or
the fallback name, you can leave the mapping out. Add the
[example overrides](#postgresql-session-parameters) only if wanted.

Check `yama --version`, restart and verify the [session name](#finding-agent-sessions)
and fresh samples. If setup fails, use the
[reported file and field](logging.md#diagnose-a-rejected-session-parameter)
to correct the setting before restarting. To return to 0.4.0, stop the
agent, restore the previous binary and remove the entire `session_params`
mapping. Restore `postgres.application_name` if previously configured.
Restart and check collection. No history conversion or dashboard changes
are needed.

**0.4.0 changes agent startup and exit statuses.** Before upgrading from
0.3.0, stop the agent and save the binary, unit, protected configuration
and a backup of the closed data directory. Apply the [restart exclusions](#run-as-a-systemd-service)
to every supervisor and reload systemd before starting the new binary.
Check the target and SSL mode because [an explicit login denial ends fallback](postgres-connections.md#when-the-agent-stops).
Update alerts to check sample age during outages. Check `yama --version`,
start the service and verify the exit policy, logs and sample timestamps.
HTTP v1, history, source identity and dashboard behavior are unchanged.

To return to 0.3.0, stop the agent, restore the previous binary and unit,
and remove `postgres.connect_timeout` and the entire `postgres.reconnect`
block before starting the older binary. Reload systemd, check access
before restarting and verify samples. The older agent exits on temporary
startup failure and can retry rejected logins. No data conversion is
needed. For earlier versions see [backup and rollback steps](dashboard.md#upgrade-and-rollback).
