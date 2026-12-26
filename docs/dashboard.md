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
`yama-web 0.1.0-dev (commit: a076fec, dirty, api: v1)`.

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
against its agent's metrics with `yama --check-template` (0.31.0+).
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

With `yama-web` **0.36.0+**, add this top-level section to `webui.yaml`.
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

To roll back, remove the entire `https` section before downgrading, restore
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
and choose **DOWN first**. This replaces the status filters in 0.13.0.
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
In `yama-web` 0.37.0+, the first icon after **Last updated** is the
**Export HTML** download arrow. Select it to
[save the agent dashboard for offline use](charts.md#share-an-offline-report).
In 0.38.0+, the editor opens in **Single period** mode. Choose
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

With both binaries at 0.15.0 or later, [Housekeeping](self-monitoring.md#check-housekeeping)
shows the last check, cleanup and error in the live overview. Expand the
category for duration, reclaimed space, segment counts and history depth.
Compare the dashed size limit and cleanup target with **Badger Disk Usage**.

Both binaries need 0.14.0 or later for the
[self-monitoring page](self-monitoring.md). Upgrade either first.
Older dashboards ignore the new response header. No changes to
`graphs.yaml` or `webui.yaml` are needed.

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
To use these controls, install `yama-web` 0.32.0 or later, restart it and
reload the page. Keep the existing agent and configuration. To revert
the display, restart with the previous `yama-web` binary and reload.

Click or tap a category, or focus it and press **Enter** or **Space**.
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

Starting with product version `0.1.0`, use `yama-web --version` for the
dashboard and [`yama --version`](agent.md#check-the-agent-version) for agents.
For older agents, use the HTTP API checks below. Builds from the same
sources share a product version. The separately reported `api: v1` describes
the HTTP generation. Mixed product versions can run together when each agent
provides the routes and response fields the dashboard uses. For this dashboard,
verify source discovery at `GET /api/v1/source` and the metric history routes
on every configured agent. Upgrade an agent first if it lacks a required
capability. See the [HTTP API guide](api.md).

For [records panels](graphs.md#records-panels), use both programs at
0.28.0 or later. Remove these panels from shared and override files
before downgrading and [remove their group outputs](metrics.md#record-vacuum-progress)
before reverting the agent.

For basic [grouped queries](metrics.md#grouped-queries), only the collecting
agent needs 0.11.0 or later. The current template and sandbox also use
[version and role selection](metrics.md#select-sql-by-version-and-role),
which requires agent 0.18.0+. When adopting the [new sandbox names](metrics.md#keep-or-rename-existing-series),
update the shared graph file and each relevant agent override. Keep the
previous files for rollback and restart `yama-web` after any graph changes.

### Migrate network ports

**0.8.0 changes the defaults.** With mixed versions, an omitted port
can send the dashboard to the wrong agent or leave it unreachable.

1. Before upgrading, set each `api.listen` and the dashboard's `ui.listen`
   to their current addresses. The former defaults were `:8080` and `:8081`.
   Keep existing bind hosts, including `127.0.0.1` for loopback.
2. In `webui.yaml`, pin each `agents.<id>.port` or the legacy `agent.port`
   to its API port. If both sections were absent, add
   `agent: {host: localhost, port: 8080}` to keep the former destination.
3. Upgrade and restart one process at a time. After each restart, check
   [a recent metric](api.md#read-a-series) at the configured port and
   verify each [directory entry](#find-an-agent) shows the expected
   endpoint, source and **UP** status.

To adopt the [new ports](../README.md#network-ports), change each listener
and its clients together. Update firewall rules, proxy targets, API clients
and dashboard links. With a blank or omitted `ui.name`, changing the UI
port also changes the [log identity and marker path](logging.md#find-the-dashboard-log).
Update log collection, restart affected processes and repeat the checks.

For rollback, restore the previous listener addresses, client settings,
access rules, proxies and log collection before reverting the binaries.
Restart and repeat the checks. HTTP v1 and stored data are unchanged.

### Panel placement and tables in 0.7.0

Existing graph files keep their categories. To show a chart above them,
upgrade `yama-web` to 0.7.0 or later and set [`category: false`](graphs.md#panel-placement).
Placement alone requires no agent upgrade. For [metric tables](graphs.md#metric-tables),
use `yama` 0.6.0 or later for snapshots and 0.7.0 or later for paged history.
Restart `yama-web` after editing the graph files and reload open tabs.

Before restoring a dashboard older than 0.7.0, check the shared graph file
and all per-agent overrides. Remove table entries, explicit `format: chart`
fields and Boolean `category: false` settings. Omit `category` to move a
chart back to **Default**. No storage migration is needed.

### Dashboard logging in 0.3.0

Existing dashboard settings continue to work with INFO text on stderr.
Update filters for the structured `event`, `instance` and `agent_id` fields.
To switch to [managed logs](logging.md#dashboard-logging), stop the dashboard,
remove shell redirection into its log files, set `log.output` to `file` or
`both` and set `log.dir`. Keep historical files outside the new mask. Restart
and check `ready` at INFO. For rollback, remove `ui.name` and `log`, then
restore the previous binary and redirection. This feature requires no
agent upgrade or data migration.

### Earlier dashboard changes

Legacy `agent.host`, `agent.port` and `agent.timeout` settings continue
to work under the ID `default`. In 0.8.0 the legacy port defaults to
19260. Omitting both sections selects `localhost:19260` under that ID.
Use one format at a time.
To add agents, replace `agent` with `agents` and give each entry an ID.
Keep `default` for the original agent to preserve its scoped links.

The bare `/` now opens the directory. Old dashboard links with parameters
and old `/chart` links open the only configured agent or ask you to select
one, keeping their original parameters. Reload open tabs after upgrading.
To roll back the frontend, restore a legacy configuration and remove
`refresh.agent_healthcheck_interval`. This change requires no storage
migration or agent update for agents that already support source discovery.

For graph categories alone, restart the upgraded `yama-web` and reload
open tabs. Graphs without a category appear under **Default**. You can add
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
