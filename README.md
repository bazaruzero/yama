<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="logo/yama-github-on-dark.svg">
    <img src="logo/yama-github-on-light.svg" width="256" alt="YAMA — Yet Another Monitoring Agent">
  </picture>
</h1>

**YAMA** collects PostgreSQL metrics on a schedule. The `yama` agent runs
your SQL queries, stores the results locally and serves them through a
read-only HTTP API. The optional `yama-web` dashboard shows charts and
metric tables from one or more agents.

**[Full documentation](docs/README.md)** · [Add a metric and graph](docs/metrics.md#show-active-sessions) · [HTTP API](docs/api.md)

With **`yama-web` 0.37.0+**, select the **Export HTML** download arrow
on an agent dashboard to [share an offline report](docs/charts.md#share-an-offline-report).
With **0.38.0+**, keep **Single period** or choose **Compare periods**
to [compare two runs](docs/charts.md#compare-two-runs) from the same agent.
Select **Export**. The recipient can zoom across charts and inspect table
history without access to either service. The file includes the PostgreSQL
host, port and database, closed categories and hidden series.

With **`yama-web` 0.36.0+**, [serve HTTPS directly](docs/dashboard.md#serve-https-directly)
on the dashboard port. Add the `https` section in [webui.yaml](configs/webui.yaml.example)
with a PEM server chain and private key. Restart and verify the URL with
a trusted CA. Omit the section to keep HTTP. The agent API still uses HTTP.

Try the [Workload dashboard](docs/metrics.md#postgresql-monitoring-template)
in the [HTTPS sandbox](docs/development.md#sandbox-https) on PostgreSQL 12+. Compare total transaction
rates with rates by database, then inspect wait types and individual
events from the same activity sample.

With **`yama-web` and the `yama` checker 0.35.0+**, compare checkpoint
write and sync times or stack temporary file writes by database using
[automatic units](docs/graphs.md#automatic-units-for-comparisons-and-stacks).
Enable the optional examples in [configs/](configs). Hiding a large
series can reveal smaller readings in a finer unit.

With **0.34.0+**, try [automatic duration units](docs/graphs.md#duration-units)
on **Checkpoint Write Time**. Enable the optional counter and graph in
[configs/](configs). Zoom into a quiet interval to see time per second
in a smaller unit without changing the stored milliseconds.

With **0.33.0+**, try the [optional graphs](configs/graphs.yaml.example)
to compare database sizes and temporary writes. Both charts use
[automatic IEC units](docs/graphs.md#byte-units-and-precision). Isolate a
smaller database or zoom past a spike to see the scale change. Choose
`auto_si` for decimal units. [Keep old MB histories separate](docs/metrics.md#migrate-byte-histories)
when updating an existing installation.

With **agent 0.31.0+**, [check monitoring files](docs/agent.md#check-monitoring-files)
before restarting either program. Run `./bin/yama --check-template` beside
your three YAML files to check metric and graph declarations offline.
Use `--check-fixture` with a disposable PostgreSQL target to test the SQL.

With **agent 0.30.0+**, [require PostgreSQL extensions](docs/metrics.md#require-postgresql-extensions)
before running a query. The optional `pg_stat_statements` group checks
the selected database every five minutes. With **`yama-web` 0.30.0+**,
its [chart](docs/graphs.md#family-status) distinguishes a missing extension
from a successful empty result.

With **agent 0.29.0+**, [reuse one SQL file across databases](docs/metrics.md#choose-a-database-for-a-job)
on the same PostgreSQL server. Give each job distinct series names.
All jobs share one connection limit. [Back up the closed store](docs/agent.md#upgrade-and-rollback)
before enabling an alternate database. Older agents cannot open the upgraded directory.

**Linux upgrade to 0.19.0.** At startup, `yama` removes a nonempty
`postgres.password` from the configuration after saving and verifying an
encrypted copy in the agent directory. Import requires write
access to the settings file and its directory, even when PostgreSQL is
offline. [Prepare permissions and a rollback copy](docs/agent.md#upgrade-and-rollback)
before changing binaries.

**New in agent 0.18.0.** [Select SQL by PostgreSQL version and role](docs/metrics.md#select-sql-by-version-and-role)
to share a metrics file between primary and replica. The agent checks
the role when restricted queries are due, including after a switchover.
The current metrics template and sandbox require agent 0.18.0 or later.

**New in 0.16.0.** Compare PostgreSQL activity with [Linux host metrics](docs/os-metrics.md)
over the same period. The **OS** panels show the machine
running `yama`, which can be separate from PostgreSQL. Collection is off
by default. [Back up the closed store](docs/os-metrics.md#upgrade-and-rollback)
before enabling it on an existing agent.

**New in agent 0.11.0.** [Collect related metrics in one query](docs/metrics.md#grouped-queries)
to compare wait totals and individual events from the same PostgreSQL rows.
The [sandbox example](docs/metrics.md#sandbox-activity-query) uses PostgreSQL 12+
and [renames several series](docs/metrics.md#keep-or-rename-existing-series).

**Breaking change in 0.8.0.** The default agent API port changes from
8080 to 19260 and the dashboard from 8081 to 19269. Before upgrading,
[pin the current ports or update listeners and clients together](docs/dashboard.md#migrate-network-ports).

**Upgrading to 0.5.0?** Move `postgres.application_name` to
`postgres.session_params.application_name` before restarting. The old key
stops startup with exit 78. [Check migration and restart rules](docs/agent.md#upgrade-and-rollback)
to avoid repeating a rejected login or setting.

## Quick Start

You need Go 1.27.1, Make, gzip, Bash, curl and a PostgreSQL role that can connect
to your database and run `SELECT 1`. Open two terminals at the root of a fresh
checkout. The example needs write access to `./data` and `./logs`.

### 1. Build and start the agent in terminal 1

```bash
make build
./bin/yama --version
./bin/yama-web --version
cp configs/config.yaml.example ./config.yaml
cp configs/metrics.yaml.example ./metrics.yaml
```

Both version commands run offline and print the product version, build
revision and HTTP API generation. See the [agent version guide](docs/agent.md#check-the-agent-version)
and [dashboard upgrade guide](docs/dashboard.md#upgrade-and-rollback).

In `config.yaml`, set `postgres.host` and `postgres.user`. Check the port
(`5432`), database (`postgres`) and SSL mode (`prefer`). Both example servers
listen on all interfaces. For local access only, change `api.listen` from
`:19260` to `"127.0.0.1:19260"`.

The example names connections `yama monitoring`, disables parallel query
and starts transactions read-only. Review [PostgreSQL session parameters](docs/agent.md#postgresql-session-parameters)
before using your own queries. Omit `session_params` to inherit session
defaults except for the application name.

For this temporary foreground run, leave `postgres.password` commented out.
Press Enter for an empty password. For unattended use, see
[local password storage](docs/agent.md#local-postgresql-passwords).

```bash
(
  IFS= read -rs -p 'PostgreSQL password: ' PG_PASSWORD
  echo
  PG_PASSWORD="$PG_PASSWORD" ./bin/yama
)
```

### 2. Check collection in terminal 2

```bash
curl -fsS http://127.0.0.1:19260/api/v1/metrics/select_1/data
```

The example runs `SELECT 1` every 10 seconds. Look for a recent timestamp
and `"value":1` in the JSON array. If you get `[]`, wait 10 seconds and retry.
If the first connection fails temporarily, the API can serve old samples
while the agent [waits for PostgreSQL](docs/postgres-connections.md).
If samples stay empty or stale, [find the current log](docs/logging.md#find-the-current-log)
and [check for failures and skips](docs/logging.md#investigate-a-missing-sample).
The example writes numbered files in `./logs`. Omit `log.output` to use stderr.
Check terminal 1 for early startup or log file errors.

Try the optional
[server role and version metrics](docs/metrics.md#record-server-role-and-version)
to save only changes. Read the [latest value](docs/api.md#read-the-latest-value)
with `/latest`, add `?to=<end>` for a historical cutoff, or list
[stored text samples](docs/api.md#read-text-history) with `/data?type=text`.

### 3. Optional dashboard in terminal 2

```bash
cp configs/webui.yaml.example ./webui.yaml
cp configs/graphs.yaml.example ./graphs.yaml
```

In `webui.yaml`, set `ui.listen` to `"127.0.0.1:19269"` and `agents.local.host`
to `"127.0.0.1"`. Keep `agents.local.port` at `19260`.

```bash
./bin/yama-web
```

Open [the dashboard](http://127.0.0.1:19269), expand **Default** and select
**local**. Expand **Activity** to see **Connectivity** plot `select_1`.
Select the colored `select_1` key below the plot to see its
[current value and range statistics](docs/charts.md#series-visibility).
Select the **Refresh** arrows to load the latest readings. They stay
highlighted until the [manual refresh](docs/charts.md#refresh-cadence) finishes.

With `yama-web` 0.32.0+, open [chart details](docs/charts.md#open-chart-details)
beside the title on the dashboard or in a standalone tab. The circled
**i** shows context such as the ranking rule. An amber triangle flags
incomplete or unavailable data. A red cross marks a failed poll. Open
the same button to check the report time and any omissions.

On Linux, [enable CPU sampling](docs/os-metrics.md#enable-one-group) to
try **OS → CPU Utilization** and **Load Average**. The other
OS panels explain which data is unavailable until you enable more groups.

With both programs at 0.28.0 or later and PostgreSQL 12+, enable
[VACUUM progress snapshots](docs/metrics.md#record-vacuum-progress) and the
[Vacuum Progress panel](docs/graphs.md#records-panels). Open **Activity**
to see each visible worker's phase and heap block counts. Select
**vacuum_progress** to [inspect earlier snapshots](docs/charts.md#inspect-operation-snapshots)
after a worker finishes.

With `yama-web` 0.27.0+, [rank a family over the selected period](docs/graphs.md#rank-a-family).
Enable the [table estimates](docs/metrics.md#track-tables-indexes-and-queries)
example with PostgreSQL 12+ and `yama` 0.26.0+. **Table Live Rows** follows
the five retained tables with the highest estimated live row counts.
Zoom in to rank the tables again for that interval.

With `yama` and `yama-web` 0.26.0 or later, [bound large families in SQL](docs/metrics.md#bound-large-families).
For 257 eligible databases, the example keeps the first 256 by OID,
counts one omission and records transactions across all 257. Open
**Transaction Rate by Database** to check the [peak omissions per snapshot](docs/charts.md#read-family-omissions)
in the selected period.

With `yama` and `yama-web` 0.25.0 or later, [pair a family with a status metric](docs/metrics.md#family-availability).
The **Checksum Failures** example distinguishes zero failures from disabled
checksums. **Database Size** keeps readable databases visible and flags
partial access. Both charts show the [last reported status](docs/charts.md#read-family-status)
through the selected end, even for an empty period.

With `yama-web` 0.24.0 or later, [plot rollback and cache hit percentages](docs/graphs.md#derived-values),
use fixed decimal MB and MB/s or compare a gauge with its value
two hours earlier. The optional examples use stored observations. Open a
panel to load its inputs and inspect the result in the chart's units.

With `yama-web` 0.23.0 or later, [compare database XID ages with recorded settings](docs/graphs.md#sampled-thresholds).
Use `thresholds: [{metric: autovacuum_freeze_max_age}]` to draw the freeze
limit as it changed. Each database keeps its own line and legend entry.
The dashboard uses scalar history from agent 0.7.0 or later.

With `yama-web` 0.22.0 or later, [track databases through renames](docs/graphs.md#database-identity-and-totals)
using `identity_keys: true`. Set `sum_members: true` to total valid
per-database changes. If one database resets, the tooltip marks the
remaining count as partial. Use `aggregate_only: true` to flag the limits
of a stored counter total.

With `yama-web` 0.21.0 or later, [plot Deadlocks as event counts](docs/graphs.md#event-counts)
using `delta: true`. A rise of one in five seconds gives one event.
Hover to see the observed interval or the sum and coverage in a dense view.

With `yama-web` 0.20.0 or later, [plot transaction rates by database](docs/graphs.md#rates-by-database)
from an agent serving dynamic snapshots. On the `transactions_by_database`
family chart, set `rate: true` and `reset_family: database_stats_reset`.
A reported reset leaves a gap for that database even if its counter rose.
The dashboard reads stored history, so adding the chart needs no extra
PostgreSQL poll.

With `yama-web` 0.13.0, press **/** in [Agents](docs/dashboard.md#find-an-agent)
to find a database. Sort by **Agent status** to see failed checks first
within each group. The history icon beside a muted address shows when
the directory last verified that source.

With `yama-web` 0.12.0 or later, add `unit: "%"` to a [graph definition](docs/graphs.md#graph-fields)
to label the Y axis on a percentage chart.

With `yama-web` 0.10.0 or later, use `chart: stacked_area` to compare
[commit and rollback rates](docs/graphs.md#counter-rates) in one stack.
For [dynamic waits](docs/graphs.md#dynamic-families), set
`stack_order: [CPU, IO]` to keep CPU and IO at the bottom or
[group events by wait type](docs/graphs.md#inherit-group-colors) to
inherit colors and order from another chart. Areas use
[adaptive smoothing](docs/graphs.md#area-smoothing) by default. Hover to
compare a reading with the plotted value in parentheses. On a family
area, `smoothing_missing: zero` shares one window across changing keys.
A dash before the estimate means the key had no reading. Set
`smoothing_px: 0` to turn smoothing off. See
[how to read the bands](docs/charts.md#read-stacked-areas) and
[upgrade an existing dashboard](docs/graphs.md#upgrade-stacked-areas).

With `yama-web` 0.9.0 or later, [drag across a chart](docs/charts.md#drag-to-zoom)
to inspect the same period on all charts and tables. Open another category
to compare its readings. Select **Reset** in the header or on any chart
to restore the previous periods. In 0.11.1 or later, start inside the plot
and release past either edge to select through the first or last instant shown.

With `yama-web` 0.7.0 or later, add the optional
[Server State table](docs/graphs.md#metric-tables) to see the role and
version at the end of a period. Agent 0.6.0 supports the table. With
agent 0.7.0 or later, select **Role** or its history icon to
[inspect the readings in between](docs/charts.md#inspect-metric-history).

The example dashboard writes its own numbered `yama-web-*.log` files in
`./logs`. [Find the active file](docs/logging.md#find-the-dashboard-log)
and check `ready` or errors for `agent_id=local`. Check terminal 2 for early
startup and log file errors. Omit `log` in `webui.yaml` for INFO on stderr.

From **Agents**, choose **View** under **Self monitor** to check the
agent's CPU, memory, collection failures and storage growth. Open
[Housekeeping](docs/self-monitoring.md#check-housekeeping) to see when
cleanup last ran, how much space it freed and how far history reaches.
The agent records self history by default. Review
[access, retention and how to disable sampling](docs/self-monitoring.md)
before exposing either service.

The agent template sets `storage.compression_method` to `zstd-1` for new
tables. Omitting the setting selects Snappy.
Compare [disk allocation, write latency and read costs](docs/storage-compression.md)
before changing methods.

**Upgrading to 0.15.0 starts fresh history.** YAMA now creates
`yama-{agent.name}` under the shared `storage.data_dir` parent. The old
flat files stay on disk. Global [housekeeping](docs/agent.md#storage-and-housekeeping)
defaults to 30 days and a 1 GB allocated-space target per agent, checked
every five minutes and on rotation. Remove the old self retention keys
before startup. See [upgrade and rollback](docs/agent.md#upgrade-and-rollback).

**Stop** each process with **Ctrl+C** in its terminal.

## Network ports

| TCP port | Service | Listen setting |
| --- | --- | --- |
| 19260 | First agent API (default) | `api.listen` in `config.yaml` |
| 19261–19268 | Additional agent APIs on the same host (suggested) | Set a distinct `api.listen` for each agent |
| 19269 | Dashboard (HTTP by default, HTTPS with `https`) | `ui.listen` in `webui.yaml` |

You can set either listener to an available port outside this range.
Match each API port in `agents.<id>.port` or the legacy `agent.port`
in `webui.yaml`. Browsers connect to the dashboard. PostgreSQL keeps
its own `postgres.port` (default 5432). If a listener cannot bind,
startup fails without trying another port.

## License

Copyright © 2026 YAMA contributors.

YAMA is licensed under the GNU Affero General Public License version 3 only
(`AGPL-3.0-only`). See the [full license text](LICENSE) and
[third-party notices](THIRD_PARTY_NOTICES.md).

If you distribute a YAMA binary, make its Corresponding Source available to
recipients as required by section 6. If you modify YAMA and your version
supports remote network interaction, it must prominently offer all remote
users access to its Corresponding Source through a network server at no
charge under section 13.
