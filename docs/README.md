# YAMA documentation

Follow the [Quick Start](../README.md#quick-start) to collect your first
PostgreSQL sample and check it with curl.

## Collect and query metrics

- [Run the agent](agent.md) — configure the [PostgreSQL connection](agent.md#agent-settings),
  [protect or rotate a Linux password](agent.md#local-postgresql-passwords),
  [install a systemd service](agent.md#run-as-a-systemd-service),
  [schedule queries](agent.md#how-collection-is-scheduled) and
  [preserve history](agent.md#keep-history-across-restarts).
- [Check monitoring files](agent.md#check-monitoring-files) — validate one
  agent's metrics and graphs offline, test SQL on a read-only fixture and
  restore a working set after a failed rollout.
- [Handle PostgreSQL outages](postgres-connections.md) — check [retry timing](postgres-connections.md#retry-timing),
  [diagnose a rejected login](postgres-connections.md#when-the-agent-stops) and
  [upgrade or roll back](agent.md#upgrade-and-rollback).
- [Read agent logs](logging.md) — [investigate missing samples](logging.md#investigate-a-missing-sample),
  [interpret statistics](logging.md#read-a-report) and [manage archives](logging.md#manage-archives).
- [Define metrics](metrics.md) — [add an active sessions query and panel](metrics.md#show-active-sessions),
  [load SQL files](metrics.md#queries-in-sql-files), [choose a result shape](metrics.md#metric-types)
  or [record changes to server role and version](metrics.md#record-server-role-and-version).
- [Select SQL by PostgreSQL version and role](metrics.md#select-sql-by-version-and-role) —
  share a metrics file across hosts and [diagnose missing readings after a switchover](logging.md#check-version-and-role-selection).
- [Require PostgreSQL extensions](metrics.md#require-postgresql-extensions) —
  schedule a statement inventory and [diagnose a missing extension](logging.md#check-extension-requirements).
- [Choose a database for a job](metrics.md#choose-a-database-for-a-job) —
  reuse [one SQL file](../configs/sql/pg_stat_user_tables.sql) for two databases,
  share the connection limit and [keep histories separate](agent.md#keep-history-across-restarts).
- [Collect related metrics in one query](metrics.md#grouped-queries) — [compare wait totals and events](metrics.md#compare-wait-totals-and-events),
  [inspect the sandbox activity query](metrics.md#sandbox-activity-query) or
  [preserve existing history](metrics.md#keep-or-rename-existing-series).
- [Bound large families](metrics.md#bound-large-families) — preserve full totals,
  count excluded members and [check omissions in a chart](charts.md#read-family-omissions).
- [Record VACUUM progress](metrics.md#record-vacuum-progress) — keep typed fields together,
  [configure a records panel](graphs.md#records-panels) and
  [inspect completed work](charts.md#inspect-operation-snapshots).
- [Record family availability](metrics.md#family-availability) — distinguish disabled checksums,
  partial size coverage and failed polls with [dated chart details](charts.md#read-family-status).
- [Use the HTTP API](api.md) — [read a time range](api.md#read-a-series),
  [read a value as of a cutoff](api.md#read-the-latest-value),
  [inspect text history](api.md#read-text-history),
  [page through stored readings](api.md#page-through-metric-history),
  [verify the PostgreSQL source](api.md#verify-the-source) or
  [fetch dynamic snapshots](api.md#read-a-dynamic-family).

## Display and investigate readings

- [Monitor the Linux host](os-metrics.md) — [enable one group](os-metrics.md#enable-one-group),
  [select interfaces and devices](os-metrics.md#select-interfaces-and-devices),
  [configure OS panels](graphs.md#os-panels) and
  [read OS history](api.md#read-linux-host-metrics).
- [Monitor the agent](self-monitoring.md) — inspect collector health,
  [diagnose missing IOPS](self-monitoring.md#diagnose-missing-iops) and
  [query self history](api.md#read-agent-health-and-history).
- [Run the dashboard](dashboard.md) — [serve HTTPS directly](dashboard.md#serve-https-directly),
  [connect multiple agents](dashboard.md#configure-multiple-agents)
  and [check their status](dashboard.md#find-an-agent).
- [Read dashboard logs](logging.md#dashboard-logging) — [locate the current file](logging.md#find-the-dashboard-log)
  and [diagnose a failed request](logging.md#diagnose-an-agent-request).
- [Configure graphs](graphs.md) — [map series to panels](graphs.md#graph-fields),
  [add a role and version table](graphs.md#metric-tables),
  [set thresholds](graphs.md#thresholds), [plot counter rates](graphs.md#counter-rates),
  [choose IEC or SI byte units](graphs.md#byte-units-and-precision),
  [display checkpoint durations](graphs.md#duration-units),
  [compare and stack series in one unit](graphs.md#automatic-units-for-comparisons-and-stacks),
  [derive percentages and signed changes](graphs.md#derived-values)
  and [rank tables over a period](graphs.md#rank-a-family).
- [Explore charts](charts.md) — [read title details](charts.md#open-chart-details),
  [share an offline report](charts.md#share-an-offline-report),
  [change the time range](charts.md#chart-time-ranges),
  [show hidden series](charts.md#series-visibility) and [check refresh timing](charts.md#refresh-cadence).
- [Inspect metric history](charts.md#inspect-metric-history) — check the role at
  each end of an incident and look for changes in between.

## Configuration examples

For PostgreSQL 12+ and YAMA 0.36.0+, [run the Workload dashboard](metrics.md#postgresql-monitoring-template)
in the [HTTPS sandbox](development.md#sandbox-https). Two SQL files supply
four graphs covering transaction rates and wait events.

For the Quick Start, copy each example below to the repository root without the `.example` suffix.
Restart the listed process after editing its files.

| Template | Purpose | Process |
| --- | --- | --- |
| [config.yaml.example](../configs/config.yaml.example) | PostgreSQL, optional Linux metrics, collection, logging, storage and API | `yama` |
| [metrics.yaml.example](../configs/metrics.yaml.example) | SQL queries, version ranges, roles, databases and extensions | `yama` 0.18.0+, 0.26.0+ for bounded families, 0.28.0+ for records, 0.29.0+ for database selection, 0.30.0+ for extensions |
| [webui.yaml.example](../configs/webui.yaml.example) | Agent directory, web server and dashboard logging | `yama-web` |
| [graphs.yaml.example](../configs/graphs.yaml.example) | Categories and panels | `yama-web` 0.26.0+ for omission counts, 0.27.0+ for ranked charts, 0.30.0+ for the missing extension label, 0.32.0+ for chart details beside the title, 0.33.0+ for automatic byte units, 0.34.0+ for automatic durations, 0.35.0+ for automatic comparisons and stacks |

## Contribute

The [development guide](development.md) covers [checkout and OpenSpec setup](development.md#after-cloning-to-a-new-computer),
[builds and tests](development.md#build-and-test), [browser checks](development.md#dashboard-browser-checks)
and the [project structure](development.md#project-structure).
