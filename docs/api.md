# Agent HTTP API

[Documentation](README.md)

These read-only requests use the [agent](agent.md) on port 8080.
Use the endpoint for the process that collected your data.

| GET path | Result |
| --- | --- |
| `/api/v1/source` | Configured PostgreSQL target |
| `/api/v1/metrics/{name}/data` | Gauge, counter or one named child of a multi query |
| `/api/v1/dynamic/snapshots?family={name}` | All categories of a dynamic query at each sample time |

## Read a series

Metric requests return a JSON array of `{"timestamp":"...","value":...}`
points from the current PostgreSQL source, ordered by timestamp. A metric
with no points in the window returns `[]`. Successful responses identify
the source in the `Yama-Source-ID` header.

Omit both bounds for the last three hours.

```sh
curl "http://127.0.0.1:8080/api/v1/metrics/select_1/data"
```

For a fixed period supply both inclusive RFC3339 timestamps. An omitted or
empty `from` defaults to three hours before request time, even with an explicit
`to`. An omitted or empty `to` defaults to now.

```sh
curl "http://127.0.0.1:8080/api/v1/metrics/select_1/data?from=2026-09-24T10:00:00Z&to=2026-09-24T11:00:00Z"
```

Supply only `from` to read from a fixed point until now.

```sh
curl "http://127.0.0.1:8080/api/v1/metrics/select_1/data?from=2026-09-24T10:30:00Z"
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

Check the last timestamp against the [collection interval](agent.md#how-collection-is-scheduled).
An empty array can mean a wrong name, a different source or no successful
collection yet. A point with `"value":0` is a measurement. Retry after one
interval. If samples stay empty or stale, check for `collection_failed`,
`connection_lost` or [skipped jobs](logging.md#investigate-a-missing-sample).
For a [multi query](metrics.md#multi-metrics) request the
full child name, such as `db_stats.commits`. The API returns the recorded
counter level even if the panel displays [rates](graphs.md#counter-rates).

## Verify the source

Discover the effective PostgreSQL host, port, database, and source ID
with this request.

```sh
curl "http://127.0.0.1:8080/api/v1/source"
```

Pass the returned `source_id` as `source` to require that specific source.

```sh
source_id='paste the returned source_id here'
curl -i --get --data-urlencode "source=$source_id" \
  "http://127.0.0.1:8080/api/v1/metrics/select_1/data"
```

An empty, malformed, or repeated `source` returns `400 Bad Request`. A
well-formed ID for a different source returns `409 Conflict` and the current
ID in `Yama-Source-ID`. Once the agent is running, source discovery reports
the configured target without testing PostgreSQL connectivity.

The source ID has 64 lowercase hexadecimal characters. It identifies the
[configured database address](agent.md#keep-history-across-restarts).
A dashboard agent ID such as `local` selects an API endpoint in
[webui.yaml](dashboard.md). Supplying `source` guards against a target
change. Only the current target's history is available through this API.

## Read a dynamic family

Enable [wait_activity](metrics.md#dynamic-metric-families) first.
Supply exactly one nonempty UTF-8 `family` parameter. Reuse `source_id`
from the discovery example above or omit the source option.

```sh
curl -i --get --data-urlencode 'family=wait_activity' \
  --data-urlencode "source=$source_id" \
  'http://127.0.0.1:8080/api/v1/dynamic/snapshots'
```

The response includes `family` and `snapshots`. Each snapshot has a
`timestamp`, `value_type`, and an `observations` array of `{key, value}`
objects. An empty observations array records a successful collection with
zero rows. A category with `value: 0` is a reported reading.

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
