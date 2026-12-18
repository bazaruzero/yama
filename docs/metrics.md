# Defining PostgreSQL metrics

[Documentation](README.md)

[SQL files](#queries-in-sql-files) · [Types](#metric-types) ·
[Changes only](#save-only-changes) · [Multi](#multi-metrics) · [Dynamic families](#dynamic-metric-families)

Start with [metrics.yaml.example](../configs/metrics.yaml.example) and the
[agent settings](agent.md#agent-settings). Only `select_1` runs in the
copied example. Optional queries and matching panels are commented out.

## Show active sessions

Edit `metrics.yaml` to add queries. Each definition needs a unique `name`,
a SQL `query`, and a `type`. Collection defaults to enabled. Set `enabled: false` to skip collection.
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

In an existing `metrics` list, uncomment the `active_sessions` entry
or append the item above once. The example here adds optional timing
overrides. After restarting `yama`, check the result from another terminal.

```sh
curl -i http://127.0.0.1:19260/api/v1/metrics/active_sessions/data
```

A count of zero means the query ran and found no matching rows visible
to the monitoring role. For `[]`, check the [source and window](api.md)
and the agent log. Invalid definitions stop startup. A SQL error, timeout
or unexpected result shape fails that collection and later cycles continue.

Uncomment **Active Sessions** in your copy of
[graphs.yaml.example](../configs/graphs.yaml.example), including
`metric: active_sessions`. Restart `yama-web` and open **Default** on the
[dashboard](dashboard.md). The [graph settings](graphs.md) control the
panel title, thresholds and appearance.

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
- A configured `sql_dir` must be accessible at startup. All definitions
  are validated, and only enabled metrics require their files. If a file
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

## Save only changes

Agent 0.6.0 or later accepts `changes_only` on any metric definition. Omit
it or set it to `false` to store every successful result. Use YAML `true`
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
- For `dynamic`, the agent compares the base type and the complete mapping
  of category names to values. Row order has no effect. Missing categories
  differ from reported zeros, and an empty result is a distinct snapshot.

### Record server role and version

In your copy of [metrics.yaml.example](../configs/metrics.yaml.example),
find `server_role` and `server_version` under `metrics:`. For each item
you want to enable, remove `# ` from every line from `- name` through
`query`. Keep the two spaces before `- name` and four before its fields.
Restart `yama` and let it collect at least once. `server_role` reports
`Replica` during recovery and `Master` otherwise. `server_version` reports
the string from `version()`.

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

A `multi` metric runs **one query per collection** that returns exactly one
row with one or more columns of the same supported numeric types. Use unique
aliases and non-NULL values. Each column becomes a stored series named
`<metric>.<column>`, typed per the `columns` map.

```yaml
metrics:
  - name: db_stats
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
  set. On a mismatch, the agent logs missing or unexpected column names,
  writes no points for that query and retries it on the next scheduled run.
- The sub-series (`db_stats.commits`, `db_stats.reads`, ...) are ordinary
  series. They appear in the agent API like any metric and can be mixed
  freely with other metrics in dashboard graphs.
- Match SQL aliases exactly, including case. The `we` example in
  [metrics.yaml.example](../configs/metrics.yaml.example) uses quoted aliases
  and always returns one row. A quiet period produces recorded zero counts
  for the chosen categories.
- Configured names must be unique. Declaring a separate metric named
  `db_stats.commits` alongside the multi metric above prevents startup.

## Dynamic metric families

To display sampled PostgreSQL wait activity, uncomment the `wait_activity` metric
in your copy of [the metrics example](../configs/metrics.yaml.example)
and enable the matching [graph example](../configs/graphs.yaml.example) in
`graphs.yaml`. Upgrade both binaries before using these entries.

Set `type: dynamic`, `value_type: gauge` or `counter`, and distinct
`key_column` and `value_column` aliases matching the SQL result. The query
returns exactly those two columns in either order. Supported key types are
`text`, `varchar`, `char(n)`, and `name`. Supported value types are
`smallint`, `integer`, `bigint`, `real`, `double precision`, and `numeric`.
Each result can contain up to 256 rows. Keys must be unique, nonblank,
valid UTF-8, free of NUL bytes, and at most 256 bytes. Values must be finite
and both columns must be non-NULL. Invalid results fail that collection.
Successful results, including empty ones, are stored in the current
PostgreSQL source's history.

Restart both processes after enabling the query and panel. The example
labels active client sessions without a reported wait type as `CPU`.
It counts sessions at sample time. Compare [snapshot responses](api.md#read-a-dynamic-family)
with [family plots](graphs.md#dynamic-families) to investigate gaps.
