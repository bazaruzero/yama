<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="logo/yama-github-on-dark.svg">
    <img src="logo/yama-github-on-light.svg" width="256" alt="YAMA — Yet Another Monitoring Agent">
  </picture>
</h1>

**YAMA 1.0.1** collects PostgreSQL metrics on a schedule. The `yama` agent runs
your SQL queries, stores the results locally and serves them through a
read-only HTTP API. The optional `yama-web` dashboard shows charts and
metric tables from one or more agents.

**[Full documentation](docs/README.md)** · [Add a metric and graph](docs/metrics.md#show-active-sessions) · [HTTP API](docs/api.md)

## Quick Start

You need Go 1.27.1, Make, gzip, Bash, curl and a PostgreSQL role that can connect
to your database and run `SELECT 1`. Open two terminals at the root of a fresh
checkout or source archive. The example needs write access to `./data` and `./logs`.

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
Select the `select_1` key below the plot to see [statistics](docs/charts.md#series-visibility).
For startup errors, check terminal 2 and the [dashboard log](docs/logging.md#find-the-dashboard-log).
Stop each process with **Ctrl+C** in its terminal.

## Sandbox dashboard

On PostgreSQL 12+, try the [monitoring template](docs/metrics.md#postgresql-monitoring-template)
in the [HTTPS sandbox](docs/development.md#sandbox-https). Two SQL jobs feed
14 graphs. Open **Workload** to compare transaction rates and inspect wait
events. Open **Activity** to check connection usage, find long-running
transactions and see how long sessions stay in each state. The two
connection rate graphs require PostgreSQL 14+.

The sandbox uses its own [settings](sandbox/configs) and [SQL](sandbox/sql).
The settings include a public example password. Start the agent with a
[private copy](docs/metrics.md#postgresql-monitoring-template) because Linux
can rewrite the YAML when importing the password.

## Next steps

- [Check templates offline](docs/agent.md#check-monitoring-files) before enabling
  optional [examples](configs), including [Linux metrics](docs/os-metrics.md).
- [Protect access](docs/dashboard.md#serve-https-directly) before sharing the
  dashboard. Add `https` to `webui.yaml` with `server_cert` (PEM chain) and
  `server_key` (private key). Optionally set `ca_cert` for startup verification.
  Restart and verify the URL with a trusted CA. HTTPS covers browser traffic
  only. Keep the agent API private and review
  [what offline reports contain](docs/charts.md#share-an-offline-report).
- [Export an incident](docs/charts.md#share-an-offline-report) over any
  retained interval as a single interactive HTML file. Zoom in on original
  readings or compare two runs offline.
  [Plan disk space and adjust download limits](docs/dashboard.md#plan-offline-export-capacity)
  for large reports.
- [Check agent health](docs/self-monitoring.md) and
  [back up history](docs/agent.md#upgrade-and-rollback) before changing storage.

## Network ports

| TCP port | Service | Listen setting |
| --- | --- | --- |
| 19260 | First agent API (default) | `api.listen` in `config.yaml` |
| 19261–19268 | Additional agent APIs on the same host (suggested) | Set a distinct `api.listen` for each agent |
| 19269 | Dashboard (HTTP by default, HTTPS with `https`) | `ui.listen` in `webui.yaml` |

You can set either listener to an available port outside this range.
Match each API port in `agents.<id>.port` or the single-agent `agent.port`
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
