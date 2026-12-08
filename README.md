# YAMA — Yet Another Monitoring Agent

A minimal PostgreSQL metrics collector with a companion web dashboard. Single static binaries, zero runtime dependencies.

## Contents

- [Features](#features)
- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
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
- Web dashboard (`yama-web`): live auto-refreshing panels served by a standalone binary
- Graceful shutdown on SIGTERM/SIGINT
- Static binaries, pure Go: copy and run

## Prerequisites

- A running PostgreSQL instance
- Writable filesystem for the data directory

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

Edit `config.yaml` — set at minimum `postgres.host` and `postgres.user`.
The password can be left empty and supplied via the `PG_PASSWORD`
environment variable.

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
encoded data returns `422` with `dynamic_range_too_large`. A busy agent can
return `503` with `dynamic_history_busy`.

### 5. Stop

`Ctrl+C` or `kill -TERM <pid>` — the agent drains and exits cleanly.

## Web Dashboard (yama-web)

`yama-web` is an independent dashboard binary: point it at any running,
**unmodified** agent and it serves a Grafana-style page of that agent's
metrics — no SSH, no `curl`, no Grafana server to install. It talks to the
agent's read-only API server-side (the browser only ever talks to the
frontend), so it can run on your laptop against a remote agent with just
the agent's HTTP port reachable.

### 1. Configure

```
cp configs/webui.yaml.example ./webui.yaml
cp configs/graphs.yaml.example ./graphs.yaml
```

`webui.yaml` (system settings):

| Field | Default | Meaning |
|---|---|---|
| `agent.host` | `localhost` | Host of the YAMA agent to visualize |
| `agent.port` | `8080` | The agent's `api.listen` port |
| `agent.timeout` | `5s` | Per-request timeout for calls to the agent |
| `ui.listen` | `:8081` | Dashboard listen address |
| `refresh.interval` | `10s` | Automatic panel refresh interval |

`graphs.yaml` defines the panels — one per graph, in file order (at most
two per row):

```yaml
graphs:
  - name: "Active sessions"
    metric: pg_active_sessions
    description: "count(*) from pg_stat_activity"
  - name: "Database activity"
    metric: [db_stats.commits, db_stats.reads]
    description: "several series in one panel"
```

`name` is the panel title. `metric` accepts one name or a list of names
from the agent, including multi-metric sub-series. Each graph occupies one
panel and `description` is optional. A graph with `family` displays one
dynamic family.

`column_chart` is optional and defaults to `false`. Named metrics use line
charts by default, and dynamic families use stacked areas. Set
`column_chart: true` on a panel to show named metrics as side-by-side
columns or dynamic categories as stacked columns. Older preview configs
can still use `chart: stacked_bar` or `chart: stacked_area` on family panels.
An explicit `column_chart` takes precedence.

### 2. Run

```
./bin/yama-web --config ./webui.yaml --graphs ./graphs.yaml
```

Then open `http://localhost:8081`.

### Behavior

- Each panel starts with the **last hour** of its metrics. Hover over the plot
  to inspect the nearest sample's local date, time and visible readings. The
  tooltip groups readings recorded at that timestamp in legend order. Axis labels
  and hover times use your browser's timezone, including daylight saving
  transitions. Each viewer sees their own local times after every refresh.
  With JavaScript disabled, the axis shows UTC. The crosshair
  and tooltip follow the pointer and stay visible during automatic refresh.
  A single-series legend shows the minimum, maximum and current value.
  Multi-series legends show each metric's current value in its configured color.
- An empty panel identifies the window that has no readings.
- If the agent becomes unreachable, a visible banner appears and panels
  switch to an error state; when the agent comes back, everything recovers
  automatically — no frontend restart needed. The frontend also starts
  fine while the agent is down.
- The page uses a light warm theme; all assets (including the vendored
  htmx) are embedded in the binary and served by the frontend itself — no
  CDN, no external requests, no Node/npm toolchain.

### Source context and shared links

The dashboard and standalone chart headers show **Web UI** (the hostname
reported by the frontend process), **Agent** (its configured API endpoint),
and **Metrics source** (the PostgreSQL host, port, and database that own
the readings). In a container, the Web UI hostname can be the container
name. Configure the web client with the agent endpoint that serves
discovery and metric requests directly.

The source ID depends on the effective values of `postgres.host`,
`postgres.port`, and `postgres.database`. Returning to the same tuple
resumes its attributed history. A different tuple has its own history.
Changing the physical cluster behind the same configured address keeps
the same ID.

A live dashboard follows a detected change on refresh and displays a
source-change notice. Use **Refresh now** to check with polling off.
Reloading or opening a source-bound link verifies the requested source.
If the agent has moved to a different source, choose **Use current
source** to reopen the view for that target.

### Upgrade and rollback

Stop the existing processes and back up the inactive Badger directory.
Start the upgraded `yama` on the existing directory, then start the upgraded
`yama-web` and reload open dashboard tabs. The existing config files still
apply. The upgraded agent writes attributed samples alongside legacy
records. Previously collected rows without source information remain
preserved outside current-source charts, so the visible history can
initially be shorter.

The new dashboard requires the upgraded agent to verify readings. For
rollback to the prior pair of binaries, use a separate copy of the
pre-upgrade backup and keep the upgraded data directory for recovery.
Restore the previous YAML files or remove the dynamic metric and graph
definitions before starting the prior binaries.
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
stays applied until you select **Apply**. A successful Apply refreshes inheriting
panels and keeps their series selections and all panel overrides. Automatic
and manual refreshes reuse the fixed bounds. Choose a dashboard preset to
resume a rolling range and hide the calendar. Choose **Custom period** again
to reopen the calendar with its draft still filled in. Choosing the already
applied preset closes the calendar without refreshing the charts. Auto-refresh
stays Off after Apply or a preset change until you choose a cadence. **Refresh
now** is available while paused.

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
| `?range=3h` | All panels show the last three hours. |
| `?range=3h&p.Active%20Sessions.range=15m` | Active Sessions shows fifteen minutes and other panels inherit three hours. |
| `?from=2026-10-20T18:00:00Z&to=2026-10-20T21:00:00Z` | Polls repeatedly fetch the same fixed period. |

Use either `range` or a complete, increasing RFC3339 `from` and `to` pair.
Prefix any of these keys with `p.<graph name>.` for one panel. URL-encode
graph names and timestamp offsets. Invalid or conflicting panel selections
inherit the dashboard range; an invalid dashboard range defaults to one hour.
At twelve hours and above, ticks include the local date. For dense series,
each chart draws up to 1,000 representative samples per series. The visible
curve retains bucket extrema and the first and last readings; the legend
and vertical scale use all in-range samples.

### Open a chart in its own tab

Select the new-tab icon beside the range controls in a panel header to open
that chart in its own tab. When **Reset** is visible, the icon sits immediately
to its right. You can also copy the link to share the chart with its applied
range, visible series, compact Y-axis setting, auto-refresh cadence and zoom
Reset destination.
Rolling ranges advance with each refresh, and fixed periods keep their exact
timestamps.

The plot uses the available viewport space while keeping axis labels the same
size. The legend stays visible on ordinary desktop screens, and shorter views
can scroll when the controls and plot need more room. The chart tab has its own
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

Chart summaries display full decimal values. Each visible series also shows
its arithmetic **mean** over all readings in the panel's selected period,
using its override or the inherited dashboard range. The mean uses the full
data before rendering reduction and displays two decimal places.

On a multi-series panel, click a legend chip to isolate that metric.
Ctrl+click (Cmd+click on macOS) adds or removes a series. Clicking
the sole visible series, or removing the last selected series restores
the complete graph. Dimmed chips remain available for selection.

The server fetches only selected metrics and fits the scale and summaries
to them. Each metric retains its configured color. Selection is shared by
repeated URL fields such as `p.Database.series=db_stats.commits` and
`p.Database.series=db_stats.reads`. Invalid names or duplicate selections
show all series. Selection survives polling, zoom, reset and browser history.

### Drag to zoom

Drag horizontally inside a chart with the mouse to inspect a smaller period.
The selected panel fits its scale and summaries to the original readings
inside both selected bounds. When the latest successful response contains
every original reading for every visible series across that period, zoom
redraws immediately using those samples and keeps the last successful fetch
time. A covered period without readings shows “No data”. Each series can
carry up to 1,000 original samples. If a visible series exceeded that budget,
its coverage is incomplete, or the coverage information is missing or invalid,
the panel fetches the selected period. Other panels keep their selections.

Use **Reset** to fetch fresh data for the panel's range before zooming.
A restored rolling range ends at the new request time. Choose a preset
to return to a rolling range. Zoom and Reset update browser history and can
be shared by URL. Nested zooms keep the original reset destination in
`p.<graph name>.zoomBack`. Automatic and manual refresh retain zoomed bounds.
Drags shorter than eight pixels or ending outside the plot are cancelled.
Press Escape to cancel a selection. This interaction uses a desktop mouse.

### Refresh cadence

Choose Off, 5s, 10s, 30s, 1m or 5m, or enter a custom whole minute/hour
interval such as `15m` or `2h` (one minute through 24 hours).
`?refresh=30s` shares the cadence; without a valid parameter the
`webui.yaml` refresh interval is used. Cadence changes replace the current
history entry. Off pauses both chart and connectivity polling.

**Refresh now** fetches all selected windows once, including while paused.
Relative ranges advance to the current time; fixed ranges retain their
bounds. The last-updated time uses your browser timezone and remains visible while paused. Failed updates retain the last successful time.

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

The chart renderer assigns palette colors by position in the graph's
configured metric list. The matching legend chip receives `--series-color`.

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

- The scheduler wakes exactly when the earliest metric is next due (a timer
  set to `last collection + effective interval`), so each metric is
  collected at approximately its own cadence. A **shorter** per-metric
  interval (e.g. 1s inside a 5s global) is collected every ~1s while global
  metrics stay on the 5s cadence.
- A **longer** per-metric interval (e.g. 30s inside a 5s global) collects
  only when due — every 30s — with no redundant work.
- If a metric's previous collection is still running when it comes due
  again, that cycle is skipped (no queue pile-up) and it resumes on its
  next due cycle.

## Adding Metrics

Edit `metrics.yaml` — no code changes required:

```yaml
metrics:
  - name: pg_active_sessions
    query: "SELECT count(*) FROM pg_stat_activity WHERE state = 'active'"
    type: gauge
    interval: 5s
```

Restart YAMA to apply changes.

### Metric types

Each metric declares one of four types via the `type` field.

| Type | Meaning | Typical use |
|---|---|---|
| `gauge` | A point-in-time value that can go up or down | session counts, table sizes, replication lag |
| `counter` | A cumulative, monotonically increasing value | `pg_stat_*` totals such as transactions or tuples read |
| `multi` | One query producing several named series | several `pg_stat_*` values from a single scan |
| `dynamic` | One query producing a snapshot of category and value rows | sampled session counts grouped by wait category |

Notes:

- A `gauge` or `counter` query MUST return exactly **one row with one
  numeric column** — that value is stored as the data point (raw, for both
  types; rate/delta computation over counters is not performed by the
  agent).
- Every point of one collection cycle shares the cycle timestamp (see
  [How collection is scheduled](#how-collection-is-scheduled)), regardless
  of metric type.

### Multi metrics

A `multi` metric runs **one query per collection** that returns exactly one
row with one or more numeric columns; each column becomes its own stored
series named `<metric>.<column>`, typed per the `columns` map:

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
- Configured names must not collide: a declared metric named
  `db_stats.commits` alongside the multi metric above is rejected at
  startup.

### Dynamic metric families

To display sampled PostgreSQL wait activity, add the `wait_activity` metric
from [the metrics example](configs/metrics.yaml.example) to `metrics.yaml`
and enable the matching [graph example](configs/graphs.yaml.example) in
`graphs.yaml`. Upgrade both binaries before using these entries.

Set `type: dynamic`, `value_type: gauge` or `counter`, and the exact
`key_column` and `value_column` aliases. The query returns those two columns
in either order. Each result accepts up to 256 distinct text keys of up to
256 UTF-8 bytes, each paired with a finite numeric value. Invalid rows fail
the whole collection. The query uses the existing metric schedule and
timeout. Its complete results are stored in the current PostgreSQL source's
history.

A stack shows the categories reported at one sample time, with the largest
reading at the bottom. When counts change, the categories can change position
at the next sample and keep their colors. A successful empty
snapshot leaves a gap. A measured zero has an inspectable mark. The legend
shows **No observation** for categories absent at the latest snapshot. The
chart uses non-negative readings of one base type per range. The API retains signed values and the
recorded type of every snapshot. Narrow the range when the chart reports a
type change or that its required snapshot detail exceeds the plot budget.

Click a legend category to isolate it. Ctrl or Cmd click toggles visibility.
The category selection stays in the URL through refresh, zoom, and a separately
opened chart. The `CPU` label in the example comes from the configured SQL
classification of sampled sessions.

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
directory and run the chart tab, zoom, calendar and compact axis checks
against the built dashboard.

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
node --test internal/web/server/testdata/dynamic_history.cjs
```

Set `YAMA_WEB_BINARY` to use a different built executable, `PLAYWRIGHT_MODULE`
to use Playwright from another location, or `CHROME_PATH` to use an installed
Chrome or Chromium executable. The checks run the built dashboard against a
temporary loopback agent fixture. The dashboard itself runs from the Go
binary with embedded assets.

### After cloning to a new computer

The repo tracks the tooling configuration (`.opencode/`, `openspec/`),
but not the installed dependencies (`node_modules`, Go module cache).

1. **Go toolchain** — install Go (see `go.mod` for the required version),
   then download modules:

   ```
   go mod download
   ```

2. **OpenSpec / Superpowers tooling** (only needed for spec-driven
   development with OpenCode) — the plugin is pinned in
   `.opencode/package.json`; restore it with:

   ```
   npm install --prefix .opencode
   ```

   or run `opencode plugin add superpowers` once. The
   `superpowers-bridge` OpenSpec schema lives in
   `openspec/schemas/superpowers-bridge/` and needs no extra setup.

3. **OpenSpec CLI** (optional) — install the `openspec` CLI if you plan
   to create/validate changes (`openspec schema validate` etc.).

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
configs/               Example configuration files
```
