# YAMA — Yet Another Monitoring Agent

A minimal PostgreSQL metrics collector with a companion web dashboard. Single static binaries, zero runtime dependencies.

## Contents

- [Features](#features)
- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
- [Configuration reference](#configuration-reference)
- [Web Dashboard (yama-web)](#web-dashboard-yama-web)
- [How collection is scheduled](#how-collection-is-scheduled)
- [Adding Metrics](#adding-metrics)
- [Development](#development)
- [Project Structure](#project-structure)

## Features

- Collects PostgreSQL metrics via configurable SQL queries
- Per-metric enable/disable and collection interval overrides
- Embedded BadgerDB storage — no external database server
- REST API for querying collected data points
- Independent metric history for each configured PostgreSQL source
- Dynamic metric families with stacked activity charts
- A web dashboard (`yama-web`) with a grouped agent directory and live panels for each PostgreSQL source
- Graceful shutdown on SIGTERM/SIGINT
- Static binaries, pure Go: copy and run

## Prerequisites

- A running PostgreSQL instance
- Writable filesystem for the data directory
- Go as specified in `go.mod` and `make` when building from source

## Quick Start

### 1. Build

```
make build
```

Produces `./bin/yama` (the agent) and `./bin/yama-web` (the dashboard
frontend).

### 2. Configure

```
cp configs/config.yaml.example ./config.yaml
cp configs/metrics.yaml.example ./metrics.yaml
```

Set `postgres.host` and `postgres.user` in `config.yaml`. Supply the password
in the file or via `PG_PASSWORD` when the file value is empty. The copied
metrics file collects only `select_1`. Optional examples can be enabled
together with their matching dashboard panels.

By default the agent uses at most **1** concurrent PostgreSQL connection
(`postgres.max_db_connections`, minimum 1): all metric collections run
serially over it. Raise it only if the monitored instance can afford more
connections — as a rule of thumb, pick `N` so that the total query time of
one collection cycle comfortably fits within your shortest interval.

### 3. Run

```
export PG_PASSWORD="your-password"
./bin/yama --config ./config.yaml --metrics ./metrics.yaml
```

### 4. Query collected data

Metric requests return a JSON array of `{"timestamp":"...","value":...}`
points from the current PostgreSQL source, ordered by timestamp. A metric
with no points in the window returns `[]`. Successful responses identify
the source in the `Yama-Source-ID` header.

Last 3 hours up to now (the default window):

```
curl "http://localhost:8080/api/v1/metrics/select_1/data"
```

A specific time period via `from`/`to` (RFC3339 timestamps, both inclusive;
`to` defaults to now when omitted):

```
curl "http://localhost:8080/api/v1/metrics/select_1/data?from=2026-09-24T10:00:00Z&to=2026-09-24T11:00:00Z"
```

From a fixed point until now:

```
curl "http://localhost:8080/api/v1/metrics/select_1/data?from=2026-09-24T10:30:00Z"
```

Example response:

```json
[
  {"timestamp":"2026-09-24T10:00:05.123456789Z","value":1},
  {"timestamp":"2026-09-24T10:00:15.123501002Z","value":1}
]
```

Unparseable `from`/`to` values return `400 Bad Request` with a JSON error
naming the invalid parameter; non-GET methods return `405 Method Not Allowed`.

Discover the effective PostgreSQL host, port, database, and source ID
with this request.

```sh
curl "http://localhost:8080/api/v1/source"
```

Pass the returned `source_id` as `source` to require that specific source.

```sh
source_id='paste the returned source_id here'
curl -i --get --data-urlencode "source=$source_id" \
  "http://localhost:8080/api/v1/metrics/select_1/data"
```

An empty, malformed, or repeated `source` returns `400 Bad Request`. A
well-formed ID for a different source returns `409 Conflict` and the current
ID in `Yama-Source-ID`. Once the agent is running, source discovery reports
the configured target without testing PostgreSQL connectivity.

To query a dynamic family, request its complete snapshots for the selected
source and window.

```sh
curl -i --get --data-urlencode 'family=wait_activity' \
  --data-urlencode "source=$source_id" \
  'http://localhost:8080/api/v1/dynamic/snapshots'
```

The response includes `family` and `snapshots`. Each snapshot has a
`timestamp`, `value_type`, and an `observations` array of `{key, value}`
objects. An empty observations array records a successful collection with
zero rows. A category with `value: 0` is a reported reading.

Family reads support the same `from`, `to`, and `source` parameters. A range
over 100,000 snapshots, 500,000 observations, 512 categories, or 32 MiB of
encoded data returns `422` with `dynamic_range_too_large`. The agent serves
up to two family history requests concurrently and can return `503` with
`dynamic_history_busy` when busy. The dashboard has its own plot limits
described under [Chart time ranges](#chart-time-ranges).

### 5. Stop

`Ctrl+C` or `kill -TERM <pid>` — the agent drains and exits cleanly.

## Configuration reference

The binaries load their YAML files at startup. Paths default to the process
working directory. Use spaces for indentation. Unknown configuration fields
are rejected.

| File | Template | Reload by restarting |
| --- | --- | --- |
| `config.yaml` | [Agent settings](configs/config.yaml.example) | `yama` |
| `metrics.yaml` | [Metric definitions](configs/metrics.yaml.example) | `yama` |
| `webui.yaml` | [Dashboard settings](configs/webui.yaml.example) | `yama-web` |
| `graphs.yaml` | [Panel definitions](configs/graphs.yaml.example) | `yama-web` |

`sandbox/run.sh` resets its sandbox data and logs before launching both
binaries. Restart the affected binary directly when keeping existing history.

### Agent settings

| Field | Default | Meaning |
| --- | --- | --- |
| `postgres.host` | Required | Monitored PostgreSQL host |
| `postgres.port` | `5432` | PostgreSQL port |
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

Use duration strings such as `5s` or integer seconds. A metric's effective
`query_timeout` must be at most its effective `interval`, after applying
any overrides. For example, use `interval: 1s` and `query_timeout: 1s`
together when the global timeout is `3s`.

#### Finding agent sessions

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

## Web Dashboard (yama-web)

One `yama-web` process serves a directory of YAMA agents and a dashboard for
each one. Use agents with the source-aware API. The web server must be able
to reach each agent's read-only HTTP API. Browsers contact only the web
server. Anyone who can view this frontend can see its configured addresses
and open each dashboard. Choose agents that share the same audience.

### 1. Configure

```
cp configs/webui.yaml.example ./webui.yaml
cp configs/graphs.yaml.example ./graphs.yaml
```

For example, to monitor a primary and a replica with the same dashboard and
a test system with its own graphs, put the following in `webui.yaml`.

```yaml
agents:
  billing-primary:
    host: db01.example.com
    description: Invoice primary
    environment: Production
    group: Billing
  billing-replica:
    host: db02.example.com
    port: 8080
    timeout: 3s
    description: Read replica
    environment: Production
    group: Billing
  crm-test:
    host: db03.example.com
    environment: Test
    group: CRM
    graphs: graphs/crm.yaml
ui:
  listen: ":8081"
refresh:
  interval: 5s
  agent_healthcheck_interval: 30s
```

Each key under `agents` is a unique, case-sensitive ID used in bookmarks.
Use ASCII letters, digits, periods, underscores and hyphens. The names
`.` and `..` are reserved. Keep the same ID when an endpoint moves and
give an unrelated system its own ID. Configure at least one named entry.

| Field | Default | Meaning |
|---|---|---|
| `agents.<id>.host` | Required | YAMA agent hostname or IP as seen by yama-web |
| `agents.<id>.port` | `8080` | Agent API port, from 1 to 65535 |
| `agents.<id>.timeout` | `5s` | Deadline for each request to this agent |
| `agents.<id>.description` | Empty | Plain text shown with the ID |
| `agents.<id>.environment` | Empty | Free-form label for filtering |
| `agents.<id>.group` | `Default` | Group heading in the directory |
| `agents.<id>.graphs` | `--graphs` | Complete replacement graph file for this agent |
| `ui.listen` | `:8081` | Dashboard listen address |
| `refresh.interval` | `5s` | Automatic panel refresh interval |
| `refresh.agent_healthcheck_interval` | `30s` | Automatic checks while the directory is visible |

Durations accept positive strings such as `5s` or positive integer seconds.
**Auto-refresh Off** pauses a dashboard independently of directory checks.
The agent reports the PostgreSQL address. For example, `localhost` in
`webui.yaml` refers to the web server, while `localhost` in a reported
database address refers to the agent's environment.

Relative `graphs` overrides start in the directory containing `webui.yaml`.
The common `--graphs` path still starts in the working directory. Multiple
agents can share one file. Each file defines its own graph names. The
frontend validates referenced files at startup even if an agent is down.
Restart yama-web after changing settings or graph definitions.

#### Graph settings

`graphs.yaml` defines one panel per entry. Within each category, panels
follow file order, with up to two per row on wide screens and one on narrow
screens. The [graph example](configs/graphs.yaml.example) includes
optional panels for the metrics in [metrics.yaml.example](configs/metrics.yaml.example).
Use `graphs: []` for a dashboard with no panels.

```yaml
graphs:
  - name: "Active Sessions"
    metric: active_sessions
    color_hex: "#3EA31C"
    transparency: 65
  - name: "Wait Event Types"
    category: Waits
    column_chart: true
    metric:
      - name: we.CPU
        color_hex: "#3EA31C"
      - "we.IO"
      - name: we.Lock
        color_hex: "#F72107"
  - name: "Wait Activity"
    category: Waits
    family: wait_activity
    chart: line
    transparency: 50
```

| Field | Rule |
| --- | --- |
| `name` | Required panel title, unique across all categories |
| `category` | Optional string on a `metric` or `family` graph. Omitted or blank strings use `Default`. Non-string values, including explicit null, fail startup. |
| `description` | Optional help text. Hover over or activate the circled **i** beside the title to read it. |
| `metric` | One exact series name or a nonempty ordered list of distinct series |
| `family` | One dynamic metric name. Choose either `metric` or `family` for each graph |
| `rate` | Optional YAML Boolean, defaults to `false`. Set `true` on a graph of named counters to show their increase per second |
| `color_hex` | Optional `"#RRGGBB"` for a named series |
| `transparency` | Optional graph-level YAML integer from `0` through `100` |
| `thresholds` | Optional list of horizontal reference lines for the graph |
| `column_chart` | YAML boolean, defaults to `false` |
| `chart` | Family-only display mode. Accepts `line`, `stacked_area`, or `stacked_bar` |

The dashboard trims surrounding whitespace from category names and preserves
case and internal spaces. Graphs with the same category appear together
even when separated in the file. **Default** appears first when populated,
including graphs explicitly assigned to it. Other categories follow their
first appearance. In the example, **Default** contains Active Sessions
and **Waits** contains Wait Event Types and Wait Activity. Grouping graphs
leaves the series in a dynamic family unchanged.

For a scalar `metric`, an optional `color_hex` belongs at the graph level.
In a metric list, each entry is a plain name or an object with `name` and
optional `color_hex`.
This includes lists with just one entry. The plain form
`metric: [db_stats.commits, db_stats.rollbacks]` uses the default palette.
Quote every color string so YAML parses the leading `#`. Both uppercase
and lowercase hex letters are accepted. A series without an override keeps
its original position in the six-color palette when others are hidden,
missing, or colored.
The same series can have a different color on another graph. Family graphs
assign category colors automatically. A threshold on either graph type can
set its own `color_hex` within the `thresholds` list.

`transparency` sets the opacity of plotted marks across the panel. It applies
to named lines, columns, and stacks, as well as dynamic lines, stacked areas,
and stacked columns. At `0`, plotted marks are invisible and values remain
inspectable in the tooltip and legend. At `100`, strokes, solid fills, and
sample marks show the full base color from `color_hex` or the palette.
Columns with spacing below one screen pixel keep solid colors over the grid,
including after zoom and at both original and interval-mean resolution. The
grid remains visible in gaps that the display can resolve. Named and dynamic line
fills use a light gradient that fades to zero at the baseline. The gradient peaks
at 18% of the configured opacity with one visible series or 9% with several.
Hover respects an explicit setting. If omitted, the chart uses its default
appearance both at rest and during inspection.

Define thresholds alongside `metric` or `family`. This example uses the
`active_sessions` metric from `configs/metrics.yaml.example`.

```yaml
graphs:
  - name: "Active Sessions"
    metric: active_sessions
    thresholds:
      - value: 20
        label: "Warning"
        color_hex: "#B45309"
        line_style: dashed
      - value: 40
        label: "Critical"
        color_hex: "#C63D49"
        line_style: solid
```

Only `value` is required. Use a finite number in the metric's plotted units.
For a percentage-valued metric, `80` means 80%. For a metric reporting
a ratio from 0 to 1, set the same level to `0.8`. The default is a gray
dashed line. An omitted or blank `label` displays the value alone.

Hover over a line, focus it with the keyboard, or tap it to read its
level. The plot's vertical scale includes the thresholds whenever it shows
readings, so quiet intervals can still show the distance to a limit. On a
stacked chart, compare the top of the stack with the reference line. The
lines keep their own colors at any `transparency` setting. Omit
`thresholds` or use `thresholds: []` for the ordinary data-only scale.

Metric names and SQL aliases match exactly. For `AS "CPU"` in the `we`
query, use `we.CPU` or `"we.CPU"` in the graph. The value `we."CPU"`
contains literal quotes and queries a different series. The frontend validates
graph structure on startup and can start while the agent is down. It does
not check whether a named series or family exists on the agent at startup.
Enable the matching agent metric and allow it to collect before expecting data.

A named graph with at least two configured series uses the text after the
last dot in legends and readings when every name has a nonempty suffix and
the same nonempty parent. Parents match case-sensitively.
For example, `[tx.total, tx.commits]` displays
`total` and `commits`, and `[we.CPU, we.IO]` displays `CPU` and `IO`. The full
configured list determines eligibility, including hidden, empty, and
unavailable series. Other named graphs display the configured names. Dynamic
family graphs display their recorded category names. Data requests, series
selection, and chart links use the full configured names.

| Graph | `column_chart: false` | `column_chart: true` |
| --- | --- | --- |
| Single named series | Line | One column per timestamp |
| Independent or mixed named series | Lines | Adjacent columns on a shared zero baseline |
| Named multi group such as `[we.CPU, we.IO, we.Lock]` | Lines | One stack per timestamp. The YAML order goes from bottom to top |
| Dynamic `family` | Stacked area | One stack per timestamp. Larger reported values start at the bottom |

Named column groups use the same rule as short labels. In both stacked column
modes, only positive readings paint a shape. A recorded zero stays available in the
tooltip and summaries. An absent reading contributes no segment or tooltip
value. A negative visible value or non-finite total shows a panel message.
Named lines and adjacent columns support signed readings.

Family graphs default to stacked areas. Set `chart: stacked_bar` for stacked
columns or `chart: line` for independent category lines. An explicit
`column_chart` overrides `chart: stacked_area` or `chart: stacked_bar`. Combining
`chart: line` with either `column_chart: true` or `column_chart: false` is a
configuration error.

A category line plots its own recorded values, including signed readings and
measured zeros. Dynamic counters use their recorded units. The line and its
gradient fill connect consecutive snapshots that report the category. Isolated
readings have a visible mark. An absent category breaks its line and fill, and
a successful empty snapshot breaks every line. In dense history, each line uses
the mean of that category's observed values in each interval. An interval without
observations for the category leaves a gap. One value type is required across
the selected range.

#### Counter rates

Use `rate: true` on a `metric` graph to plot activity per second. Choose
only series declared as `counter` in the agent's metrics configuration.
The DBA selects the series and `yama-web` applies counter behavior to all
of them. The setting works with individual counters and children of a
`multi` query. Dynamic `family` graphs use the recorded values.

```yaml
graphs:
  - name: "Database Transactions"
    metric: [db_stats.commits, db_stats.rollbacks]
  - name: "Database Transactions per second"
    metric: [db_stats.commits, db_stats.rollbacks]
    rate: true
```

Enable `db_stats` from `configs/metrics.yaml.example` to use these panels.
The first shows cumulative levels. The second uses the same stored readings
and divides each increase by the actual elapsed seconds. For example, a rise
from 1000 to 1050 over five seconds gives 10/s at the later reading.

The first reading of each series in the selected range establishes a
baseline. A decrease creates a gap and establishes a new baseline. A zero
increase is a measured zero. At least one valid pair is needed to draw the
chart. In dense ranges the panel averages the calculated rates in each display
interval. Legend statistics use the rates before that averaging. Configure
thresholds in the same units per second. The legend and hover readings
display rates with two decimal places.

### 2. Run

```
./bin/yama-web --config ./webui.yaml --graphs ./graphs.yaml
```

Then open `http://localhost:8081`. The directory starts with every group
collapsed, even when only one agent is configured. Open a group and
select an agent to view its dashboard. The YAMA logo highlights on
hover and keyboard focus. Activate it on any page to return to the list.

### Find an agent

On wide screens, the directory header puts search, filters, **Expand all**
and **Refresh** beside the YAMA logo and frontend address. The controls
wrap on smaller screens. **All**, **UP** and **DOWN** show how many agents
match the current search, environment and group.

Each group shows its own agent count and availability even when collapsed.
Select a group heading or focus it and press **Enter** or **Space** to
open it. Use **Expand all** to compare groups.

Search by name, description, address or database. Combine the environment
and group filters with **DOWN** to find unavailable agents. Matching
groups open automatically. **Clear filters** restores your previous
group choices. Select a column heading to change the order. Status
checks preserve the groups you opened or closed.

The list appears before the checks finish. The frontend checks each
configured agent's `GET /api/v1/source` endpoint on entry, when you select
**Refresh** and periodically while the page is visible. It reads no metric
history for this check. The interval is set in `webui.yaml`. Each tab
requests up to six checks at a time. The frontend runs at most twelve
directory checks across all viewers. An agent's `timeout` covers waiting
for a server slot as well as connecting and reading the response. A check
that exceeds the deadline reports **DOWN**. Slow agents can make a full
pass take longer than the interval. Results appear as they arrive.

**Last check** appears below **Web UI**. It shows a dash until the first
pass finishes, then the local time of the last completed pass. It stays
unchanged while a new check is in progress. The next interval starts
when that pass finishes.

| Agent status | Meaning |
|---|---|
| Checking | The first check is pending. |
| UP | The API returned a valid configured PostgreSQL source. This does not confirm database connectivity or fresh measurements. |
| DOWN | The check timed out, failed or returned an invalid source. You can still open the dashboard. |

For a failed check, **Last known** marks the address and time of the last
successful directory check for this agent. The frontend keeps that value
in memory. After a restart the address reads **Unavailable** until the
first success. Dashboards verify the source again before showing metrics.

The directory, dashboard and standalone charts share the [YAMA logo](logo/README.md)
and a compact Y icon for browser tabs. Both SVGs are built into `yama-web`.
On the dashboard, the first row of controls pairs
**Dashboard range** with **Show All** or **Hide All** when categories are
available. The second row pairs **Auto-refresh** with **Refresh**.

### Behavior

Every new dashboard document checks the metrics source and starts with
all categories closed. It reads no metric history until you open a row.
Click or tap a category, or focus it and press **Enter** or **Space**.
**Show All** opens the remaining groups. Once all are open, **Hide All**
closes them. These actions leave the URL and browser history unchanged.
Reload, Back and Forward restore the URL settings with categories closed.

Opening a category fetches its graphs even with **Auto-refresh** set to
**Off**. Closing it keeps completed results, legend choices, zoom and
series settings in that document. Reopening with the same selection and
source shows the cached readings and their original update time, even for
a rolling range. Use **Refresh** for current readings or wait for the next
scheduled update. A changed dashboard range takes effect on reopening
for graphs that inherit it. Graphs with an unchanged override keep their
results. An interrupted first load can retry on reopening.

Without JavaScript, expand a category and use the new-tab icon beside
the graph title. Each standalone chart loads immediately and shows
labeled series summaries.

- By default, each panel starts with the **last 15 minutes** of its metrics.
  Hover over the plot to inspect the nearest sample's local date, time and
  visible readings. The tooltip groups readings recorded at that timestamp
  in legend order. Axis labels and hover times use your browser's timezone,
  including daylight saving transitions. Each viewer sees their own local
  times after every refresh.
  With JavaScript disabled, the axis shows UTC. On the dashboard and standalone
  charts, the vertical guide marks the sample time or interval midpoint, and
  the matching horizontal guide follows the pointer across the plot. Both guides
  clear when you leave the plot, enter an empty interval, or start drag zoom.
  Inspection follows the current plot after resize and refresh.
- Dashboard legends start collapsed, even for a single metric. Select the
  divider below a plot to [inspect its series](#series-visibility).
- In a two-column layout, neighboring panels with closed legends stay
  aligned even while one is loading, empty or showing an error. Opening
  a legend makes only its own panel taller. Both plots stay in place.
- An empty plot shows a message over the grid and keeps the time axis
  for the selected period. Open the legend to see configured metric names
  and colors. A dash marks an unavailable reading or statistic. A recorded
  zero counts as a measured value. A dynamic family with no known series
  has no legend divider.
- If the agent becomes unreachable, the next refresh shows a banner
  and open panels can report unavailable data. Refresh after the agent
  returns or wait for a scheduled update. The frontend can also start
  while the agent is down.
- The page uses a light warm theme; all assets (including the vendored
  htmx) are embedded in the binary and served by the frontend itself — no
  CDN, no external requests, no Node/npm toolchain.

### Source context and shared links

Bookmark `/agents/billing-primary/` to go directly to that dashboard.
Individual charts use `/agents/billing-primary/chart?panel=...`. The
agent ID travels with every chart and refresh, so separate tabs can show
different agents even when they both report `localhost:5432/postgres`
and therefore have the same source ID.

On wide screens, the dashboard and standalone chart show the deployment
panel between the YAMA logo and the range and refresh controls. The panel
moves below them when space is tight. On phones, the service addresses
appear below the database address.

**Metrics source** shows the verified PostgreSQL host, port and database
as `host:port/database`. **Web UI** shows the frontend process hostname and
the TCP port bound by `yama-web`. **Agent** shows the configured API host,
port and agent ID. When shown side by side, the source and services each
occupy half of the panel.

For example, an HTTPS proxy on port `443` can forward to `yama-web` on port
`8081`, and the header will show `web-01:8081` when the process runs on
`web-01`. In a container the hostname can be the container name. Configure
the web client with the agent endpoint that serves discovery and metric
requests directly.

The source ID depends on the effective values of `postgres.host`,
`postgres.port`, and `postgres.database`. Returning to the same tuple
resumes its attributed history. A different tuple has its own history.
Changing the physical cluster behind the same configured address keeps
the same ID.

A live dashboard follows a detected change on refresh, clears cached
graphs even in closed categories and displays a source-change notice.
Use **Refresh** to check with polling off.
Reloading or opening a source-bound link verifies the requested source.
If the agent has moved to a different source, choose **Use current
source** to reopen the view for that target.

### Upgrade and rollback

Legacy `agent.host`, `agent.port` and `agent.timeout` settings continue
to work under the ID `default`. Omitting both sections preserves the
original `localhost:8080` endpoint. Use one configuration format at a time.
To add agents, replace `agent` with `agents` and give each entry an ID.
Keep `default` for the original agent to preserve its scoped links.

The bare `/` now opens the directory. Old dashboard links with parameters
and old `/chart` links open the only configured agent or ask you to select
one, keeping their original parameters. Reload open tabs after upgrading.
To roll back the frontend, restore a legacy configuration and remove
`refresh.agent_healthcheck_interval`. This change requires no storage
migration or agent update for agents that already support source discovery.

For graph categories alone, restart the upgraded `yama-web` and reload
open tabs. Existing graphs appear under **Default**. You can add
`category` fields gradually. Remove them before returning to a web
version whose strict configuration parser predates categories.

When upgrading from a version without source verification, stop the
existing processes and back up the inactive Badger directory.
Start the upgraded `yama` on the existing directory, then start the upgraded
`yama-web` and reload open dashboard tabs. The existing config files still
apply. The upgraded agent writes attributed samples alongside legacy
records. Previously collected rows without source information remain
preserved outside current-source charts, so the visible history can
initially be shorter.

The new dashboard requires the upgraded agent to verify readings. For
rollback to the prior pair of binaries, use a separate copy of the
pre-upgrade backup and keep the upgraded data directory for recovery.
Use YAML files compatible with the prior binaries when rolling back.
The prior agent reads the legacy layout with its original data semantics.

### Chart time ranges

Choose **1m, 5m, 15m, 30m, 1h, 3h, 6h, 12h or 24h** for the dashboard. Each panel
inherits that range until you choose a panel override. Clearing the override
restores the dashboard selection. A relative range advances with each poll.
The URL records your choices so you can share a view or revisit it with Back.

In **Dashboard range**, choose **Custom period** below **Last 24h** to enter
a **Start** and **End** to the second in the displayed browser timezone.
Choosing **Custom period** sets **Auto-refresh** to **Off** and stops polling.
The menu shows **Custom period** while you edit. The current chart range
stays applied until you select **Apply**. Applying a new period refreshes
open panels that inherit the dashboard range and keeps all series settings
and panel overrides. Automatic and manual refreshes reuse the fixed bounds.
Choose a dashboard preset to resume a rolling range and hide the calendar.
Choose **Custom period** again to reopen the calendar with its draft intact.
Choosing the already applied preset closes the calendar without refreshing
the charts. Auto-refresh stays Off after Apply or a preset change until you
choose a cadence. You can still use **Refresh** while paused.

If a clock change skips a local time, choose another time. When a time
occurs twice, choose the occurrence by its UTC offset and timestamp. The
chosen end instant must follow the start instant. The form shows any error
beside the fields and keeps the current view in place.

If the browser timezone changes while you edit the period, the form shows
the current timezone and asks you to reload. Reload the dashboard and review
both times before applying. The current applied period stays in the URL.

A shared fixed link shows the same period in the viewer's browser timezone.
Reapplying an unchanged bound preserves its exact timestamp, including any
fractional seconds.

| Example query | Result |
| --- | --- |
| `?range=3h` | Each panel shows the last three hours when opened. |
| `?range=3h&p.Active%20Sessions.range=15m` | Active Sessions shows fifteen minutes and other panels inherit three hours. |
| `?from=2026-10-20T18:00:00Z&to=2026-10-20T21:00:00Z` | Polls repeatedly fetch the same fixed period. |

Use either `range` or a complete, increasing RFC3339 `from` and `to` pair.
Prefix any of these keys with `p.<graph name>.` for one panel. URL-encode
graph names and timestamp offsets. Invalid or conflicting panel selections
inherit the dashboard range. The dashboard and standalone charts use a rolling
15-minute window when the dashboard range is absent or invalid.
At twelve hours and above, ticks include the local date. Charts draw
individual readings or rates through 3,000 distinct timestamps and 48,000
visible values per panel. When either limit is exceeded, the chart uses a
shared time grid and draws each series' arithmetic mean in each interval.
Inspect the plot to see the interval bounds and its means. A measured zero
counts as a reading. An interval without readings is a gap. The legend uses
values before display averaging, and the vertical scale fits the values drawn.

Three hours of ten-second samples across three synchronized series fit as
1,080 time positions and 3,240 original values. Six hours of five-second
samples across the same series use 2,160 ten-second intervals showing 6,480
means. Visibility changes recalculate both budgets for the selected series.

### Open a chart in its own tab

Select the new-tab icon beside the range controls in a panel header to open
that chart in its own tab. When **Reset** is visible, the icon sits immediately
to its right. You can also copy the link to share the chart with its applied
range, visible series, compact Y-axis setting, auto-refresh cadence and zoom
Reset destination.
Rolling ranges advance with each refresh, and fixed periods keep their exact
timestamps.

The plot uses the available viewport space while keeping axis labels the same
size. The standalone chart shows all known legend entries without a collapse
control, even if the dashboard legend was closed. Shorter views can scroll
when the controls and plot need more room. The chart tab has its own
range, series, zoom and refresh controls. Its changes apply only to that tab,
and its refresh requests fetch only the chart's visible series. Edits to
calendar fields enter the link when you select **Apply**.

### Compact Y-axis labels

Select the inward-arrows button labeled **Compact Y-axis labels** in a
panel header to shorten its Y-axis captions with suffixes such as **K**
for thousands and **M** for millions. An orange border shows when compact
labels are active. The control defaults to off and changes the captions
immediately without fetching metric data. Tooltips and legends keep full
decimal values, and the chart keeps its current scale and range.

The setting belongs to the panel and is saved in the URL as
`p.<graph name>.compact=1`. Switching it off removes that field. Reload,
browser history and links to individual charts restore the setting from
their URLs. Graph YAML requires no changes.

### Series visibility

Click anywhere on the divider with the downward chevron below a plot to
open its legend. Click again to close it. You can also focus the divider
and press **Enter** or **Space**. Each dashboard panel remembers this
choice through refreshes, range changes, zoom and **Reset**. Reloading
the dashboard closes all legends. Opening or closing a legend leaves the
series selection and shared link unchanged.

The table lists **Series**, **Current**, **Min**, **Max** and **Mean**.
Each row uses the series color. A dash means the statistic is unavailable.
Each visible series has its own minimum, maximum and arithmetic mean for
the panel's selected period. These statistics use the original observations
before display averaging, even in a stack. Measured zeros count. Missing
observations are excluded. **Mean** shows two decimal places.

For [counter rates](#counter-rates), all three statistics use the valid
per-second rates in the selected period, rounded only for display. If the
counter resets at the latest sample, **Current** shows a dash and earlier
valid rates still contribute to **Min**, **Max** and **Mean**.

On a multi-series panel, click a legend row to isolate that metric.
Ctrl+click (Cmd+click on macOS) adds or removes a series. Clicking
the sole visible series, or removing the last selected series restores
the complete graph. Dimmed rows remain available for selection.

The server fetches only selected metrics and fits the scale and summaries
to them. Each metric retains its configured color. Selection is shared by
repeated URL fields such as `p.Database%20Transactions.series=db_stats.commits`
and `p.Database%20Transactions.series=db_stats.rollbacks`. Invalid names
or duplicate selections show all series. Selection survives polling, zoom,
reset and browser history.

### Drag to zoom

Drag horizontally inside a chart with the mouse to inspect a smaller period.
The selected panel redraws with finer intervals while the selection is dense
and shows the original values and exact timestamps as soon as both limits fit.
For example, a fifteen-minute selection of 180 five-second samples can show
each reading. The panel reuses complete verified originals when available and
keeps the last successful fetch time. It fetches the exact selected period
when it has only means or lacks complete raw coverage. A covered period
without readings shows “No data”. Other panels keep their selections.

Use **Reset** to restore the panel's range before zooming.
A restored rolling range ends at the new request time. Choose a preset
to return to a rolling range. Zoom and Reset update browser history and can
be shared by URL. Nested zooms keep the original reset destination in
`p.<graph name>.zoomBack`. Automatic and manual refresh retain zoomed bounds.
Drags shorter than eight pixels or ending outside the plot are cancelled.
Press Escape to cancel a selection. This interaction uses a desktop mouse.

### Refresh cadence

Choose Off, 5s, 10s, 30s, 1m or 5m, or enter a custom whole minute/hour
interval such as `15m` or `2h` (one minute through 24 hours).
`?refresh=30s` shares the cadence. Without a valid URL cadence, the dashboard
uses `refresh.interval` from `webui.yaml`. The interval defaults to `5s` when
the config omits it. Cadence changes replace the current history entry.

Scheduled updates and **Refresh** check connectivity and the metrics
source even when all categories are closed. **Off** stops both status
and chart polling. **Refresh** runs one update even while paused. Both
manual and scheduled updates fetch only graphs in open categories or
the single standalone chart. Relative ranges advance to the current
time and fixed ranges retain their bounds.

On the dashboard and standalone chart, **Last updated** appears below
the database address in **Metrics source**. It shows the oldest successful
update among the displayed panels in your browser's timezone. It shows a
dash with all categories closed and **Awaiting data** while any displayed
panel lacks a first success. Pausing preserves each panel's update time.
If a panel fails to refresh, it keeps its last successful update time.
**Last updated** can still advance when another panel with older data
refreshes successfully.

### Dashboard design tokens

The embedded stylesheet in `internal/web/server/assets/app.css` defines
the tokens shared by panels, legends, tooltips and dashboard controls.

| Purpose | CSS custom properties |
| --- | --- |
| Page, panel and inset backgrounds | `--bg`, `--panel`, `--surface-soft` |
| Borders and chart guides | `--border`, `--grid` |
| Text, secondary text, accent and errors | `--text`, `--muted`, `--accent`, `--error` |
| Interface and detail typography | `--font-ui`, `--font-detail` |
| Spacing scale | `--space-1`, `--space-2`, `--space-3`, `--space-4`, `--space-6` |
| Corner radii and floating tooltip shadow | `--radius-sm`, `--radius-panel`, `--shadow-float` |

The chart renderer uses the configured `color_hex` when present and falls
back to the palette at the series' position in the graph's metric list.
The matching legend row receives `--series-color`, which also colors its
tooltip marker.

## How collection is scheduled

Collection runs in cycles driven by `collector.interval`: the agent wakes,
determines every metric whose time since last collection has reached its
effective interval (its own `interval` override, else the global one), and
collects them all within that cycle — sequentially when
`postgres.max_db_connections` is 1 (the default), or up to that many at a
time otherwise. Every data point in a cycle carries the **same timestamp**:
the cycle wake time, so series stay aligned even when a cycle takes long to
drain.

Per-metric intervals interact with cycles as follows:

- The scheduler sets its timer for the earliest due metric. A metric with
  `interval: 1s` and a timeout of at most `1s` is due about every second,
  even when other metrics inherit a longer global interval.
- A **longer** per-metric interval (e.g. 30s inside a 5s global) collects
  only when due — every 30s — with no redundant work.
- If a metric's previous collection is still running when it comes due
  again, that cycle is skipped (no queue pile-up) and it resumes on its
  next due cycle.

## Adding Metrics

Edit `metrics.yaml` to add queries. Each definition needs a unique `name`,
a SQL `query`, and a `type`. Set `enabled: false` to skip collection.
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

### Queries in SQL files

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
and PostgreSQL query errors are reported during collection. The startup
log summarizes loaded files and metrics. Set `YAMA_LOG_LEVEL=debug` in
the agent's environment to log the metric name, filename and byte count
for each enabled file reference.

### Metric types

Each metric declares one of four types via the `type` field.

| Type | Meaning | Typical use |
|---|---|---|
| `gauge` | A point-in-time value that can go up or down | session counts, table sizes, replication lag |
| `counter` | A cumulative value that may reset | `pg_stat_*` totals such as transactions or tuples read |
| `multi` | One query producing several named series | several `pg_stat_*` values from a single scan |
| `dynamic` | One query producing a snapshot of category and value rows | sampled session counts grouped by wait category |

Notes:

- A `gauge` or `counter` query MUST return exactly **one row with one
  numeric column**. Return a non-NULL value of type `integer`, `bigint`,
  `real`, `double precision`, or `numeric`. Both types store the reported
  reading. The web dashboard can display that history as
  [rates per second](#counter-rates).
- Every point of one collection cycle shares the cycle timestamp (see
  [How collection is scheduled](#how-collection-is-scheduled)), regardless
  of metric type.

### Multi metrics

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
  set. Any mismatch (renamed, dropped, or extra column) fails that
  collection run only: it is logged with both column sets, no points are
  written, and later runs continue.
- The sub-series (`db_stats.commits`, `db_stats.reads`, ...) are ordinary
  series: they appear in the agent API like any metric and can be mixed
  freely with other metrics in dashboard graphs.
- Match SQL aliases exactly, including case. The `we` example in
  [metrics.yaml.example](configs/metrics.yaml.example) uses quoted aliases
  and always returns one row. A quiet period produces recorded zero counts
  for the chosen categories.
- Configured names must not collide: a declared metric named
  `db_stats.commits` alongside the multi metric above is rejected at
  startup.

### Dynamic metric families

To display sampled PostgreSQL wait activity, add the `wait_activity` metric
from [the metrics example](configs/metrics.yaml.example) to `metrics.yaml`
and enable the matching [graph example](configs/graphs.yaml.example) in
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

A stack shows the categories reported at one sample time, with the largest
reading at the bottom and ties in ascending category order. A category
keeps its color when its position changes. An empty result leaves a gap.
A recorded zero stays in hover and summaries. Stacked areas also mark
recorded zeros on the plot. The legend shows a current value only for
categories present in the latest successful snapshot. Category names and
range statistics remain available. Stacked plots require nonnegative
observations. All family plots require one base type per range. The API
retains signed values and the recorded type. Narrow the range if it includes
a type change or exceeds the required plot detail.

Click a category's row in the legend to isolate it. Ctrl or Cmd click
toggles visibility.
The category selection stays in the URL through refresh, zoom, and a separately
opened chart. If a selection leaves no visible observations, use **Show all
series** to restore the family, even with the legend closed. The example's
SQL labels sampled sessions with no reported wait type as `CPU`. It counts
sessions at sampling time.

## Development

```
make build    # build both binaries (yama, yama-web)
make test     # run tests
make lint     # go vet + gofmt check
make css      # optional: recompile the dashboard CSS (Tailwind standalone CLI)
make clean    # remove build artifacts
```

### Dashboard browser checks

From the repository root, install the development browser tools in a temporary
directory and run the checks against the built dashboard.

```sh
make build
browser_tools=$(mktemp -d)
npm install --prefix "$browser_tools" playwright
"$browser_tools/node_modules/.bin/playwright" install chromium
export PLAYWRIGHT_MODULE="$browser_tools/node_modules/playwright"
node --test internal/web/server/testdata/chart_tab.cjs
node --test internal/web/server/testdata/reuse_samples_on_zoom.cjs
node --test internal/web/server/testdata/date_time_picker.cjs
node --test internal/web/server/testdata/compact_axis_labels.cjs
node --test internal/web/server/testdata/compact_axis_toggle.cjs
node --test internal/web/server/testdata/source_history.cjs
node --test internal/web/server/testdata/graph_categories.cjs
node --test internal/web/server/testdata/agent_directory.cjs
node --test internal/web/server/testdata/empty_chart_panels.cjs
node --test internal/web/server/testdata/dynamic_history.cjs
node --test internal/web/server/testdata/graph_rate.cjs
node --test internal/web/server/testdata/graph_transparency.cjs
node --test internal/web/server/testdata/dense_column_opacity.cjs
node --test internal/web/server/testdata/graph_thresholds.cjs
CHROME_PATH=$(node -p 'require(process.env.PLAYWRIGHT_MODULE).chromium.executablePath()') \
  node --test internal/web/server/testdata/stacked_vectors.cjs
```

Set `YAMA_WEB_BINARY` to use a different built executable, `PLAYWRIGHT_MODULE`
to use Playwright from another location, or `CHROME_PATH` to use an installed
Chrome or Chromium executable. The checks run the built dashboard against a
temporary loopback agent fixture. The dashboard itself runs from the Go
binary with embedded assets.

### After cloning to a new computer

Install the Go version in `go.mod` and download the modules with
`go mod download`.

For spec-driven development, install the [OpenSpec CLI][openspec] and use
the checked-in [Superpowers bridge][bridge]. Validate them from the
repository root.

```sh
openspec schema validate superpowers-bridge
openspec validate --all --strict
```

When you are ready to start work, replace `my-change` with the name of
your change. The project config selects `superpowers-bridge` by default.

```sh
openspec new change my-change
openspec status --change my-change
openspec instructions brainstorm --change my-change
```

Use `openspec status` to find the next artifact and `openspec instructions`
to read its instructions. Once the plan is ready, use
`openspec instructions apply --change my-change` for the ordered apply steps.
When a change is held for maintainer review after apply, keep the worktree
available for review and wait for approval before committing or archiving.

To run the bridge with an assistant, install [Superpowers][superpowers] using
your assistant's setup instructions. The bridge's apply phase requires
subagent support and the skills listed in the [bridge guide][bridge].

Run `openspec config profile` to set your global OpenSpec workflow profile.
Keep the default workflows and enable **Verify change**. Select a delivery
mode that includes skills so the CLI generates `openspec-verify-change`. Run
`openspec init` and select your assistant, or run `openspec update` if its
integration is already set up. Keep generated files local with the repository's
Git exclude file (see `git rev-parse --git-path info/exclude`) and check
`git status --short` before committing. If the verification skill is
unavailable, use `openspec instructions verify --change my-change` and
record the prescribed checks in the change's `verify.md`.

[openspec]: https://github.com/Fission-AI/OpenSpec
[bridge]: openspec/schemas/superpowers-bridge/README.md
[superpowers]: https://github.com/obra/superpowers

## Project Structure

```
cmd/yama/              Agent entry point
cmd/yama-web/          Dashboard frontend entry point
internal/config/       Agent configuration loading and validation
internal/postgres/     PostgreSQL connection management
internal/collect/      Metric collector and scheduler
internal/store/        BadgerDB storage layer
internal/api/          REST API handlers
internal/web/          Dashboard frontend (config, agent client, chart, server)
logo/                  YAMA logo, SVG tab icon and transparent logo PNGs
configs/               Example configuration files
```
