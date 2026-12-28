# Defining PostgreSQL metrics

[Documentation](README.md)

[PostgreSQL monitoring template](#postgresql-monitoring-template) · [Migrate byte histories](#migrate-byte-histories) ·
[Database](#choose-a-database-for-a-job) · [Version and role](#select-sql-by-version-and-role) · [Extensions](#require-postgresql-extensions) · [SQL files](#queries-in-sql-files) ·
[Types](#metric-types) · [Grouped queries](#grouped-queries) · [Records](#record-vacuum-progress) ·
[Large families](#bound-large-families) · [Family availability](#family-availability) · [Sandbox](#sandbox-activity-query) · [Series names](#keep-or-rename-existing-series) ·
[Changes only](#save-only-changes) · [Multi](#multi-metrics) · [Dynamic families](#dynamic-metric-families)

Start with [metrics.yaml.example](../configs/metrics.yaml.example) and the
[agent settings](agent.md#agent-settings).
Only `select_1` runs by default. To enable an optional
query, remove the first `# ` from each line of the item, including its
version ranges, SQL and any outputs. Restart `yama` after editing.

Before restarting, [check the files](agent.md#check-monitoring-files)
with `yama --check-template`. The offline check uses declarations
only. On a designated fixture, `--check-fixture` executes each eligible
job once and checks the result with the collector's decoders. A group
runs once for all its outputs. The check rejects duplicate multi aliases,
invalid result shapes, missing required extensions and failed role reads.
Only the selected SQL variant and the rows it returns are tested.

## PostgreSQL monitoring template

Use PostgreSQL 12+ with the [HTTPS sandbox](development.md#sandbox-https).
From the repository root, build the programs and check the configuration
without connecting to a database. Run the programs from `sandbox/` so
`sql_dir: ./sql` resolves correctly.

```sh
make build
bash sandbox/run.sh --certs-only
cd sandbox
../bin/yama --check-template --config configs/config.yaml --metrics configs/metrics.yaml --graphs configs/graphs.yaml
```

Expect `status=ok graphs=14 enabled=2 disabled=0 executed=0`. The
[offline check](agent.md#check-monitoring-files) loads both jobs and their SQL files.
It leaves PostgreSQL and [dashboard settings](../sandbox/configs/webui.yaml)
unchecked. To test the queries, use a [disposable fixture](agent.md#test-the-sql).

Work with a **private copy** of the [agent settings](../sandbox/configs/config.yaml)
on a Linux filesystem. Save it outside the repository as `$HOME/yama-lab/config.yaml`
with owner-only permissions. The inline password is public and for disposable
testing only. On Linux, the agent imports a nonempty inline password and can
rewrite the YAML before login. To use a [protected passfile](agent.md#local-postgresql-passwords),
omit `postgres.password` from the private copy and set `PGPASSFILE`.
Set `api.listen` to `127.0.0.1:19260` for local access and configure your
PostgreSQL target with a monitoring role that has `CONNECT` on the anchor
database. For a complete view of other users' states, waits and transaction
start times, the role also needs `pg_read_all_stats` privileges. Check
that `./data` and `./logs` are writable and that ports 19260 and 19269 are free.

Run these commands in separate terminals from `sandbox/`.

```sh
../bin/yama --config "$HOME/yama-lab/config.yaml" --metrics configs/metrics.yaml
../bin/yama-web --config configs/webui.yaml --graphs configs/graphs.yaml
```

[Verify the CA and browser trust](development.md#sandbox-https), open the
[local dashboard](https://127.0.0.1:19269), select **agent-example** in
**YAMA** and open **Workload** or **Activity**. The two
[jobs](../sandbox/configs/metrics.yaml) supply all 14
[graphs](../sandbox/configs/graphs.yaml). Both inherit the agent's
`collector.interval` of `5s` and `collector.query_timeout` of `3s`.
The remaining categories, including **Blocking Sessions & Heavyweight Locks**
and **Vacuum & Analyze**, are empty.

### Workload

The database job reads cumulative counters from `pg_stat_database`. It uses
[one query for PostgreSQL 12 and 13](../sandbox/sql/pg_stat_database_12_13.sql)
and [another for PostgreSQL 14+](../sandbox/sql/pg_stat_database.sql).
Allow two successful polls for rates to appear.

- **Transaction Rate Total** shows commits, rollbacks and their sum in
  transactions per second across all databases accepting connections.
  A reset in one database can be hidden by increases elsewhere.
- **Transaction Rate by Database** follows each database by OID across
  renames. A statistics reset or a counter decrease starts a new baseline.
  The query keeps the first 256 databases by OID and reports the remaining
  count in `stats_omitted`.

The two wait graphs share one [activity sample](../sandbox/sql/pg_stat_activity.sql).
They exclude the sampling PID and rows with an idle or NULL state.
Sessions idle in a transaction still count.
The `CPU` label means PostgreSQL reported no wait event.

- **Wait Event Types** counts sessions in 13 fixed categories and records
  zero for each absent category. PostgreSQL 12–18 reports `BufferPin`.
  [PostgreSQL 19](https://www.postgresql.org/docs/19/release-19.html)
  reports the broader `Buffer` type. Separate series preserve this
  distinction across upgrades. `InjectionPoint` has its own series.
  `Other` combines any unrecognized wait types.
- **Wait Events** breaks the same sample down by `type:event` or `CPU`,
  [inheriting the colors](graphs.md#inherit-group-colors) of known types.
  Events counted under `Other` retain their original keys and use automatic colors.
  The query returns every observed key. A sample with no matching sessions
  stores an empty snapshot. If a poll exceeds the agent's
  [256-key limit](#group-result-contract), the entire activity job misses that sample.

### Activity

Use the connection counts to see who is connected. These graphs include
idle clients and the sampling connection.

| Graph | What to look for |
| --- | --- |
| **Connections Utilization** | Client connections as a percentage of `max_connections`. The warning and critical thresholds are 90% and 95%. |
| **Connections by Database** and **Connections by User** | Up to 255 databases or login roles with the most connections. **Total** includes omitted groups. |
| **Connections by State** | The number of clients in each state and the total across all states. |

**Connection Rate by Database** and **Connection Rate by Status** require
PostgreSQL 14+. On both graphs, **Total** shows new connections per second
from the increase in `pg_stat_database.sessions` across databases accepting
connections. The database graph also shows up to 255 individual databases.
On the status graph, `abandoned`, `fatal` and `killed` count session endings.
The `normal` estimate subtracts those endings from starts and can include
open sessions. If those endings exceed starts, the estimate has a gap.
On PostgreSQL 12 and 13, both graphs report that data is unavailable.

Compare the four duration graphs to distinguish a long transaction from a
long stay in one state. Each colored segment shows one group's maximum at
sample time. The full column adds the visible maxima. Hover over a column
to read the individual durations.

- **Connections by State (Max Duration)** measures time since `state_change`.
  It excludes plain `idle` and shows `idle in transaction` and
  `idle in transaction (aborted)` separately.
- **Max Transaction Duration by User**, **Max Transaction Duration by Database**
  and **Max Transaction Duration by State** measure time since `xact_start`
  across state changes. They exclude the sampling session and rows with
  no transaction start. If an aborted session has a NULL `xact_start`,
  use the state duration graph to see how long it has been in that state.
  The user and database graphs each keep up to 256 groups with the longest
  open transactions.

**Upgrading the sandbox from 1.0.0** changes the total transaction counter
from `transactions.total` to `transactions.Total`. The new name starts a
[separate history](#keep-or-rename-existing-series). Update custom references
and deploy the SQL, metrics and graphs together.

See the [optional jobs](../configs/metrics.yaml.example)
and [matching graphs](../configs/graphs.yaml.example) for more examples.

### Migrate byte histories

1. Back up the deployed SQL, metrics and graphs. Check that the dashboard
   and template checker support automatic byte targets.
   Existing fixed MB and GB graphs remain valid.
2. Change the SQL alias and matching output together. Replace
   `database_size_mb` with `database_size_bytes` and `temp_mb` with
   `temp_bytes` where present. Remove decimal division and return numeric
   bytes. Reuse the existing size poll and keep `temp_bytes_by_database`
   if it already stores bytes. Never mix units under one history name.
3. Point the graphs at the byte outputs and [convert thresholds](graphs.md#byte-units-and-precision).
   Check the updated files offline, restart `yama`, confirm fresh samples
   and restart `yama-web`. Old MB histories remain under their original
   names until retention removes them. New histories start with the first
   successful poll.
4. To roll back, restore the saved SQL, metric definitions and graphs
   together. Restart both programs. No stored values
   need rewriting.

## Show active sessions

Edit `metrics.yaml` to add queries. Each definition needs a unique `name`,
a `type` and either a single `query` or a [`pg_version` list](#select-sql-by-version-and-role).
Collection defaults to enabled. Set `enabled: false` to skip collection.
Omit `interval` and `query_timeout` to use the agent defaults. Overrides use
the same duration syntax as the agent config and are validated even for
disabled metrics. Restart `yama` to apply the file.

```yaml
metrics:
  - name: active_sessions
    type: gauge
    interval: 5s
    query_timeout: 2s
    query: |
      SELECT count(*) FROM pg_stat_activity
      WHERE state = 'active' AND backend_type = 'client backend'
        AND pid <> pg_backend_pid()
```

On PostgreSQL 10 or later, uncomment the `active_sessions` entry in the
template or append the item above once. This example adds timing overrides
and assumes the server supports the SQL. The template checks the major
version first. After restarting `yama`, check the result from another terminal.

```sh
curl -i http://127.0.0.1:19260/api/v1/metrics/active_sessions/data
```

A count of zero means the query ran and found no matching rows visible
to the monitoring role. For `[]`, check the [source and window](api.md)
and the agent log. Invalid definitions stop startup. A SQL error, timeout
or unexpected result shape fails that collection and later cycles continue.

Uncomment **Active Sessions** in your copy of
[graphs.yaml.example](../configs/graphs.yaml.example), including
`metric: active_sessions`. Restart `yama-web` and open **Activity** on the
[dashboard](dashboard.md). The [graph settings](graphs.md) control the
panel title, thresholds and appearance.

## Choose a database for a job

Set `database` on a standalone metric or group
to read a view local to that database. Omit it to use `postgres.database`,
the **anchor** used for startup, source identity and cycle role checks.
The anchor must remain accessible even when every job selects another database.
Each job selects one database on the same host and port with the same
credentials, TLS policy and [session settings](agent.md#postgresql-session-parameters).

For example, count user tables in `sales` and `warehouse`. First
[back up the closed agent directory](agent.md#upgrade-and-rollback).
Verify that the monitoring role has `CONNECT` on the anchor and both
targets. Give it only the schema, view and function access the queries
need. Test the SQL as that role in each database.

From the checkout root, set `sql_dir: ./configs/sql` in `config.yaml`,
or copy [pg_stat_user_tables.sql](../configs/sql/pg_stat_user_tables.sql)
to your existing [SQL directory](#queries-in-sql-files). The file contains
one query that counts the rows visible in the current database's view.

```sql
SELECT count(*) FROM pg_catalog.pg_stat_user_tables
```

Enable these two items in [metrics.yaml.example](../configs/metrics.yaml.example)
or append them to the existing `metrics` list. Choose your database names
and distinct public metric names **before the first start**.

```yaml
metrics:
  - name: sales_tables
    database: sales
    type: gauge
    pg_version:
      - min: 1
        query: {file: pg_stat_user_tables.sql}

  - name: warehouse_tables
    database: warehouse
    type: gauge
    pg_version:
      - min: 1
        query: {file: pg_stat_user_tables.sql}
```

Restart `yama` and compare the readings with the count in each database.
Both requests use the same [source ID](api.md#verify-the-source).

```sh
curl -i http://127.0.0.1:19260/api/v1/metrics/sales_tables/latest
curl -i http://127.0.0.1:19260/api/v1/metrics/warehouse_tables/latest
```

Use the exact database name as a nonblank UTF-8 YAML string of up to
63 bytes without NUL. Case and spaces are significant. Quote names such
as `"123"` or `"true"`. Nulls, lists and nested `database` fields fail
validation even on disabled jobs. All version variants and group outputs
use the parent's database. Keep YAML anchors for SQL and database names
separate from identifiers used in logs.

The [shared connection limit](agent.md#how-collection-is-scheduled)
applies across all databases. With one slot, switching targets costs a
new login. If a target disappears or refuses `CONNECT`, that job fails
without running its SQL elsewhere. Other jobs continue. Check
[the parent metric in the log](logging.md#check-a-database-job) and look
for a new reading after restoring access.

To monitor another database, add a job with new published names. Changing
the target of an existing series can [prevent startup](agent.md#keep-history-across-restarts).
When copying a group, rename its outputs and match their SQL aliases.
Renaming only the group leaves its published names unchanged.

## Select SQL by version and role

Use one `metrics.yaml` on both hosts.
Point each agent at its local PostgreSQL instance. For example, add these
items under `metrics` to track the primary's WAL position and checkpoint
write time on either host.

```yaml
metrics:
  - name: current_wal_lsn
    type: text
    role: master
    pg_version:
      - min: 10
        query: "SELECT pg_catalog.pg_current_wal_lsn()::text"

  - name: checkpoint_write_time_ms
    type: counter
    role: any
    pg_version:
      - min: 12
        max: 16
        query: "SELECT checkpoint_write_time FROM pg_catalog.pg_stat_bgwriter"
      - min: 17
        query: "SELECT write_time FROM pg_catalog.pg_stat_checkpointer"
```

**Version comes first.** Use a single parent `query` for SQL that needs no
version check. Alternatively, give `pg_version` a nonempty list. Each item
requires a `query` and accepts only two other fields, `min` and `max`.
Use positive YAML integers for PostgreSQL major versions. Both ends are
inclusive. Omit either bound to leave that end open. Keep ranges disjoint
and `min` at or below `max`. Order is immaterial. Gaps are allowed.
All variants share the parent's database, role, required extensions, result shape, schedule and storage
settings. For a group, set `role` and the query source only on the parent.
The supplied metrics files specify `min` on every variant. They use `min: 1`
to match any known major for queries such as `SELECT 1`.

The agent reads the major from the connection's `server_version` metadata
without an extra SQL query. A missing major or a gap suspends the versioned
job. Plain `query` jobs remain available. If no job matches, the agent
checks connectivity every `collector.interval` to detect a restart.
On reconnect or a change of major, selection starts fresh. After an upgrade
from PostgreSQL 16 to 17 the counter switches views under the same name.

**Role comes second.** Use one exact lowercase string on a standalone
metric or group. The check reads `pg_catalog.pg_is_in_recovery()`.

| `role` | When SQL can run |
| --- | --- |
| `any` (default when omitted) | Regardless of recovery state, even if the role is unknown |
| `master` | Outside recovery (false) |
| `replica` | In recovery (true) |

Duplicate selectors, `role: primary`, `role: Master` and `role: null` fail
startup even on disabled jobs. Keep SQL out of diagnostic identifiers.
When either job uses a selector, the agent rejects YAML aliases that reuse
inline SQL as a job name, output name, column or enabled SQL file reference.

The template also offers `wal_replay_pause_requested` on PostgreSQL 10+
replicas. A value of 1 means a pause was requested. Read-only session
settings and [stored role history](#record-server-role-and-version) play
no part in selection.

To display these WAL readings and the checkpoint counter, enable the
matching [WAL and Checkpoints panels](graphs.md#wal-and-checkpoints).

**During a switchover**, the next cycle with a compatible restricted job
due checks the role, even if the previous check excluded every such job.
A failed check discards pending restricted work. The agent checks again
when restricted work is next due. Jobs resume on their own due cycles
without backfilling missed polls. [Checks share the pool](agent.md#how-collection-is-scheduled).

The server can change role after SQL has started. A restricted statement
returning SQLSTATE `55000` counts as a failure. The agent pauses further
restricted dispatch for one shared recheck per affected cycle. Other
state errors can return the same code, so the role may be unchanged.
Only eligible pending work proceeds. The failed job waits until next due.

Suspended jobs leave gaps. They add no zero, empty snapshot or job outcome.
Existing readings and open failures remain. Check sample
timestamps, [Metric Health](self-monitoring.md#interpret-the-charts) and
[selection events](logging.md#check-version-and-role-selection).

## Require PostgreSQL extensions

Set `extensions` on a standalone metric or group.
Every listed extension must be installed in the [job's database](#choose-a-database-for-a-job).
For example, inventory the entries tracked by `pg_stat_statements` in
that database every five minutes, independently of faster activity queries.

1. Check that PostgreSQL has preloaded `pg_stat_statements` and that the
   extension is installed in the intended database. As the monitoring
   role, check `CONNECT`, read access to `pg_catalog.pg_extension`, schema
   access and permission to read the statistics view.
2. From the repository root, set `sql_dir: ./configs/sql` in `config.yaml`
   or copy [pg_stat_statements.sql](../configs/sql/pg_stat_statements.sql)
   into your [SQL directory](#queries-in-sql-files). Adjust the `public`
   schema in the file if necessary. Run it as the monitoring role.
3. Enable the matching group in [metrics.yaml.example](../configs/metrics.yaml.example)
   or add this item to your metrics list. Restart `yama`.

```yaml
metrics:
  - name: pg_stat_statements
    type: group
    role: any
    interval: 5m
    query_timeout: 10s
    extensions: [pg_stat_statements]
    pg_version:
      - min: 12
        query: {file: pg_stat_statements.sql}
    outputs:
      - {name: statement_entries, type: gauge}
      - name: statement_frequency
        type: dynamic
        value_type: gauge
        status_metric: statement_status
      - {name: statement_status, type: text, changes_only: true}
```

On PostgreSQL 12+ the query counts tracked entries and groups them by
call count. Entries can expire or reset, so both counts are gauges. No
statement text goes into the result. Check the two histories below and
enable [Statement Entries by Call Count](graphs.md#family-status).

```sh
curl -i http://127.0.0.1:19260/api/v1/metrics/statement_entries/latest
curl -i http://127.0.0.1:19260/api/v1/metrics/statement_status/latest
```

Use 1–32 distinct, nonblank UTF-8 strings of up to 63 bytes each without
NUL. Names match exactly, including case and spaces. Quote strings such
as `"true"`. Nulls, empty lists, duplicates and nested declarations fail
startup even for disabled jobs. Keep the list on the parent. Each variant
uses the same requirements and [result contract](#group-result-contract).
Other jobs can reuse the file with their own schedule and selectors.
For groups, keep names and SQL aliases [unique](#choose-a-database-for-a-job).

After version and role selection, each eligible attempt adds one
parameterized catalog read on the same session and deadline as the
configured query. Omit `extensions` for jobs that need no check.
The agent checks installation only. It makes no changes to PostgreSQL
and assumes no extension version, schema, preload setting or grants.

If a name is missing, the agent skips the configured SQL and reports one
[failed poll](logging.md#check-extension-requirements) for the parent.
Only paired status histories can receive `missing_extension`. A successful
empty inventory instead records zero entries, an empty family and `empty`.
A failed check or a query error after a successful check follows the
[usual failure rules](#selection-and-poll-failures). The next due poll
checks again, so restoring the extension needs no agent restart. To retire
this check, [remove the field or the guarded job](agent.md#upgrade-and-rollback).

## Queries in SQL files

Set `sql_dir` in `config.yaml` and save the query as `active_sessions.sql`
in that directory. The relative path in this example starts at the
agent's working directory.

```yaml
sql_dir: "./sql"
```

Replace the inline query with a file mapping in `metrics.yaml`.

```yaml
metrics:
  - name: active_sessions
    type: gauge
    interval: 5s
    query_timeout: 2s
    query: {file: active_sessions.sql}
```

Any metric type can use a file. The SQL returns the same result shape as
the inline form. A string value always contains inline SQL. Write the
mapping to load a file.

- Name a single entry ending in `.sql`, using a filename without slashes,
  backslashes or colons. A symbolic link can point to a regular file in
  the same directory or a subdirectory. The entire link chain must stay
  inside `sql_dir`.
- Use UTF-8, with LF or CRLF line endings and an optional UTF-8 BOM. A file
  may use up to 1 MiB (1,048,576 bytes), counting the BOM and line endings.
  An empty file or a file containing only whitespace is invalid.
- Give the operating system account that runs `yama` access to open and
  search the configured directory and read the required files. Keep write
  access with trusted operators.
- A configured `sql_dir` must be accessible at startup. The agent validates
  selectors and file names even on disabled metrics. It reads files for
  **every variant of every enabled job**, including versions and roles
  that do not match the current host. Deploy them on both hosts. If a file
  goes missing, set its metric to `enabled: false` to resume collecting
  other metrics on restart.

The agent loads each required file once at startup. Restart `yama` after
editing the SQL. Moving a query into a file preserves history for the same
metric name and PostgreSQL source. Errors reading files prevent startup,
and PostgreSQL query errors are reported during collection. At INFO or
DEBUG, `sql_files_loaded` summarizes distinct files and enabled references
when `sql_dir` is set. DEBUG adds `sql_file_loaded` with the metric name,
filename and original byte count per enabled reference. File contents
stay private. See [SQL diagnostics](logging.md#enable-detail-safely).

## Metric types

Each metric declares one of these types via the `type` field.

| Type | Meaning | Typical use |
|---|---|---|
| `gauge` | A point-in-time value that can go up or down | session counts, table sizes, replication lag |
| `counter` | A cumulative value that may reset | `pg_stat_*` totals such as transactions or tuples read |
| `text` | One string returned exactly as read | server role or PostgreSQL version |
| `multi` | One query producing several named series | several `pg_stat_*` values from a single scan |
| `dynamic` | One query producing a snapshot of category and value rows | sampled session counts grouped by wait category |
| `group` | One row with several typed outputs | wait totals and individual wait events from the same sessions |

- A `gauge` or `counter` query MUST return exactly **one row with one
  numeric column**. Return a non-NULL value of type `integer`, `bigint`,
  `real`, `double precision`, or `numeric`. Both types store the reported
  reading. For counters, the web dashboard can display
  [rates per second](graphs.md#counter-rates).
- A `text` query must return exactly one row with one non-NULL UTF-8 value
  of type `text`, `varchar`, `char(n)`, or `name`. The agent preserves empty
  strings, case and whitespace. Omit `columns` from the definition. Multi
  columns and dynamic values remain numeric.
- Every point of one collection cycle shares the cycle timestamp (see
  [How collection is scheduled](agent.md#how-collection-is-scheduled)), regardless
  of metric type.

## Grouped queries

Use a group when several readings need to describe the
same set of rows. Two independent queries can carry the same UTC cycle
timestamp even if a lock disappears between them. A group runs one SQL
statement. Write the SQL so the outputs reuse one read of the changing
input. YAMA runs the query as supplied.

This example uses [`backend_type` from PostgreSQL 10 or later](https://www.postgresql.org/docs/10/release-10.html).
Add the item under `metrics` in `metrics.yaml` and restart `yama`.
The [agent template](../configs/config.yaml.example) shows the same query
with a PostgreSQL version check. Keep it in the separate metrics file.

```yaml
metrics:
  - name: client_activity
    type: group
    query: |
      SELECT count(*) AS client_sessions,
             count(*) FILTER (WHERE state = 'active') AS active_clients
      FROM pg_catalog.pg_stat_activity
      WHERE backend_type = 'client backend' AND pid <> pg_backend_pid()
    outputs:
      - name: client_sessions
        type: gauge
      - name: active_clients
        type: gauge
```

Read the two series as `client_sessions` and `active_clients`. The name
`client_activity` identifies the scheduled job in [agent logs](logging.md#investigate-a-missing-sample).
It creates no series or prefix.

### Compare wait totals and events

1. On PostgreSQL 12 or later, find `postgres_activity` in your copy of
   [metrics.yaml.example](../configs/metrics.yaml.example). In `metrics.yaml`,
   remove `# ` from each line of that item through the last `value_type`.
   Restart `yama`. This query counts active client backends other than the
   connection executing it.
2. After a successful poll, compare a fixed series with the event family
   using the same agent and matching timestamps.

   ```sh
   curl -fsS http://127.0.0.1:19260/api/v1/metrics/wait_event_types.Lock/data
   curl -fsS 'http://127.0.0.1:19260/api/v1/dynamic/snapshots?family=wait_events'
   ```

   At one timestamp a Lock count of 3 could mean two `Lock:relation`
   and one `Lock:transactionid`. With no active clients, expect a stored
   zero for Lock and a successful snapshot with `observations: []`.
   An empty history means there are no stored samples in that range.
3. In your copy of [graphs.yaml.example](../configs/graphs.yaml.example),
   uncomment **Wait Event Types** and **Wait Events** together. Restart
   `yama-web` and open **Waits**. The example shows three
   fixed categories and every reported event. See [group colors](graphs.md#inherit-group-colors)
   for the matching rules.

### Group result contract

Set `name`, `type: group`, a nonempty `outputs` list and either `query`
or [`pg_version`](#select-sql-by-version-and-role) on the parent. Each
query can use inline SQL or a [file](#queries-in-sql-files).
Only the parent accepts `database`, `extensions`, `role`, `enabled`, `interval` and `query_timeout`. One
poll uses one connection slot and one deadline. Omitted durations inherit
`collector.interval` and `collector.query_timeout` independently. Keep
the effective timeout within the interval. The [scheduler](agent.md#how-collection-is-scheduled)
skips an overlapping poll for the whole group.

Each output needs a nonblank `name` and a `type`. It can also set the YAML
boolean `changes_only` and the type-specific fields below. Nested groups,
unknown or duplicate fields and null output fields fail startup, including
on disabled jobs. Parent, output, standalone and derived multi child names
must all be unique. A group name identical to an anchored inline SQL
string is rejected, including when a YAML alias supplies the name. Check
the reported metrics file, definition and field before restarting.

Return **exactly one row** with one non-NULL column per output. Match the
aliases exactly, in any order, with no extra or duplicate columns.
PostgreSQL [folds unquoted aliases to lower case](https://www.postgresql.org/docs/current/sql-syntax-lexical.html#SQL-SYNTAX-IDENTIFIERS)
and normally limits them to 63 bytes. Quote mixed-case aliases in SQL.

| Output type | Additional YAML | PostgreSQL column | Published name |
| --- | --- | --- | --- |
| `gauge`, `counter` | None | Finite `smallint`, `integer`, `bigint`, `real`, `double precision` or `numeric` | Output name |
| `text` | None | Valid UTF-8 `text`, `varchar`, `char(n)` or `name`, including empty strings | Output name |
| `multi` | Nonempty `columns` map of keys to `gauge` or `counter` | One `jsonb` object with exactly those keys | `output.key` for each key |
| `dynamic` | `value_type: gauge` or `value_type: counter`, optional [`status_metric`](#family-availability) and [selection fields](#bound-large-families) | One `jsonb` object with up to 256 category keys | Output name as a family |
| [`records`](#record-vacuum-progress) | Ordered `fields` mapping and `record_key` | One `jsonb` array of up to 256 objects | Output name as a text point |

Set PostgreSQL `client_encoding` to `UTF8` for groups that return text or
JSONB. YAMA rejects the entire group if either contains invalid UTF-8.
Replacing malformed bytes could merge distinct object keys.

For `multi` and `dynamic`, use finite JSON numbers for every object value. Strings, arrays, nested
objects, booleans, JSON null and the PostgreSQL `json` type fail validation.
Numbers are stored as `float64`, which can round large integers.
Each dynamic key must be unique, nonblank, NUL-free UTF-8 of at most
256 bytes. Omit the standalone `key_column` and `value_column` fields.
Aggregate by key first because [JSONB discards duplicate keys](https://www.postgresql.org/docs/current/datatype-json.html).
Use `COALESCE(jsonb_object_agg(key, n), '{}'::jsonb)` for a successful
empty family when the [aggregate has no input](https://www.postgresql.org/docs/current/functions-aggregate.html).
For fixed keys, `count(*) FILTER (WHERE kind = 'Lock')` gives a zero
even when no row matches.

YAMA validates the whole result before saving any readings. All retained
points and snapshots share the source and UTC cycle time and commit in one
Badger transaction. A query or final cursor error, invalid output, timeout,
cancellation before publication or failed write leaves the entire sample
unpublished. The next scheduled poll tries again. Keep groups small enough
for one transaction and keep unrelated jobs separate. For example, a 257th
distinct wait event in the sandbox also prevents saving that poll's wait type totals.

**Keep `changes_only` off for point-in-time comparisons.** Enabling it on
an output filters each scalar, each multi child or the complete dynamic or records
snapshot independently. A repeated total can retain its previous timestamp
even when the event breakdown changes.

### Record VACUUM progress

On PostgreSQL 12+, uncomment the entire
`pg_stat_progress_vacuum` item in [metrics.yaml.example](../configs/metrics.yaml.example)
in your copy of `metrics.yaml`. The following standalone file runs the same job.

```yaml
metrics:
  - name: pg_stat_progress_vacuum
    type: group
    pg_version:
      - min: 12
        query: |
          SELECT COALESCE(jsonb_agg(jsonb_build_object(
                   'operation', pid::text,
                   'phase', phase,
                   'total', heap_blks_total,
                   'scanned', heap_blks_scanned
                 )), '[]'::jsonb) AS vacuum_progress
          FROM pg_catalog.pg_stat_progress_vacuum
          WHERE pid IS NOT NULL AND phase IS NOT NULL
            AND heap_blks_total IS NOT NULL AND heap_blks_scanned IS NOT NULL
    outputs:
      - name: vacuum_progress
        type: records
        record_key: operation
        fields: {operation: text, phase: text, total: number, scanned: number}
        changes_only: true
```

Run the SQL as the monitoring role to check its coverage. Only workers
with all four values visible appear. The counts measure heap blocks for
that VACUUM. A PID identifies one row within a poll and can be reused
later. After restarting `yama`, check the [stored snapshot](api.md#read-records-snapshots)
and enable the [records panel](graphs.md#records-panels).

Each poll replaces the entire observed set. The aggregate returns `[]`
when no matching workers are visible. A worker can finish between polls
or become hidden by a permissions change. A failed poll leaves the previous
snapshot in place. Compare the recorded time with [agent logs](logging.md#investigate-a-missing-sample)
before drawing conclusions about a long-running operation.

For other operations, slots or subscriptions choose a fresh output name
and a key that uniquely identifies each row in that observation. Only
group outputs accept `type: records`, `record_key` and `fields`.

- Declare 1–32 distinct fields in display order. Use only `text` and
  `number`. The key must name a text field. Field names and key values
  must be nonblank, NUL-free UTF-8 strings of at most 256 bytes. Matching
  preserves case, spaces and Unicode spelling. Keys must be unique
  within a snapshot. Rows sort by the exact UTF-8 bytes of the key.
- Return one JSONB array of 0–256 objects. Supply every declared field
  exactly once, with no extra fields, nulls, booleans or nested values.
  Text can be empty except in the key. Use finite numbers. Conversion
  to `float64` can round large integers, so keep exact IDs in text.
- A raw records column over 256 KiB or an encoded snapshot over 64 KiB,
  including its schema, rejects the entire group. Select narrow fields
  and choose a polling interval that balances storage cost with the
  risk of missing short operations.

**Review every field before enabling collection.** Anyone with API access
can read the saved values, including through text history. Exclude secrets
and query text. [Retention](agent.md#storage-and-housekeeping) applies even
after the operation ends. To stop collecting records, remove the
panels, outputs and their matching SQL columns together. Remove an entire
group if no outputs remain. Restart the programs. Existing snapshots
remain ordinary text readings.

### Bound large families

For PostgreSQL 12+, enable
the complete `pg_stat_database` group in [metrics.yaml.example](../configs/metrics.yaml.example)
and [Transaction Rate by Database](graphs.md#family-omissions) in the
graph example. With 257 databases accepting connections, the query
keeps the first 256 in ascending OID order. `stats_omitted` records 1
and `transactions_total` includes commits and rollbacks from all 257.
If just 256 qualify on the next poll, the count changes to 0.

For your own group, bind a dynamic output to an exact sibling name.

```yaml
outputs:
  - name: transactions_by_database
    type: dynamic
    value_type: counter
    member_limit: 256
    omitted_metric: stats_omitted
  - {name: stats_omitted, type: gauge, changes_only: true}
  - {name: transactions_total, type: counter}
```

- Set both fields together. Use an integer `member_limit` from 1 through
  256 and a nonblank `omitted_metric` naming a gauge with
  `changes_only: true`. Only dynamic group outputs accept these fields.
- Define the eligible rows and a deterministic order in SQL. Rank unique
  keys before forming the JSONB object. Filter its inputs at the declared
  limit, count all remaining eligible rows in the same statement and use
  the entire eligible set for totals. A final `LIMIT` on the aggregate
  cannot do this. YAMA cannot infer the omitted population from JSONB.
- Return a nonnegative `smallint`, `integer` or `bigint` up to
  9,007,199,254,740,991. Return zero when all candidates fit. A positive
  count requires exactly the configured number of members. Excess keys,
  invalid counts and other invalid outputs reject the entire measurement.
  The agent never truncates a result.
- Share a count only across identical limits and selected key sets.
  The example does this for transactions, deadlocks, hits, reads and
  temporary bytes. Return reset times only for selected databases with
  a known reset. Keep this sparse subset outside the shared binding.
  An unknown reset supplies no timestamp. Use the same
  [identity keys](graphs.md#database-identity-and-totals) throughout.

Use separate counts for different populations. With checksums on,
`checksum_omitted` counts excess non-NULL readings, including readings for
nonconnectable databases and shared objects. For `pg_database_size`, rank
only readable databases and call the size function only for the retained
ones. `size_omitted` excludes permission failures. Check
[family status](#family-availability) separately. The `pg_database`
example uses `age_omitted` for database ages, independently of both.

Check the returned keys and totals as the monitoring role. With matching
source and cutoff, compare a [snapshot](api.md#read-a-dynamic-family)
with the [latest count](api.md#read-the-latest-value). A repeated count
can predate the snapshot. The [history limits](api.md#read-a-dynamic-family)
still apply as membership changes or the range grows.

**Migration and rollback.** Save both configurations. To convert a
standalone family, replace its query with a single group under a new job
name. Keep its cadence, timeout, version and role rules on the parent.
Move the original family name, value type and filtering to the dynamic
output if the keys and meaning still match. Replace the two row columns
with a JSONB object and add a fresh gauge alias in every query variant.
Restart `yama`, check the first successful poll, then enable the
[graph binding](graphs.md#family-omissions) and restart `yama-web`.
Earlier history has no count until the first reading. To revert,
remove the graph binding and restore the old SQL and output definitions
together. Restart both programs. Stored data needs no conversion.

### Track tables, indexes and queries

On PostgreSQL 12+, enable the complete
`pg_stat_user_tables` group in [metrics.yaml.example](../configs/metrics.yaml.example)
and restart the agent. Each minute it reads the estimated live row count
(`n_live_tup`) for user tables in the monitored database. It retains the
first 256 by `relid` in the `table_live_rows` gauge family and records the
number left out in `table_rows_omitted` whenever that count changes.
The [ranked chart](graphs.md#rank-a-family) can compare only retained readings.
Ordering collection by a changing value such as row count can discard a
future winner's earlier readings. To focus on one schema, restrict the
eligible rows in the query before assigning row numbers.

Use a stable [identity key](graphs.md#database-identity-and-totals)
and a readable label. For example, `v1:16402::public.orders` and
`v1:16402::archive.old_orders` describe one table across a rename
or schema move. Relation OIDs are local to a database. For indexes use
`indexrelid` and a schema-qualified index label, for example
`v1:16405::public.orders_pkey`. The table example leaves the generation
empty. Include a stable generation when available to distinguish a
replacement if PostgreSQL reuses an OID.

For query statistics use a database, user and query ID tuple, such as
`v1:16384/10/4711::monthly report`. Include any extra dimensions needed
to distinguish rows in your source. Keep raw SQL out of both the key
and the label, which travel with the stored snapshot.

### Family availability

To record why a family is empty or incomplete, add
`status_metric` to a dynamic group output and declare a distinct `text`
output in the same group. Each status belongs to one family. Use the exact
name in either declaration order. Standalone metrics, other output types,
blank names and shared companions fail startup even on disabled groups.

For example, include both outputs in the group that already reads
`pg_stat_database`. Match the SQL aliases in every version variant.

```yaml
outputs:
  - {name: checksum_failures, type: dynamic, value_type: counter, status_metric: checksum_status}
  - {name: checksum_status, type: text, changes_only: true}
```

Both columns are mandatory. Return one of these exact, case-sensitive
codes with the matching JSONB object.

| Text code | Family | Evidence from the query |
| --- | --- | --- |
| `ok` | Populated | Measurements are available, including any measured zeros. |
| `partial_privileges` | Populated | The query retained readable members and confirmed that permissions excluded others. |
| `empty` | `{}` | The successful query found no members. |
| `checksums_disabled` | `{}` | The checksum setting is off. |
| `insufficient_privileges` | `{}` | Permissions prevented reading the family. |
| `unavailable` | `{}` | The query established that no measurement was available. |

For example, `{"db":0}` with `ok` records zero failures. With checksums off,
return `{}` and `checksums_disabled`. The group still saves valid transaction
counts. Each successful empty snapshot breaks continuity for every member.
Omitting just one key breaks that member's sequence. SQL NULL, JSON null,
an unknown or contradictory code, or any invalid peer rejects the whole row.

The [metrics example](../configs/metrics.yaml.example) has two complete
PostgreSQL 12+ queries using [bounded selection](#bound-large-families).
Enable the matching [family charts](graphs.md#family-status)
after restarting the agent.

- **`pg_stat_database`** reads `current_setting('data_checksums')` alongside
  counters. It keeps non-NULL failure counts, including zero, when enabled.
  Extend an existing group to avoid a second statistics poll.
- **`pg_database_size`** runs every five minutes. It checks `CONNECT` or
  inherited `pg_read_all_stats` access before calling `pg_database_size`.
  It reports the readable subset in bytes and distinguishes partial
  access from a complete lack of permission. A failed statement still
  rejects the entire row.

#### Selection and poll failures

The scheduler can write just the paired text histories under the same
source, independently of a successful group. It uses the decision time
for [version or role exclusions](#select-sql-by-version-and-role) and the
cycle timestamp for a failed poll. These markers add no measurement,
empty snapshot or successful job. They do not break a counter pair.

If role changes arrive faster than storage can record them, each group
keeps only the latest pending decision while a poll or marker write is
in progress. Intermediate transitions can be absent from history. A
recovering group waits in the queue for its earlier writes to finish.
Other jobs can still use the available SQL workers.

| Stored code | What the agent observed |
| --- | --- |
| `unsupported_version` | No SQL variant matched the known PostgreSQL major. |
| `unknown_version` | Version selection required a major that the server did not provide. |
| `excluded_role` | The confirmed server role did not match the configured role. |
| `unknown_role` | The role check could not establish the required role. |
| `missing_extension` | The job's database lacked a [required extension](#require-postgresql-extensions) at the check. |
| `insufficient_privileges` | The poll failed with PostgreSQL SQLSTATE `42501`. This code can also accompany a successful empty family from SQL. |
| `poll_failed` | Another error prevented publication, including a timeout or rejected result. |

Only the six codes in the first table can come from SQL. An overlapping
wake, suspension pending a check or shutdown alone supplies no new reason.
A later successful row reports its own status. The ordinary
[`changes_only` rules](#save-only-changes) apply independently to the
family and its companion, including repeated markers. With the example
settings, the text timestamp dates the last change. Check [agent logs](logging.md#investigate-a-missing-sample)
if it seems stale. An interrupted or failed marker write can leave older
evidence in place.

To add status to an existing family, keep its name and units, update
the SQL and output declarations together, then add the graph binding.
For a change from MB to bytes, [use a new family name](#migrate-byte-histories).
To stop tracking status, remove the graph binding first, then remove
`status_metric` from the output. If removing the text output too, remove
its SQL column in the same edit. Restart each affected program.
Existing source histories remain readable under ordinary retention.

### Sandbox activity query

The [monitoring template](#postgresql-monitoring-template) runs
[pg_stat_activity.sql](../sandbox/sql/pg_stat_activity.sql) every five
seconds with a three-second timeout. Its [materialized common table expression](https://www.postgresql.org/docs/current/queries-with.html#QUERIES-WITH-CTE-MATERIALIZATION)
reads `pg_catalog.pg_stat_activity` once on PostgreSQL 12+. It reuses the
same rows for `wait_event_types`, `wait_events`, client connection counts
and duration graphs. To use these metrics, copy the entire group from
[metrics.yaml](../sandbox/configs/metrics.yaml),
put its SQL file under your [`sql_dir`](#queries-in-sql-files) and restart
the agent.

`CPU` means PostgreSQL reported no wait event. CPU usage cannot be inferred
from that label alone. The wait and transaction duration graphs exclude
the sampling PID. Other agent connections remain in scope. Run the query
as the monitoring role to check visibility.
PostgreSQL [can hide other sessions' fields](https://www.postgresql.org/docs/current/monitoring-stats.html#MONITORING-STATS-VIEWS)
from roles without `pg_read_all_stats` privileges. A successful poll can
therefore undercount some states and waits.

PostgreSQL [updates state and wait information independently](https://www.postgresql.org/docs/current/monitoring-stats.html#MONITORING-PG-STAT-ACTIVITY-VIEW).
Materializing the rows cannot freeze all backends at one instant or capture
events between polls. New wait types can appear in the dynamic family
without a corresponding fixed key. Compare raw values at the same timestamp
before interpreting differences between [averaged or smoothed charts](graphs.md#area-smoothing).

### Keep or rename existing series

**Renaming starts a new history.** Existing readings remain under their
original names for the [same source](agent.md#keep-history-across-restarts).
For continuity, keep the metric or output name, exact SQL alias and
multi keys. For example, preserve `AS wait_event_types`, the output name
`wait_event_types` and keys such as `CPU`. Remove superseded
definitions completely, since disabled names still count as duplicates.
Keep the corresponding `metric`, `family` and `stack_groups.metric_prefix`
in [graphs.yaml](../sandbox/configs/graphs.yaml) and any agent overrides.
If adopting the new names, update those references, links and API clients
together. Restart the affected processes. For rollback, [restore the
standalone definitions, SQL files and matching panels](agent.md#upgrade-and-rollback)
before restarting.

## Save only changes

Set `changes_only` on a standalone metric or an individual group output.
Omit it or set it to
`false` to store every successful result. Use YAML `true`
or `false` without quotes. Null and other non-boolean values fail startup
even on disabled metrics.

With `changes_only: true`, the agent still runs and validates the query on
its normal schedule. It compares the result with the newest stored reading
for the same source and exact series or family name, including history
from earlier runs and before filtering was enabled. The first reading and
each change are saved with the current cycle's timestamp. Equal results
leave the previous timestamp intact.

- For scalars, the stored type must match. Strings use exact equality.
  Numbers are compared after conversion to `float64`, so very large integers
  can lose precision and compare equal. Both signs of zero compare equal.
  A repeated scalar NaN counts as unchanged. For any non-finite numeric
  value, the latest endpoint returns a generic HTTP 500 error.
- For `multi`, the agent validates the whole row, then compares each child
  separately. A change in one child saves only that child's reading.
- For [`records`](#record-vacuum-progress), one stored text value covers
  the schema and every row. Changing only the input row order leaves the
  timestamp unchanged. Changing the key field, names, types, display order,
  a cell or membership saves a new point, including a transition to empty.
- For `dynamic`, the agent compares the base type and the complete mapping
  of category names to values. Row order has no effect. Missing categories
  differ from reported zeros, and an empty result is a distinct snapshot.

### Record server role and version

In your copy of [metrics.yaml.example](../configs/metrics.yaml.example),
find `server_role` and `server_version` under `metrics:`. For each item
you want to enable, remove `# ` from every line from `- name` through
the nested `query`, preserving the indentation under `pg_version`.
Restart `yama` and let it collect at least once. `server_role` reports
`Replica` during recovery and `Master` otherwise. `server_version` reports
the string from `version()`. Leave both jobs unrestricted so they can
record changes on either host. These optional observations can lag a
switchover and never control [live selection](#select-sql-by-version-and-role).

```sh
curl -fsS http://127.0.0.1:19260/api/v1/metrics/server_role/latest
curl -fsS http://127.0.0.1:19260/api/v1/metrics/server_version/latest
```

To investigate an upgrade, pass the end time to
[`/latest?to=...`](api.md#read-the-latest-value). The original sample may
predate the window. Use [`/data?type=text`](api.md#read-text-history)
to list saved version strings within the window. A period with no changes
can return an empty array even when a version was already known.

An unchanged timestamp is expected while the value stays the same. Check
[collection logs and statistics](logging.md#investigate-a-missing-sample) for
polling health. See [sparse graph behavior](graphs.md#plot-sparse-history)
when enabling this setting on chart metrics.

## Multi metrics

A standalone `multi` metric runs **one query per collection** that returns
exactly one row with one or more supported numeric columns. Use unique
aliases and non-NULL values. Each column becomes a stored series named
`<metric>.<column>`, typed per the `columns` map.

```yaml
metrics:
  - name: database_stats
    query: "SELECT xact_commit AS commits, xact_rollback AS rollbacks, blks_read AS reads FROM pg_stat_database WHERE datname = current_database()"
    type: multi
    columns:
      commits: counter
      rollbacks: counter
      reads: counter
```

- Every column MUST be declared in `columns` (with type `counter` or
  `gauge`), and `columns` is only valid on `multi` metrics — invalid
  configurations abort startup naming the metric and field.
- At runtime the query's returned columns MUST exactly match the declared
  set. On a mismatch, the agent reports a collection failure,
  writes no points for that query and retries it on the next scheduled run.
- The sub-series (`database_stats.commits`, `database_stats.reads`, ...) are ordinary
  series. They appear in the agent API like any metric and can be mixed
  freely with other metrics in dashboard graphs.
- Match SQL aliases exactly, including case. A [grouped multi output](#group-result-contract)
  uses JSONB keys for the child names.
- Configured names must be unique. Declaring a separate metric named
  `database_stats.commits` alongside the multi metric above prevents startup.

## Dynamic metric families

To display sampled PostgreSQL wait activity, uncomment the `wait_activity` metric
in your copy of [the metrics example](../configs/metrics.yaml.example)
and enable **Wait Activity Columns** or **Wait Activity Lines** in your
copy of [graphs.yaml.example](../configs/graphs.yaml.example).

For a standalone family, set `type: dynamic`, `value_type: gauge` or
`counter`, and distinct `key_column` and `value_column` aliases matching
the SQL result. The query returns exactly those two columns in either
order. Supported key types are
`text`, `varchar`, `char(n)`, and `name`. Supported value types are
`smallint`, `integer`, `bigint`, `real`, `double precision`, and `numeric`.
Each result can contain up to 256 rows. Keys must be unique, nonblank,
valid UTF-8, free of NUL bytes, and at most 256 bytes. Values must be finite
and both columns must be non-NULL. Invalid results fail that collection.
Successful results, including empty ones, are stored in the current
PostgreSQL source's history. For larger populations, [move selection and
an omission count into a single group](#bound-large-families).

Restart both processes after enabling the query and panel. The example
labels active client sessions without a reported wait type as `CPU`.
It counts sessions at sample time. Compare [snapshot responses](api.md#read-a-dynamic-family)
with [family plots](graphs.md#dynamic-families) to investigate gaps.
