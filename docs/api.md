# Agent HTTP API

[Documentation](README.md)

These read-only requests use the [agent](agent.md) on port 19260.
Use the endpoint for the process that collected your data.

| GET path | Result |
| --- | --- |
| `/api/v1/source` | Configured PostgreSQL target |
| `/api/v1/os/history` | [Linux host samples](#read-linux-host-metrics) for named series or one family (0.16.0+) |
| `/api/v1/os/info` | Available host fields through a cutoff |
| `/api/v1/os/info/{name}/history` | Opening and closing values and one page of changes to a host field |
| `/api/v1/self-monitoring` | Live agent and collector status |
| `/api/v1/self-monitoring/history` | Selected agent series, launches and outages |
| `/api/v1/metrics/{name}/data` | Numeric history for a gauge, counter or named multi child |
| `/api/v1/metrics/{name}/data?type=text` | Stored strings within a time range (agent 0.6.0 or later) |
| `/api/v1/metrics/{name}/latest` | Latest scalar or named multi child through an optional cutoff (agent 0.6.0 or later) |
| `/api/v1/metrics/{name}/history` | Opening and closing values plus one page of stored readings (agent 0.7.0 or later) |
| `/api/v1/dynamic/snapshots?family={name}` | All categories of a dynamic query at each sample time |

[Grouped queries](metrics.md#grouped-queries) use these same endpoints.
Use the exact output name for a scalar, [records snapshot](#read-records-snapshots)
or family and `output.child` for
a multi series. The group name identifies a collection job only. When
comparing responses, check the source and match UTC timestamps. A new
poll can finish between requests.

## Retained ranges and state

With agent 0.15.0 the [storage policy](agent.md#storage-and-housekeeping)
covers numeric points, text, multi and grouped outputs, dynamic snapshots
and agent history. In 0.16.0 it covers OS history too.
A request reads one consistent view even if cleanup
runs concurrently. Each range keeps its documented inclusive or exclusive
bounds within that view. The age cutoff itself is included. A permanent
retirement hides raw records through the last retired timestamp, inclusive.

An in-range scalar state lookup can return an older unchanged reading
with its original timestamp. A lookup through an excluded instant returns
no value. The same rule applies to opening and closing values on a history
page. The preserved state never adds a raw sample. A cursor referring to a
record that has since expired or retired returns HTTP 400. Request the
first page again.

Numeric responses preserve all raw readings. The agent buffers the encoded
array until the read succeeds, so a late storage error cannot return a
partial success. The dashboard decodes into the result series as it reads.
Long ranges still use memory proportional to the number of returned points.

## Read agent health and history

Agent 0.14.0 adds the `Yama-Self-Monitoring` header to `GET /api/v1/source`
without changing its JSON. Expect `enabled` or `disabled`. Both self routes
return 404 when disabled. Older agents omit the header.

On Linux with GNU date, query the last ten minutes of CPU and memory.

```sh
base=http://127.0.0.1:19260/api/v1/self-monitoring
curl -sS "$base"
curl -sS --get "$base/history" \
  --data-urlencode "from=$(date -u -d '10 minutes ago' +%FT%TZ)" \
  --data-urlencode "to=$(date -u +%FT%TZ)" \
  --data-urlencode series=cpu_total --data-urlencode series=rss
```

Status includes build, PID, uptime, sample interval, connection state,
retry details and current failures. History requires one inclusive RFC3339
`from` and `to` each, with `from` at or before `to`. Repeat `series` for
one to eight distinct [series names](../internal/selfmon/model.go).
Other parameters, including `source`, are invalid. Reads cover the retained
history of this data directory through now.

Match each array in `series` by index to ascending UTC `times`. A `null`
cell means unknown. Optional `launches` and `outages` describe starts and
connection gaps. Live status can explain missing measurements in
`unavailable`. History includes a reason only for a missing value in its
last row when that row is the latest sample. Older gaps can have no
reason. See [measurement limits and units](self-monitoring.md).

History reports allocated `lsm`, `vlog`, `memtable_wal`, `badger_other` and
`size` in MiB, with net `growth` in MiB/h. The total includes the agent
catalog and all its active, closed and pending segments. The filesystem gauges `fs_total`,
`fs_used` and `fs_available` also use MiB. Memory and heap sizes use MiB,
Go allocations use MiB/s and disk and logical throughput use KiB/s.
Query, collection and queue wait times use ms. GC pauses use ms/s.
These units stay fixed in storage and API responses. The dashboard
[chooses a display unit](self-monitoring.md#read-display-units) for each
graph based on the largest absolute visible reading in the selected period.

Starting in 0.15.0, live status includes a `housekeeping` object with
`enabled` and the current run's observations. `last_check` records a
completed check. `last_cleanup` records the latest pass with removals.
Its `reason` is `age`, `size` or `age_and_size`. The result includes
`removed_segments`, `duration_ms` and, when measurable, `freed_bytes`
(net reduction in bytes, floored at zero). A zero duration can be omitted.
`last_error` and `last_error_at` describe the latest safe error, even after
recovery. Absent timestamps mean no corresponding event in this run.
Earlier agents omit the whole object.

Request the following [housekeeping history](self-monitoring.md#check-housekeeping)
through the same endpoint and series limit.

| Series | Meaning per sample | Unit |
| --- | --- | --- |
| `hk_check_ms`, `hk_rotation_ms` | Longest check and rotation since the last successful sample, null when none finished | ms |
| `hk_freed_age`, `hk_freed_size`, `hk_freed_both` | Total net decrease per reason since that sample, zero without a reduction and null for an unknown amount | MiB |
| `hk_active`, `hk_closed`, `hk_pending` | Active, closed and pending removal counts | segments |
| `hk_retention_days`, `hk_history_days` | Effective age limit and age of the oldest visible raw record across the agent | days |
| `hk_limit`, `hk_target` | Effective size limit and cleanup target | MiB |

Inactive limits and missing observations are null. Each guide follows
the policy in effect at that sample. These fields require no extra SQL.

Request `series=storage_by_source` alone to read [logical sizes](self-monitoring.md#compare-sources).
This selector uses its own timestamps after restoration or initialization
and every 60 seconds. The `series` object contains `self_monitoring`, one column per
source ID and optionally `unassigned` and `os_metrics`, all in MiB.
The `os_metrics` column combines OS storage for all hosts without a
source descriptor. A source has `null`
before its first measurement. The optional `sources` array maps each ID
to a descriptor with `source_id`, `host`, `port` and `database`. This query
includes names and sizes for previous targets. Ordinary metric values stay
scoped to the current source. Mixing this selector with others returns 400.

While the first measurement is pending the selector returns HTTP 200
with `storage_state: "initializing"`. When only the storage breakdown is
disabled it returns `storage_state: "disabled"`. Missing or invalid recovery
metadata and failures during replay produce `storage_state: "unavailable"`.
All three states include empty
`times` and `series.self_monitoring` arrays and omit source descriptors.
Ready responses omit `storage_state`. Disabling all self-monitoring still
returns 404 for both self routes.

The agent prepares two history requests concurrently. Waiting counts
toward the 30s deadline. Invalid parameters return 400, timeouts 408 and
internal errors 500. A range exceeding 100,000 samples, 100,000 launches
or 32 MiB of JSON returns 422. The same limit response applies above
1,000,000 cells in a logical size result, including nulls. Request shorter
windows and account for the dashboard's own
[agent timeout](dashboard.md#configure-multiple-agents).

## Read a series

Range requests return a JSON array of `{"timestamp":"...","value":...}`
points from the current PostgreSQL source, ordered by timestamp. By
default the endpoint reads numeric history. A text-only series or a metric with
no numeric points in the window returns `[]`. Successful responses
identify the source in the `Yama-Source-ID` header.

Omit both bounds for the last three hours.

```sh
curl "http://127.0.0.1:19260/api/v1/metrics/select_1/data"
```

For a fixed period supply both inclusive RFC3339 timestamps. An omitted or
empty `from` defaults to three hours before request time, even with an explicit
`to`. An omitted or empty `to` defaults to now.

```sh
curl "http://127.0.0.1:19260/api/v1/metrics/select_1/data?from=2026-09-24T10:00:00Z&to=2026-09-24T11:00:00Z"
```

Supply only `from` to read from a fixed point until now.

```sh
curl "http://127.0.0.1:19260/api/v1/metrics/select_1/data?from=2026-09-24T10:30:00Z"
```

For example, two successful `SELECT 1` samples look like this.

```json
[
  {"timestamp":"2026-09-24T10:00:05.123456789Z","value":1},
  {"timestamp":"2026-09-24T10:00:15.123501002Z","value":1}
]
```

Nonempty `from` or `to` values that cannot be parsed as RFC3339 return
`400 Bad Request` with a JSON error naming the invalid parameter. Unsupported
methods such as POST return `405 Method Not Allowed`.

For metrics stored at each poll, check the last timestamp against the
[collection interval](agent.md#how-collection-is-scheduled). An empty array
can also mean a wrong name, a different source or no successful collection
yet. A point with `"value":0` is a measurement. Retry after one interval.
If samples stay empty or stale, [check the collection logs](logging.md#investigate-a-missing-sample).
For a [change-only metric](metrics.md#save-only-changes), the last change
can predate the window. Use the latest endpoint to read stored scalar state.
For a [multi query](metrics.md#multi-metrics) request the
full child name, such as `database_stats.commits`. The API returns the recorded
counter level even if the panel displays [rates](graphs.md#counter-rates).

## Read the latest value

With agent 0.6.0 or later, GET `/api/v1/metrics/{name}/latest` returns the
newest stored scalar or named multi child for the current source. Omit
`to` for the newest reading without a time limit. Supply one RFC3339
`to` for the last reading at or before that instant. This endpoint ignores
`from` so an older reading can explain a window with no samples. An empty,
malformed or repeated `to` returns JSON `400 Bad Request`. Enable
[server_role](metrics.md#record-server-role-and-version) for this example.

```sh
curl -i 'http://127.0.0.1:19260/api/v1/metrics/server_role/latest?from=2026-09-24T11:00:00Z'
```

```json
{"timestamp":"2026-09-24T10:00:05.123456789Z","type":"text","value":"Master"}
```

The timestamp is the stored sample time in UTC RFC3339Nano. A response
with stored type `gauge` or `counter` has a JSON number in `value`, and
one with `text` has a JSON string, which may be empty. For a multi child,
use the full name, such as `database_stats.commits`. For a dynamic family, use
the [snapshot endpoint](#read-a-dynamic-family).

Responses carry `Cache-Control: no-store`. The optional `source` follows
the [selector rules below](#verify-the-source). A successful response and
a `404 Not Found` both carry `Yama-Source-ID`. When no scalar reading
exists through the cutoff, the API returns `404` with
`{"error":"no stored value"}`. A later reading cannot fill this gap.
A failed read or non-finite numeric value returns `500` with
`{"error":"internal error"}`. Check the agent log for `metric_read_failed`.

## Read text history

Enable [server_version](metrics.md#record-server-role-and-version) on agent
0.6.0 or later. To check which version was last recorded by the end of an
investigation window, use the window's end as `to`.

```sh
curl -i 'http://127.0.0.1:19260/api/v1/metrics/server_version/latest?to=2026-09-24T11:00:00Z'
```

Suppose the agent recorded PostgreSQL 15 at 09:00 UTC and PostgreSQL 16
at 12:00 UTC. With `changes_only: true` and identical readings between
changes, 10:00–11:00 and 13:00–14:00 can both have empty histories. The
11:00 cutoff returns the version 15 string with its original 09:00 timestamp.
The 14:00 cutoff returns the version 16 string recorded at 12:00.

To list every stored text sample, set both bounds to cover the full history.

```sh
curl -i 'http://127.0.0.1:19260/api/v1/metrics/server_version/data?type=text&from=0001-01-01T00:00:00Z&to=9999-12-31T23:59:59Z'
```

`type=text` uses the [same inclusive bounds and defaults](#read-a-series)
as numeric history. Send it exactly once. Empty, repeated or unsupported
`type` values return JSON `400`. The array contains only stored strings,
including `""`, in ascending UTC RFC3339Nano timestamp order. The agent
adds no points at either boundary. An empty array means the window
contains no stored text samples for this name and source.

With agent 0.7.0 or later, [page through metric history](#page-through-metric-history)
to see both text and numeric readings. On 0.6.0,
[pin the source](#verify-the-source) on each request. Read
`/latest?to=<start>` for the opening state. A `404` leaves
it unknown until the first sample. Fetch `/data?type=text&from=<start>&to=<end>`
and apply subsequent readings in order, counting a sample at the start once.
If the name switched between numeric and text values, fetch numeric history
too and merge by timestamp. Use `/latest?to=<timestamp>` for the stored type
or to resolve a tie by the last write. The closing state is available
directly with `/latest?to=<end>`.

Text responses use `Cache-Control: no-store`. If encoded JSON would exceed
32 MiB, the agent returns JSON `422` with `Yama-Source-ID`. For multiple
samples, try shorter intervals and count shared endpoints once. If a
single encoded sample exceeds the limit, splitting the range cannot
retrieve it. If you know its timestamp, use `/latest?to=<sample-time>`
to read the last scalar written at that instant. A numeric write at the
same timestamp can win the tie and hide the text value.

Cancellation or a 30-second read timeout can produce `408`. Storage failures
return a generic JSON `500`. These errors discard the partial array.

## Page through metric history

With agent 0.7.0 or later, GET `/api/v1/metrics/{name}/history` reads a
scalar or named multi child. Use the original name, such as
[`server_role`](metrics.md#record-server-role-and-version). Supply both
RFC3339 bounds with `from` earlier than `to`. The optional `source` pins
the target. [Get its ID](#verify-the-source) and choose a period that
contains your readings.

```sh
source_id='paste the returned source_id here'
url='http://127.0.0.1:19260/api/v1/metrics/server_role/history'
from='2026-09-24T10:00:00Z'
to='2026-09-24T11:00:00Z'
curl -i --get --data-urlencode "source=$source_id" \
  --data-urlencode "from=$from" --data-urlencode "to=$to" "$url"
```

For example, a node can be a replica at both ends of a period that
includes a promotion.

```json
{
  "at_start": {"timestamp":"2026-09-24T09:00:00Z","type":"text","value":"Replica"},
  "at_end": {"timestamp":"2026-09-24T10:50:00Z","type":"text","value":"Replica"},
  "records": [
    {"timestamp":"2026-09-24T10:50:00Z","type":"text","value":"Replica"},
    {"timestamp":"2026-09-24T10:30:00.123456789Z","type":"text","value":"Master"}
  ],
  "next": ""
}
```

Each endpoint is the [latest reading](#read-the-latest-value) at or before
its bound, or `null` when unknown. Timestamps use UTC RFC3339Nano.
`records` contains up to 25 readings after `from` through `to`, newest
first. A reading at `from` sets `at_start` and is excluded from `records`.
Repeated values stay separate. When text and numeric readings share a
timestamp, the later write comes first. An empty `records` array can
coexist with known endpoint values.

An empty `next` ends the list. To try paging, use `select_1` in the URL
for a period with more than 25 samples. Pass each nonempty `next` string
unchanged as `cursor` for the next older page. Keep the name, source and
exact bounds the same.

```sh
cursor='paste the nonempty next string here'
curl -i --get --data-urlencode "source=$source_id" \
  --data-urlencode "from=$from" --data-urlencode "to=$to" \
  --data-urlencode "cursor=$cursor" "$url"
```

Successful pages carry `Cache-Control: no-store` and `Yama-Source-ID`.
Check the source on every page. Errors discard partial results.

| HTTP status | Action |
| --- | --- |
| 400 | Check for missing bounds, empty, repeated or unknown parameters, invalid times or a cursor outside the period. Omit `cursor` on the first request. |
| 404 | Check the route and agent version. Agent 0.6.0 lacks `/history`. An empty period returns 200 on 0.7.0. |
| 408 | The request was canceled or preparation exceeded 30 seconds. Check client timeouts too. |
| 409 | The source changed. Verify the new `Yama-Source-ID` before starting over. |
| 422 | Encoded JSON exceeds 32 MiB including both endpoints. Try a shorter period. A single oversized value can still exceed the limit. The response carries `Yama-Source-ID`. |
| 500 | Check the [agent log](logging.md#investigate-a-missing-sample) for `metric_read_failed`. |

## Read records snapshots

Agent 0.28.0+ stores a [records output](metrics.md#record-vacuum-progress)
as one string per retained observation. Read it via [`/latest`](#read-the-latest-value),
[`/history`](#page-through-metric-history) or [`/data?type=text`](#read-text-history).
Use the output name and verify the source on each read.

```sh
curl -i --get --data-urlencode "source=$source_id" \
  http://127.0.0.1:19260/api/v1/metrics/vacuum_progress/latest
```

After decoding the outer JSON, parse the point's `value` string as
JSON. For example, a decoded `value` can contain the following snapshot.

```json
{
  "format": "yama.records.v1",
  "key": "operation",
  "fields": [
    {"name": "operation", "type": "text"},
    {"name": "phase", "type": "text"},
    {"name": "total", "type": "number"},
    {"name": "scanned", "type": "number"}
  ],
  "rows": [["832", "scanning heap", 12000, 320]]
}
```

Check `format` and read each row in that point's `fields` order.
The outer point supplies the UTC observation time and, on latest and
history routes, `type: "text"`. A successful empty set retains its
schema and has `rows: []`. A page with `records: []` means no new points
in that period. Inspect `at_start` and `at_end` for an earlier state.
Use the same source, bounds, cursor and response limits as for scalar
history. One page can contain several schemas.

## Verify the source

Discover the effective PostgreSQL host, port, anchor database and source ID
with this request.

```sh
curl "http://127.0.0.1:19260/api/v1/source"
```

Pass the returned `source_id` as `source` to require that specific source.
With [per-job database selection](metrics.md#choose-a-database-for-a-job),
the descriptor still reports `postgres.database`. Use the distinct metric
or family name to read a database's series. There is no per-job database
parameter on HTTP requests.

```sh
source_id='paste the returned source_id here'
curl -i --get --data-urlencode "source=$source_id" \
  "http://127.0.0.1:19260/api/v1/metrics/select_1/data"
```

An empty, malformed, or repeated `source` returns `400 Bad Request`. A
well-formed ID for a different source returns `409 Conflict` and the current
ID in `Yama-Source-ID`. Once the agent is running, source discovery reports
the configured target without testing PostgreSQL connectivity.

The source ID has 64 lowercase hexadecimal characters. It identifies the
[configured database address](agent.md#keep-history-across-restarts).
A dashboard agent ID such as `local` selects an API endpoint in
[webui.yaml](dashboard.md). Supplying `source` guards against a target
change. Database history routes expose only the current target's readings.
Self history spans all targets monitored in the same data directory.

## Read Linux host metrics

[Enable the groups you need](os-metrics.md#enable-one-group). First check
the headers and JSON of one discovery response.

```sh
base=http://127.0.0.1:19260/api/v1
curl -siS "$base/source"
```

Agent 0.16.0 adds `Yama-OS-Metrics`. An absent header indicates an older
agent. Expect `disabled` with all groups off, `unsupported` when configured
on another platform or `unavailable` while the agent lacks a usable identity.
Only `enabled` includes `Yama-OS-Host-ID`. Copy that ID and the JSON
`source_id` from the same response. Both are 64 lowercase hexadecimal
characters. They guard against changes of host or database. Restrict
access to the listeners independently.

For example, use GNU date and the CPU group for the last ten minutes.

```sh
source_id='paste the JSON source_id here'
host_id='paste the Yama-OS-Host-ID header value here'
from=$(date -u -d '10 minutes ago' +%FT%TZ)
to=$(date -u +%FT%TZ)
curl -sS -i --get "$base/os/history" \
  --data-urlencode "source=$source_id" --data-urlencode "host_id=$host_id" \
  --data-urlencode "from=$from" --data-urlencode "to=$to" \
  --data-urlencode series=cpu.total --data-urlencode series=cpu.user
```

Every OS request requires one `source` and one `host_id` for the current
agent view. Check `Yama-Source-ID` and `Yama-OS-Host-ID` against them
before using a result. Responses include `Cache-Control: no-store` and
the capability header. Use RFC3339 bounds and [exact catalog names](os-metrics.md#read-the-panels).

- **`/os/history`** includes both `from` and `to` and allows equal bounds.
  Repeat `series` for distinct names in one performance group, or replace
  all `series` arguments with a single `family` such as `network.traffic`.
  Each UTC sample contains available values. Missing members are absent.
  An empty object marks a gap, `0` is a measurement and `[]` means there
  are no samples. Both network directions use nonnegative rates.

```json
[
  {"timestamp":"2026-12-21T10:00:00Z","values":{}},
  {"timestamp":"2026-12-21T10:00:10Z","values":{"cpu.total":10,"cpu.user":7.5}}
]
```

Request `cpu.total` alone or alongside individual modes. The agent adds
the seven stored non-idle percentages, including IOWait and Steal, when
reading history. A fully idle sample returns zero. If any mode is missing,
the response omits `cpu.total` and still reports available requested modes.

With `host_info` enabled, inspect the last recorded state and the boot
time changes for the same period.

```sh
curl -sS -i --get "$base/os/info" \
  --data-urlencode "source=$source_id" --data-urlencode "host_id=$host_id" \
  --data-urlencode "to=$to"
curl -sS -i --get "$base/os/info/host.boot_time/history" \
  --data-urlencode "source=$source_id" --data-urlencode "host_id=$host_id" \
  --data-urlencode "from=$from" --data-urlencode "to=$to"
```

- **`/os/info`** takes only `to` besides the IDs. It returns a JSON object
  keyed by field name. Each available field holds `timestamp`, `type` and
  `value` at or before that cutoff. CPU and memory are gauges, the other
  five fields are text. Boot time is an RFC3339 UTC value separate from
  the time the agent observed it.
- **`/os/info/{name}/history`** requires `from` before `to`. Each
  [scalar page](#page-through-metric-history) has nullable `at_start` and
  `at_end`, up to 25 `records` in `(from, to]` newest first and a `next`
  string. When nonempty, pass it as `cursor` with the same IDs, field
  and bounds. Restart at page one if a record expires.

All three routes allow 30 seconds and 32 MiB of encoded JSON. Performance
history also allows up to 100,000 samples, 500,000 values and 512 distinct
family keys per request. The two history routes share two concurrent slots.
The cutoff lookup runs independently. Discard incomplete responses.

| HTTP error | Action |
| --- | --- |
| 400 | Check names, bounds, IDs, cursor, duplicate or unknown parameters and remove any request body. |
| 404 | Check the platform, capability and individual group switch. |
| 405 | Use GET to read data. Only GET and HEAD are allowed. |
| 408 | A read timed out or was canceled. Shorten the period. |
| 409 | The host or source changed. Repeat discovery and confirm the new target before reading again. |
| 422 | A result exceeds the limits. Request a shorter range or fewer named series. |
| 500 | Check the [agent log](logging.md#diagnose-linux-host-sampling) for a read failure. |
| 503 | Wait for a usable host identity or a free history slot before retrying. |

## Read a dynamic family

Enable [wait_activity](metrics.md#dynamic-metric-families) first.
Supply exactly one nonempty UTF-8 `family` parameter. Reuse `source_id`
from the discovery example above or omit the source option.

```sh
curl -i --get --data-urlencode 'family=wait_activity' \
  --data-urlencode "source=$source_id" \
  'http://127.0.0.1:19260/api/v1/dynamic/snapshots'
```

The response includes `family` and `snapshots`. Each snapshot has a
`timestamp`, `value_type`, and an `observations` array of `{key, value}`
objects. An empty observations array records a successful collection with
zero categories, including a grouped output of `{}`. A category with
`value: 0` is a reported reading.

For example, this response shows a quiet sample followed by two sessions
waiting on I/O.

```json
{
  "family": "wait_activity",
  "snapshots": [
    {"timestamp":"2026-09-24T10:00:05Z","value_type":"gauge","observations":[]},
    {"timestamp":"2026-09-24T10:00:15Z","value_type":"gauge","observations":[{"key":"IO","value":2}]}
  ]
}
```

Family reads support the same `from`, `to`, and `source` parameters. A range
over 100,000 snapshots, 500,000 observations, 512 categories, or 32 MiB of
encoded data returns `422` with `dynamic_range_too_large`. The agent serves
up to two family history requests concurrently and can return `503` with
`dynamic_history_busy` when busy. The dashboard has its own plot limits
described under [Display limits and averaging](charts.md#display-limits-and-averaging).

An empty `snapshots` array means no snapshots in the window. Shorten the
window for a 422 response, and retry a busy agent later. A family history
request has a 30-second deadline and can return 408 on timeout or cancellation.
Storage failures can return 500. Check the [agent logs](logging.md) for
`metric_read_failed` or `dynamic_history_failed` before retrying.
