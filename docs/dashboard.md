# Running the web dashboard

[Documentation](README.md)

[Version](#check-the-dashboard-version) · [HTTPS](#serve-https-directly) · [Multiple agents](#configure-multiple-agents) · [Health checks](#find-an-agent) ·
[Logs](logging.md#dashboard-logging) · [Bookmarks](#source-context-and-shared-links) · [Upgrades](#upgrade-and-rollback)

One `yama-web` process serves a directory of YAMA agents and a dashboard for
each one. Use agents with the source-aware API. The web server must be able
to reach each agent's read-only HTTP API. Browsers contact only the web
server. Anyone who can view this frontend can see its configured addresses
and open each dashboard. Choose agents that share the same audience.

## Check the dashboard version

Run `./bin/yama-web --version` from any directory using the path to the
installed binary. The command exits before loading settings or contacting
agents. For example, a review build prints
`yama-web 1.0.1-dev (commit: a076fec, dirty, api: v1)`.

`-dev` and `dirty` indicate recorded local changes. The commit identifies
the base revision and reads `unknown` if revision metadata is unavailable.
Normal startup logs this identity at INFO after loading `webui.yaml` and
opening the selected destination. Startup failures include identity even
at ERROR. Check stderr if configuration or logging could not start.

## Configure the frontend

```sh
cp configs/webui.yaml.example ./webui.yaml
cp configs/graphs.yaml.example ./graphs.yaml
```

Copy [webui.yaml.example](../configs/webui.yaml.example) and
[graphs.yaml.example](../configs/graphs.yaml.example) only for a new setup.
An omitted or empty `ui.listen` serves all interfaces on `:19269`, as
in the example. For local use set `ui.listen` to `"127.0.0.1:19269"`
and `agents.local.host` to `"127.0.0.1"` for a [local agent](agent.md)
listening there on port 19260.

Before restarting, [check each graph file](agent.md#check-monitoring-files)
against its agent's metrics with `yama --check-template`.
Dashboard startup still loads graphs independently of the agent.

## Run with the local agent

```sh
./bin/yama-web --config ./webui.yaml --graphs ./graphs.yaml
```

Then open `http://127.0.0.1:19269`. The directory starts with every group
collapsed, even when only one agent is configured. Open a group and
select an agent to view its dashboard. The YAMA logo highlights on
hover and keyboard focus. Activate it on any page to return to the list.

With the shipped examples open **Default** in the directory, select
**local**, then expand **Activity** on the dashboard to see **Connectivity**.
It plots `select_1`. See [chart controls](charts.md) for ranges and refresh.

The example uses managed files in `./logs`. Look for `ready` in the
[dashboard log](logging.md#find-the-dashboard-log) to verify the listening
address and configured agent count. Healthy refreshes stay quiet at INFO.
To trace discovery, series and family reads, restart with
`YAMA_WEB_LOG_LEVEL=debug`.

## Serve HTTPS directly

Add this top-level section to `webui.yaml`.
It switches the existing `ui.listen` socket to HTTPS only, with TLS 1.2
or later. There is no separate HTTP listener or redirect. Omit the entire
section to keep HTTP, including behind a proxy that terminates TLS.

```yaml
https:
  server_cert: tls/server.crt
  server_key: tls/server.key
  ca_cert: tls/ca.crt
```

- Put the current server certificate first in `server_cert`, followed by
  any intermediate certificates in PEM order toward the root. Request a
  certificate for server authentication with the exact DNS names or IP
  addresses clients use in its subject alternative names (SANs).
- Supply the matching unencrypted PEM private key in `server_key`. Limit
  read access to the service account. Keep the CA signing key off the server.
- Optionally set `ca_cert` to a PEM file of trusted CA certificates to
  check the chain for server use at startup. Without it, the server still
  checks the pair and leaf validity. Clients verify trust and names independently.

Both server paths are required. Each supplied path must be a nonblank
string, absolute or relative to the directory containing `webui.yaml`.
Keep the files separate from logs. Restart `yama-web` after changing
settings or replacing any certificate or key. Check for
[`ready` with `scheme=https`](logging.md#dashboard-logging).

For a private issuer, distribute only the public CA certificate through a
trusted channel to the intended clients. Add it to the trust store used
by the browser. Test from a client with the actual hostname and port.

```sh
curl --fail --cacert ./ca.crt https://monitor.example.com:19269/
```

If the issuer is already trusted, omit `--cacert`. For verification
failures check the URL against the SANs, client trust, intermediate chain,
clock and validity dates. See the [sandbox walkthrough](development.md#sandbox-https)
for a local issuer. HTTPS protects browser traffic to the dashboard.
It adds no login or client certificate requirement. Restrict access to
the dashboard and keep the server-to-agent HTTP connections on a trusted network.

To return to HTTP, remove the entire `https` section, restore
the previous proxy or restricted HTTP listener, and restart. Update links,
health checks and proxy targets together when switching schemes.

## Configure multiple agents

For example, to monitor a primary and a replica with the same dashboard and
a test system with its own graphs, adapt this `webui.yaml`. Create
`graphs/crm.yaml` relative to the directory containing `webui.yaml` or remove the
override to share [graphs.yaml](graphs.md) across all three agents.

```yaml
agents:
  billing-primary:
    host: db01.example.com
    description: Invoice primary
    environment: Production
    group: Billing
  billing-replica:
    host: db02.example.com
    port: 19260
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
  listen: ":19269"
refresh:
  interval: 5s
  agent_healthcheck_interval: 30s
```

Each key under `agents` is a unique, case-sensitive ID used in bookmarks.
Use ASCII letters, digits, periods, underscores and hyphens. The names
`.` and `..` are reserved. Keep the same ID when an endpoint moves and
give an unrelated system its own ID. Configure at least one named entry.

Match each port to the agent's `api.listen`. For more agents on the same
host, use 19261–19268 or any other available [TCP ports](../README.md#network-ports).
Each omitted port defaults to 19260, even when another entry uses it.

| Field | Default | Meaning |
|---|---|---|
| `agents.<id>.host` | Required | YAMA agent hostname or IP as seen by yama-web, without scheme or port |
| `agents.<id>.port` | `19260` | Agent API port, from 1 to 65535 |
| `agents.<id>.timeout` | `5s` | Deadline for each request to this agent |
| `agents.<id>.description` | Empty | Plain text shown with the ID |
| `agents.<id>.environment` | Empty | Free-form label for filtering |
| `agents.<id>.group` | `Default` | Group heading in the directory |
| `agents.<id>.graphs` | `--graphs` | Complete replacement graph file for this agent |
| `ui.listen` | `:19269` | Dashboard listen address |
| `https` | Omitted | [HTTPS server certificate, key and optional CA](#serve-https-directly) |
| `ui.name` | Hostname and configured listen port | Optional log identity for the dashboard process |
| `log` | INFO text on stderr | [Dashboard levels, files and rotation](logging.md#dashboard-logging) |
| `refresh.interval` | `5s` | Automatic panel refresh interval |
| `refresh.agent_healthcheck_interval` | `30s` | Automatic checks while the directory is visible |
| `export.max_size` | `1GB` | Final report size and separate temporary allowance for one chart |
| `export.timeout` | `30m` | Time to prepare an offline report |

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

## Plan offline export capacity

**Export HTML** can cover any interval in the retained history. Duration
alone does not predict file size. The number of samples, changing labels,
host metrics and record snapshots all matter. Start with the defaults
and test a representative download on a workstation like the recipient's.

Add this optional top-level section to `webui.yaml` to set limits for
every agent. Omit either key to keep its default.

```yaml
export:
  max_size: 1GB
  timeout: 30m
```

- `max_size` accepts a positive whole number followed by `B`, `KB`,
  `MB` or `GB` in decimal units. For example, `750MB` allows
  750,000,000 bytes. The limit counts the final HTML, including its
  embedded reader, base64 data and both comparison periods. One chart's
  temporary compressed inputs must separately fit this same allowance
  before filtering. This can matter when few of many members qualify.
- `timeout` accepts a positive duration or integer seconds. For example,
  `900` allows 15 minutes for preparation. Each upstream call still uses
  the agent's timeout. Allow enough time and response size at any reverse
  proxy. Preserve the `Yama-Report-Bytes` response header so the browser
  can verify the decoded file size. The dashboard sends no attachment
  headers until preparation finishes. A blocked write during delivery
  has a one-minute deadline.
- The dashboard rejects unknown, repeated, null, invalid or overflowing
  fields at startup. Check the reported file and field, fix the YAML
  and restart `yama-web`.

Each staging buffer holds up to 8 MiB of compressed data before spilling
to a private file in the service's OS temporary directory. The dashboard
unlinks it on opening or requests automatic deletion on close on Windows.
It closes the handle after delivery, cancellation, failure or shutdown.
Compression provides no encryption. Give the service a private, writable
temporary directory, for example via `TMPDIR` on Linux. If the directory
is on a memory-backed filesystem, its contents also consume RAM.

Allow space for the report and one chart being filtered per active export.
With two concurrent exports, a conservative disk allowance is four times
`max_size` plus filesystem overhead. The server also needs memory for the
reader assets, index, individual responses, distinct identities and active
lookback samples. Check disk and memory before raising either setting.

Existing configurations need no change. Rebuild with `make build`, deploy
the new `yama-web` and [try an offline report](charts.md#share-an-offline-report).
Keep the agent and its storage in place. For rollback, remove the optional
`export` section before restarting the previous dashboard binary. Saved
files include their own reader and continue to work independently.

## Find an agent

On **Agents**, each group starts closed. The number in parentheses counts
matching agents. Select the heading or focus it and press **Enter** or
**Space** to open the group. The chevrons beside **Refresh** switch
between **Expand all** and **Collapse all**.

Press **/** to search. Every term must match somewhere in the agent ID,
description, environment, group, API endpoint or PostgreSQL address.
Search ignores case. Combine it with **Environment** and **Group** to
narrow the list. Matching groups open automatically. **Clear search**
keeps those two selections. **Clear filters** clears both selections and
the search. Removing the last filter restores the groups you had open.

Select a column heading to sort within each group. Only the active
column has an arrow. Select it again to reverse the order. Choose
**Agent status** to put failed checks first. On phones use **Sort agents**
and choose **DOWN first**.
Checks preserve your sort order and which groups you opened or closed.

Compare **Agent endpoint** (the API host and port) with **Metrics source**
(the reported PostgreSQL host, port and database). Select the agent ID
or its row to open the dashboard, even during a check or outage.

The list appears before the checks finish. The frontend checks each
configured agent's `GET /api/v1/source` endpoint on entry, when you select
**Refresh** and periodically while the page is visible. It reads no metric
history for this check. The interval is set in `webui.yaml`. Each tab
requests up to six checks at a time. The frontend runs at most twelve
directory checks across all viewers. An agent's `timeout` covers waiting
for a server slot as well as connecting and reading the response. A check
that exceeds the deadline reports **DOWN**. Slow agents can make a full
pass take longer than the interval. Results appear as they arrive.

When you select **Refresh**, the arrows stay highlighted and rotate until
the last agent check finishes, even if some agents are **DOWN**. With
reduced motion the arrows stay still. Initial and scheduled checks
leave the icon at rest.

**Last check** appears below **Web UI**. It shows a dash until the first
pass finishes, then the local time of the last completed pass. It stays
unchanged while a new check is in progress. The next interval starts
when that pass finishes.

| Agent status | Meaning |
|---|---|
| Dashed gray circle (Checking) | The first check is pending. |
| Green circled check (UP) | The API returned a valid configured PostgreSQL source. This does not confirm database connectivity or fresh measurements. |
| Red circled cross (DOWN) | The check timed out, failed or returned an invalid source. You can still open the dashboard. |

To confirm collection, [check a recent timestamp](api.md#read-a-series)
even when the directory reports **UP**. For **DOWN**, check
[request diagnostics](logging.md#diagnose-an-agent-request) for this
`agent_id`. A deadline reached in the local queue can show **DOWN**
without contacting the agent or logging a connection failure.

After a failed check, a muted address shows the last source the directory
verified. Hover over the history icon beside it, focus it with **Tab** or
tap it to see the local verification date and time. Press **Escape** or
tap outside to dismiss it. The frontend keeps the last verified source
in memory. After a restart the address reads **Unavailable** until the
first success. Dashboards verify the source again before showing metrics.

The directory, dashboard, standalone charts and tables share the same
[YAMA logo](../logo/README.md). The browser tab shows just the chart
symbol. Both images are built into `yama-web`. Select the logo or
**Agents** to return to the directory and choose another agent.

The dashboard header shows the agent ID and verified database address
beside the controls. The clock sets **Dashboard range** and the repeat
arrows set **Auto-refresh**. Select **Custom** in the clock menu to edit
a [fixed period](charts.md#chart-time-ranges) and pause polling. Select
**Custom** in the repeat menu to set a [refresh interval](charts.md#refresh-cadence).
**Last updated** shows the oldest successful refresh among visible panels.
The first icon after **Last updated** is the
**Export HTML** download arrow. Select it to
[save the agent dashboard for offline use](charts.md#share-an-offline-report).
The editor opens in **Single period** mode. Choose
**Compare periods** to [compare two runs](charts.md#compare-two-runs)
from the same agent in one file. The live dashboard stays on its current range.
The file includes the PostgreSQL address and database, hidden series and
table history. If the dashboard has categories, the double chevron between
the arrow and **Refresh** opens or closes them all.

## Inspect agent health

In **Agents**, use the **Self monitor** column. The existing source
check determines the icon hint. **View** opens
`/agents/{id}/self-monitoring`. **Disabled** means the agent opted out,
**Unsupported** indicates missing support and **Unavailable** indicates
a failed check. Only **View** is a link. The agent ID still opens the
ordinary dashboard in every state. The first five columns support sorting.

Check the live overview and expand **Current failures** even with all
nine categories closed. Changing the history window leaves this summary
live. Open a category to load its charts. The 34 built-in charts use
the usual [range, refresh, legend and zoom controls](charts.md) and
standalone views. Check launch markers for local start time and build,
and shaded intervals for PostgreSQL outages. Select **Database metrics**
to return to the configured graphs.

In **Storage**, open [Badger Logical Size by Source](self-monitoring.md#compare-sources)
to compare the agent's own history with each PostgreSQL target that still
has data in the directory. Select **Self-monitoring** in the legend to
inspect it alone. Use **Badger Disk Usage** for disk capacity planning.

[Housekeeping](self-monitoring.md#check-housekeeping)
shows the last check, cleanup and error in the live overview. Expand the
category for duration, reclaimed space, segment counts and history depth.
Compare the dashed size limit and cleanup target with **Badger Disk Usage**.

The [self-monitoring page](self-monitoring.md) needs an agent serving self
history and status. No changes to `graphs.yaml` or `webui.yaml` are needed.

## Open categories and inspect readings

The dashboard starts with all categories closed. [Ungrouped panels](graphs.md#panel-placement)
(`category: false`) appear above them and load as soon as the dashboard
verifies the metrics source, even with **Auto-refresh** set to **Off**.
Tables span the full width. Read **Value** beside each metric and check
**Last updated** on the right for the stored reading time. Open the circled
**i** beside the table title to see the **As of** cutoff and any description.
Select a metric name or its history icon to
[inspect stored readings](charts.md#inspect-metric-history).

For chart descriptions, ranking rules, status and omissions, open the
[symbol beside the chart title](charts.md#open-chart-details). An amber
triangle marks a warning and a red cross marks a reported poll failure.

Click or tap a category, or focus it and press **Enter** or **Space**.
An [empty category](graphs.md#panel-placement) shows “No graphs configured.”
and makes no history requests.
**Show All** opens the remaining groups. Once all are open, **Hide All**
closes them. Ungrouped panels stay visible. With no categories, the
dashboard omits this button. Toggling categories leaves the URL and
browser history unchanged.
Reload, Back and Forward restore the URL settings with categories closed.

Grouped panels first load when you open their category, even with polling
off. Closing it keeps completed results, legend choices, zoom and
series settings in that document. Reopening with the same selection and
source shows the cached readings and their original update time, even for
a rolling range. Use **Refresh** for current readings or wait for the next
scheduled update. A changed dashboard range takes effect on reopening
for graphs that inherit it. Graphs with an unchanged override normally keep
their results. An interrupted first load can retry on reopening.

[Drag across a chart](charts.md#drag-to-zoom) to compare all panels over the
same interval, including panels with their own ranges. The dashboard updates
ungrouped panels and open categories immediately. Other categories use the
selected interval when opened. **Reset** in the header or on any chart
restores the previous dashboard and panel ranges.

Without JavaScript, expand the category if needed and use the new-tab icon
in the panel header. Each standalone chart loads immediately and shows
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
- The colored keys below a plot identify the selected series. A count
  such as **+3** means three more names are hidden. Select anywhere in
  this row to [see all series and statistics](charts.md#series-visibility).
  Select it again to close the legend.
- In a two-column layout, neighboring panels with closed legends stay
  aligned even while one is loading, empty or showing an error. Opening
  a legend makes only its own panel taller. Both plots stay in place.
- An empty plot shows a message over the grid and keeps the time axis
  for the selected period. Open the legend to see configured metric names
  and colors. A dash marks an unavailable reading or statistic. A recorded
  zero counts as a measured value. A dynamic family with no known series
  has no legend control.
- If the agent becomes unreachable, the next refresh shows a banner
  and visible panels can report unavailable data. Refresh after the agent
  returns or wait for a scheduled update. The frontend can also start
  while the agent is down.
- The page uses a light warm theme. All assets (including the vendored
  htmx) are embedded in the binary and served by the frontend itself.
  No CDN or Node/npm runtime is required.

## Source context and shared links

Bookmark `/agents/billing-primary/` to go directly to that dashboard.
Individual charts use `/agents/billing-primary/chart?panel=...`. The
agent ID travels with every chart and refresh, so separate tabs can show
different agents even when they both report `localhost:5432/postgres`
and therefore have the same source ID.

On a standalone chart or table, select **Dashboard** to open the same
agent in that tab. The link keeps the verified source, applied dashboard
range, refresh interval and the panel's own range, series and display
settings. A zoom stays local to that panel, including its **Reset**
destination. Other panels use the dashboard range. The original tab
keeps its own settings.

The inline address shows the verified PostgreSQL **Metrics source** as
`host:port/database` or **Unavailable** before verification. Select the
information button after the address to open **Connection details**. You can
copy the full agent ID, **Agent** API host and port, **Metrics source**,
**Web UI** process hostname and bound TCP port, and the last update time
with its date and timezone. Select the button again, click or tap outside,
or press **Escape** to close the details.

For example, an HTTPS proxy on port `443` can forward to `yama-web` on port
`19269`, and **Web UI** will show `web-01:19269` when the process runs on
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

## Upgrade and rollback

YAMA 1.0.1 includes both programs. Check `yama-web --version` and
[`yama --version`](agent.md#check-the-agent-version) separately. The API
generation `api: v1` alone does not guarantee support for every panel.
Verify source discovery at `GET /api/v1/source` and the metric history routes
on every configured agent. Upgrade an agent first if it lacks a required
capability. See the [HTTP API guide](api.md).

For [records panels](graphs.md#records-panels), the agent must collect
records and the dashboard must render them. Check both shared and override
files. For [tables](graphs.md#metric-tables), check latest reads for
snapshots and paged history for the drawer. The agent handles
[grouping](metrics.md#grouped-queries) and [version and role selection](metrics.md#select-sql-by-version-and-role).
When changing [series names](metrics.md#keep-or-rename-existing-series),
update the shared graph file and each relevant agent override. Keep the
previous files for rollback and restart `yama-web` after any graph changes.

### Migrate network ports

Use explicit addresses to avoid connecting to the wrong agent.

1. Before upgrading, set each `api.listen` and the dashboard's `ui.listen`
   to their current addresses.
   Keep existing bind hosts, including `127.0.0.1` for loopback.
2. In `webui.yaml`, pin each `agents.<id>.port` or the single-agent `agent.port`
   to its API port. If both sections were absent, add
   `agent: {host: localhost, port: 19260}` for a local agent on the default port.
3. Upgrade and restart one process at a time. After each restart, check
   [a recent metric](api.md#read-a-series) at the configured port and
   verify each [directory entry](#find-an-agent) shows the expected
   endpoint, source and **UP** status.

To change [ports](../README.md#network-ports), update each listener
and its clients together. Update firewall rules, proxy targets, API clients
and dashboard links. With a blank or omitted `ui.name`, changing the UI
port also changes the [log identity and marker path](logging.md#find-the-dashboard-log).
Update log collection, restart affected processes and repeat the checks.

For rollback, restore the previous listener addresses, client settings,
access rules, proxies and log collection before reverting the binaries.
Restart and repeat the checks. HTTP v1 and stored data are unchanged.

### Change panel placement

Set [`category: false`](graphs.md#panel-placement) to show a panel above
the categories. Remove the field for **Default** or restore a category name.
Restart `yama-web` and reload open tabs. No agent changes are needed.

### Change dashboard logging

Existing dashboard settings continue to work with INFO text on stderr.
Update filters for the structured `event`, `instance` and `agent_id` fields.
To switch to [managed logs](logging.md#dashboard-logging), stop the dashboard,
remove shell redirection into its log files, set `log.output` to `file` or
`both` and set `log.dir`. Keep historical files outside the new mask. Restart
and check `ready` at INFO. To revert, stop the dashboard and restore the
previous settings and redirection before restarting.

### Switch between one agent and several

Single-agent `agent.host`, `agent.port` and `agent.timeout` settings use
the ID `default`. Omitting both sections selects `localhost:19260` under that ID.
Use one format at a time.
To add agents, replace `agent` with `agents` and give each entry an ID.
Keep `default` for the original agent to preserve its scoped links.

The bare `/` opens the directory. Unscoped dashboard and `/chart` links
open the only configured agent or ask you to select one, keeping their
parameters. Reload open tabs after changing the directory.

To roll back, restore the matching dashboard binary, settings and graph
files, including overrides. Restart and verify the source and sample times
for each agent. Samples without source information cannot be verified.
If reverting an agent too, restore its [matching closed store](agent.md#upgrade-and-rollback).
