# Configuring dashboard graphs

[Documentation](README.md)

[Fields](#graph-fields) · [OS panels](#os-panels) · [Placement](#panel-placement) · [Tables](#metric-tables) · [Records](#records-panels) ·
[Colors](#colors-and-transparency) · [Thresholds](#thresholds) ·
[Smoothing](#area-smoothing) · [Rates](#counter-rates) · [Event counts](#event-counts) · [Sparse history](#plot-sparse-history) ·
[Database identity and totals](#database-identity-and-totals) · [Derived values](#derived-values) ·
[Families](#dynamic-families) · [Ranking](#rank-a-family) · [Group colors](#inherit-group-colors) · [Upgrade](#upgrade-stacked-areas)

Edit the file selected by [yama-web](dashboard.md#configure-multiple-agents)
and restart `yama-web`. Invalid graph definitions stop startup. For a
worked example, [enable the query and panel together](metrics.md#show-active-sessions).
In an existing file add items under the current `graphs` key. The examples
below are separate configurations.

`graphs.yaml` defines one panel per entry. Charts fit two per row on wide
screens and one on narrow screens. Tables span a full row.
The [graph example](../configs/graphs.yaml.example) includes
optional panels for the metrics in [metrics.yaml.example](../configs/metrics.yaml.example).
That metrics file requires agent 0.18.0+ for [version and role selection](metrics.md#select-sql-by-version-and-role).
Use `graphs: []` for a dashboard with no panels.

[Check the graph file](agent.md#check-monitoring-files) with
`yama --check-template` (agent 0.31.0+) against the corresponding metrics.
Use enabled outputs and multi children such as `wait_event_types.CPU`.
Group job names and multi parents have no series. Tables take scalar
numbers or text. Records panels require records. Rates, deltas and both
ratio inputs require counters. Signed changes require gauges. Match
sampled thresholds to scalar gauges, resets to gauge families and
status and omission names to the same family's declarations.
The loader checks ratio units, byte and duration conversions and time bases. Verify
literal unit labels against the SQL yourself. OS panels use their own
catalog even when local collection is off.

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
      - name: wait_event_types.CPU
        color_hex: "#3EA31C"
      - "wait_event_types.IO"
      - name: wait_event_types.Lock
        color_hex: "#F72107"
  - name: "Wait Activity"
    category: Waits
    family: wait_activity
    chart: line
    transparency: 50
```

## Graph fields

Charts use the fields below. [Tables](#metric-tables) use only `name`,
`format`, `source`, `category`, `description` and `metric`. The chart and unit
rules below describe SQL panels. [OS panels](#os-panels)
use a fixed set of names, units and chart types.

| Field | Rule |
| --- | --- |
| `name` | Required panel title, unique across the file |
| `format` | `chart` (default), `table` or [`records`](#records-panels) (0.28.0+) |
| `source` | Omit for PostgreSQL. Use `os` for the Linux agent host (0.16.0+). |
| `category` | Optional category name or Boolean `false` for an [ungrouped panel](#panel-placement). Omit for `Default`. |
| `description` | Optional help text. Hover over or activate the [symbol beside the chart title](charts.md#open-chart-details) to read it. Tables also show the **As of** cutoff there, even without a description. |
| `metric` | One exact series name or a nonempty ordered list of distinct series. Records panels take one name only. |
| `family` | One dynamic metric name in place of `metric` on a chart |
| `rank` | Optional [selection by maximum or mean](#rank-a-family) on a PostgreSQL family chart in 0.27.0+ |
| `status_metric` | Optional [text history for a PostgreSQL family](#family-status) in 0.25.0+ |
| `omitted_metric` | Optional [gauge counting members excluded by SQL selection](#family-omissions) on a PostgreSQL family chart in 0.26.0+ |
| `unit` | Optional caption beside the Y axis. [Derived values](#derived-values) can supply a calculated unit. On other charts omit the field or use a blank string to leave the axis unlabeled. |
| `rate` | Optional YAML Boolean, defaults to `false`. Set `true` for named counters or a [dynamic counter family](#rates-by-database) to show each series' increase per second |
| `delta` | Optional YAML Boolean, defaults to `false`. Use `true` for [event counts](#event-counts) on PostgreSQL charts (0.21.0+). Only one of `rate` and `delta` can be enabled. |
| `reset_family` | Optional nonblank name of a different dynamic gauge family. Use on PostgreSQL `family` charts with `rate: true` (0.20.0+), `delta: true` (0.21.0+) or `ratio` (0.24.0+). |
| `identity_keys` | Boolean, default `false`. Match [structured PostgreSQL family keys](#database-identity-and-totals) by ID and generation (0.22.0+). |
| `sum_members` | Boolean, default `false`. Total valid member changes for a PostgreSQL family with `rate` or `delta` enabled (0.22.0+), or combine matched inputs before dividing for a `ratio` (0.24.0+). |
| `ratio` | [Percentage](#counter-percentages) of aligned counter increases (0.24.0+) |
| `change` | [Signed gauge difference](#signed-gauge-changes) with required lookback and optional tolerance and time basis (0.24.0+) |
| `convert` | [Display bytes](#byte-units-and-precision) in fixed decimal MB or GB (0.24.0+) or automatic IEC or SI units (0.33.0+). Use [automatic duration units](#duration-units) for numeric times (0.34.0+). |
| `precision` | Display 0 through 6 decimal places on a [derived chart](#derived-values). Use a YAML integer (0.24.0+). |
| `aggregate_only` | Boolean, default `false`. Explain that named PostgreSQL counter totals may hide individual resets and membership changes. Requires `rate` or `delta` (0.22.0+). |
| `color_hex` | Optional `"#RRGGBB"` for a named series |
| `transparency` | Optional graph-level YAML integer from `0` through `100` |
| `thresholds` | Optional [fixed levels](#thresholds) or [sampled settings](#sampled-thresholds) in Y-axis units, or input units per result period for automatic byte and duration charts |
| `column_chart` | YAML boolean, defaults to `false` |
| `chart` | Named series accept `stacked_area`. Families accept `line`, `stacked_area` and `stacked_bar`. See [chart types](#series-names-and-chart-types). |
| `stack_order` | Optional priorities for a [family area](#dynamic-families). List exact keys, or group names when using `stack_groups`. |
| `stack_groups` | Optional mapping for a family area to [inherit order and colors](#inherit-group-colors) from a named chart |
| `smoothing_px` | Optional nonnegative integer for [stacked areas](#area-smoothing). Defaults to `11` CSS pixels. Use `0` to disable. |
| `smoothing_missing` | For family areas only. Choose `break` (default) or `zero` for [missing members](#smooth-a-changing-family). |

Upgrade `yama-web` to 0.12.0 or later before adding `unit` to a chart. Reload the
configuration by restarting `yama-web`. Remove the field before downgrading
to an older version. The agent needs no changes.

## OS panels

Use `yama-web` 0.16.0 or later. The [graph template](../configs/graphs.yaml.example)
places **OS** first among categories, with Host Information followed by
14 charts. Find Connectivity under **Activity**. Copy the OS entries under
your existing `graphs` key or start with this pair for [CPU sampling](os-metrics.md#enable-one-group).

```yaml
graphs:
  - name: CPU Utilization
    category: OS
    source: os
    metric: [cpu.total, cpu.user, cpu.nice, cpu.system, cpu.iowait, cpu.irq, cpu.softirq, cpu.steal]
    description: "Total includes all seven non-idle shares even when you hide individual lines."
  - name: Load Average
    category: OS
    source: os
    metric: [load.avg1, load.avg5, load.avg15, load.cpu_count]
    description: "Select CPU Count in the legend to compare runnable and waiting tasks with logical processors."
```

Restart `yama-web`. Each OS panel reads the [host catalog](os-metrics.md#read-the-panels)
directly from the selected agent. Leave `metrics.yaml` alone. The same
names remain available for SQL panels when `source` is omitted.

- Use `format: table` with `host.*` fields and optional `display_name`
  labels. All rows share one cutoff. Select a row for its change history.
- Use `metric` with one group and unit per chart. Omit `chart` for named
  lines. To stack individual CPU modes, remove `cpu.total` and set
  `chart: stacked_area`. Stacking Total would count those shares twice.
  Other OS charts use lines. CPU Count starts hidden with the load averages.
- Use one `family` such as `network.traffic` or `io.latency` for independent
  lines. `chart: line` is the OS family default. Interface and device
  membership can change without a configuration edit.
- Omit `unit` for automatic units. An explicit unit must match the catalog.
  Enter thresholds in the base unit, such as bytes or milliseconds.
  The chart rescales them along with the data. OS charts reject column
  plots, stacked bars, `rate: true` and `delta: true`. The agent already computes rates.

Panels load when you open the category. Inspect help with the **i** beside
each title. [Zoom and series controls](charts.md) also work in a standalone
chart. A saved link can pin the [agent host](os-metrics.md#identify-the-host)
as well as the database. To remove OS panels from an older deployment,
delete the complete `source: os` entries before downgrading `yama-web`.

## Panel placement

In `yama-web` 0.7.0 or later, set `category: false` on a named chart, a
family chart or a table to keep it above all categories. Ungrouped panels
appear in file order without a category heading. They load as soon as
the dashboard verifies the source and stay visible after **Hide All**.

The YAML Boolean `false` is the only allowed non-string value.
`category: "false"` and `category: no` name ordinary categories.
Boolean `true`, null (including `category:` with no value), numbers,
lists and mappings fail startup.

Omit `category`, use a blank string or set `category: Default` for **Default**.
It appears first among populated categories. Other categories follow their
first appearance in the file. The dashboard trims surrounding whitespace
and preserves case and internal spaces. Each category keeps its panels
in file order. In the first example on this page, **Default** contains Active Sessions and
**Waits** contains Wait Event Types and Wait Activity. Grouping leaves the
series in a dynamic family unchanged.

## Metric tables

Use `yama-web` 0.7.0 or later. Agent 0.6.0 supports the table through
[`/latest`](api.md#read-the-latest-value). For [paged history](api.md#page-through-metric-history),
upgrade the agent to 0.7.0 or later first. No data conversion is needed.

Enable [server_role and server_version](metrics.md#record-server-role-and-version)
in `metrics.yaml`, restart `yama` and wait for the first readings. In your
copy of [graphs.yaml.example](../configs/graphs.yaml.example), uncomment
the **Server State** entry from `- name` through `description`. Keep the
indentation shown here.

```yaml
graphs:
  - name: "Server State"
    category: false
    format: table
    metric:
      - name: server_role
        display_name: Role
      - name: server_version
        display_name: Version
    description: "Select a metric to inspect stored readings for this period."
```

Restart `yama-web` and reload the dashboard. If you enabled **Server State**
in your copy of `graphs.yaml.example`, it appears above **OS**, just
as it does in the [sandbox](../sandbox/graphs.yaml).
Select **Role** or **Version** to
[inspect its history](charts.md#inspect-metric-history).

Use a single name or mix names and objects in a list. Tables accept text,
gauges, raw counters and named multi children such as `database_stats.commits`.
Set `display_name` only beside `name` in a table's metric list, even for
one metric. The dashboard trims surrounding spaces and rejects blank labels.
This table and its history show the label or, by default, the full name.
Lookups and duplicate checks always use the original name.

Omit `family`, `rank`, `chart`, `column_chart`, `stack_order`, `stack_groups`,
`smoothing_px`, `smoothing_missing`, `rate`, `delta`, `reset_family`, `identity_keys`,
`sum_members`, `aggregate_only`, `status_metric`, `omitted_metric`, `transparency`, `thresholds`
and all `color_hex` fields on tables. Even `rate: false` or `thresholds: []`
stops startup. Before [rolling back](dashboard.md#upgrade-and-rollback)
to a dashboard older than 0.7.0, remove table entries and any explicit
`format: chart` and Boolean `category: false` fields on remaining charts.

## Records panels

Use both programs at 0.28.0 or later. Enable the
[VACUUM progress group](metrics.md#record-vacuum-progress) on PostgreSQL
12+ and restart the agent. Then enable **Vacuum Progress** in your copy
of [graphs.yaml.example](../configs/graphs.yaml.example) or try this file.

```yaml
graphs:
  - name: "Vacuum Progress"
    category: Activity
    format: records
    metric: vacuum_progress
    description: "Visible VACUUM workers by PID, phase and heap blocks."
```

Restart `yama-web`, reload the dashboard and open **Activity**.
[Inspect a snapshot](charts.md#inspect-operation-snapshots) to see the
fields in their recorded order. Each panel spans one row. Set `metric`
to the exact PostgreSQL output name as a single string. Omit `source`,
lists, display labels and all chart options, even `rate: false`.
Only `category` and `description` are optional here.

Use a new metric name when converting an ordinary series. A scalar
reading without a valid [records envelope](api.md#read-records-snapshots)
makes the selected snapshot or page unavailable. Before downgrading,
remove records panels from shared and per-agent graph files.

## WAL and Checkpoints

In your copies of the metrics and graphs templates, uncomment each metric
you want to collect and its matching panel below. Restart `yama` and
`yama-web`. The main sandbox enables all three panels.

| Panel | Metric | How to read it |
| --- | --- | --- |
| Last Master WAL Position | `current_wal_lsn` | The table shows the last WAL LSN saved on the master. Check **Last updated** because a role change can leave an earlier reading on screen. |
| Replica WAL Replay Pause Request | `wal_replay_pause_requested` | On a replica, a sample of 1 means a pause was requested and 0 means no pause was requested. The master skips this query. Missing samples leave the request state unknown. |
| Checkpoint Write Time | `checkpoint_write_time_ms` | Time spent writing checkpoints per elapsed second. The optional example uses [automatic units](#duration-units) from 0.34.0. The sandbox keeps ms/s. The counter comes from `pg_stat_bgwriter` on PostgreSQL 12–16 and `pg_stat_checkpointer` on 17+. |

Both WAL queries require PostgreSQL 10 or later. See the [metric definitions](metrics.md#select-sql-by-version-and-role).

## Colors and transparency

For a chart with a scalar `metric`, the optional `color_hex` goes at graph level.
In a metric list, each entry is a plain name or an object with `name` and
optional `color_hex`.
This includes lists with just one entry. The plain form
`metric: [database_stats.commits, database_stats.rollbacks]` uses the default palette.
Quote every color string so YAML parses the leading `#`. Both uppercase
and lowercase hex letters are accepted. A series without an override keeps
its original position in the six-color palette when others are hidden,
missing, or colored.
The same series can have a different color on another graph. Family graphs
assign category colors automatically unless an area
[inherits a group color](#inherit-group-colors). A threshold on either graph type can
set its own `color_hex` within the `thresholds` list.

On family areas, columns and lines, `yama-web` chooses contrasting colors
for new categories based on their visible neighbors across the period.
The plot, legend and tooltip share each color. For each configured agent
and graph, the dashboard keeps the 48,512 most recently used source and
category pairs in memory. This covers a full plot plus 512 more identities.
Refresh, hiding a series, zoom and a temporary absence preserve retained
colors. Eviction or a dashboard restart can change them. A new database
source gets independent assignments. The palette may repeat on busy
graphs. A thin neutral line separates similar colors only where two
positive layers touch in a family area or stacked column.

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
Hover respects an explicit setting. Without one, areas use full opacity,
columns use 70% at rest and 100% during inspection, and line strokes stay
opaque. Stack dividers respect the graph's opacity, including `0`.

## Thresholds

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

Each entry needs exactly one source. Use `value` for a finite number or
[`metric`](#sampled-thresholds) for a sampled gauge on a PostgreSQL chart.
Use the plotted units for both sources, including fixed MB and GB.
For [automatic byte units](#byte-units-and-precision), use bytes or
bytes per result period. For [automatic durations](#duration-units),
use the declared input unit per result period, such as ms/s.
The dashboard scales the reference with the data.
For a percentage-valued metric, `80` means 80%. For a metric reporting
a ratio from 0 to 1, set the same level to `0.8`. The optional `color_hex`
defaults to gray (`"#6B7280"`). Set `line_style` to `dashed` (default) or
`solid`. An omitted or blank `label` displays the value alone.

Hover over a line, focus it with the keyboard, or tap it to read its
level. The plot's vertical scale includes the thresholds whenever it shows
readings, so quiet intervals can still show the distance to a limit. On a
stacked chart, compare the top of the stack with the reference line. The
lines keep their own colors at any `transparency` setting. Omit
`thresholds` or use `thresholds: []` for the ordinary data-only scale.

### Sampled thresholds

In `yama-web` 0.23.0+, a named or family chart can draw a setting from
the same PostgreSQL source. Set `metric` to the exact name of a gauge or
a gauge child such as `settings.freeze`. Tables and OS panels cannot use
sampled thresholds. Startup checks the declaration offline. The dashboard
checks the type when it reads [scalar history](api.md#page-through-metric-history)
from `yama` 0.7.0+. The gauge must already use the [threshold units](#thresholds)
for the result. For instance, an automatic byte rate needs a gauge in B/s.

For **Database XID Age**, enable the optional `pg_database` group in
[metrics.yaml.example](../configs/metrics.yaml.example) and the matching
chart in [graphs.yaml.example](../configs/graphs.yaml.example). These
[bounded examples](#family-omissions) require both programs at 0.26.0+.
The group records database ages
and the instance freeze limit together every minute on PostgreSQL 12+.
On PostgreSQL 14+, also enable `effective_vacuum_failsafe_age` at the same
cadence. This separate gauge takes the higher of `vacuum_failsafe_age`
and 105% of the freeze limit. Earlier versions can still collect the group.

```yaml
graphs:
  - name: Database XID Age
    family: xid_age_by_database
    omitted_metric: age_omitted
    chart: line
    unit: XIDs
    thresholds:
      - {metric: autovacuum_freeze_max_age, label: Freeze, color_hex: "#A15C00", line_style: solid}
      - {metric: effective_vacuum_failsafe_age, label: Failsafe, color_hex: "#8036AD"}
      - {value: 2147483647, label: Theoretical wraparound, color_hex: "#C63D49"}
```

The literal marks a theoretical boundary. PostgreSQL can stop assigning
XIDs earlier. Keep both settings out of the database family. They use no
category slots and contribute nothing to rankings, stacks or statistics.

Enable `changes_only: true` on the settings to keep repeated polls out of
history. Each loaded panel reads at most 32 pages per distinct setting
and 64 pages in total, in configuration order. Each page holds up to 25
records after the start and must fit in 64 KiB. Duplicate references
share a read. Requests share the panel timeout and dashboard history
slots. If a setting is missing, has the wrong type, exceeds a limit or
fails partway through, its line is omitted. Shorten the range or
[check the history logs](logging.md#diagnose-an-agent-request). Verified
database readings and literal levels remain visible. See
[how to read the steps](charts.md#read-sampled-thresholds).

**Migration and rollback.** If an older age query stored settings as
database keys, switch the graph and query to a fresh family name so
old keys stay out of new plots. Keep the old history. Add the freeze gauge
to the existing group and keep the optional failsafe separate. Restart
`yama` and then `yama-web`. Earlier settings are never backfilled.
For rollback, restore the saved graph and query configurations together
and restart both programs. Remove sampled entries before downgrading
`yama-web`. Literal thresholds still work.

## Series names and chart types

Metric names and SQL aliases match exactly. For [grouped queries](metrics.md#grouped-queries),
refer to the output directly. Use `metric: connection_utilization` for a
scalar, `metric: wait_event_types.CPU` for a fixed child and
`family: wait_events` for a dynamic output. Leave the job name
`postgres_activity` out of the graph. Quote the entire name if needed.
The value `wait_event_types."CPU"` contains literal quotes and queries a
different series. The frontend validates
graph structure on startup and can start while the agent is down. It does
not check whether a named series or family exists on the agent at startup.
Enable the matching agent metric and allow it to collect before expecting data.

A named chart with at least two configured series uses the text after the
last dot in legends and readings when every name has a nonempty suffix and
the same nonempty parent. Parents match case-sensitively.
For example, `[transactions.total, transactions.commits]` displays
`total` and `commits`, and `[wait_event_types.CPU, wait_event_types.IO]`
displays `CPU` and `IO`. The full
configured list determines eligibility, including hidden, empty, and
unavailable series. Other named graphs display the configured names. Dynamic
family graphs display their recorded category names by default. Data requests, series
selection, and chart links use the full configured names.

With `chart` omitted, `column_chart` selects the following displays.

| Graph | `column_chart: false` | `column_chart: true` |
| --- | --- | --- |
| Single named series | Line | One column per timestamp |
| Independent or mixed named series | Lines | Adjacent columns on a shared zero baseline |
| Named multi group such as `[wait_event_types.CPU, wait_event_types.IO]` | Lines | One stack per timestamp. The YAML order goes from bottom to top |
| Dynamic `family` | Stacked area | One stack per timestamp. Larger reported values start at the bottom |

Named column groups use the same rule as short labels. In both stacked column
modes, only positive readings paint a shape. A recorded zero stays available in the
tooltip and summaries. An absent reading contributes no segment or tooltip
value. A negative visible value or non-finite total shows a panel message.
Named lines and adjacent columns support signed readings.

For a named area, set `chart: stacked_area` and omit `column_chart`
entirely. Even an explicit `false` conflicts. A single numeric metric or
any ordered list can form an area, including metrics from different
parents. The first listed series starts at the bottom. Omit `chart` for
named lines and use `column_chart: true` for named columns. Explicit
`chart: line` and `chart: stacked_bar` apply only to families.
Like stacked columns, areas require nonnegative visible values and
finite totals. If the panel reports a problem, change the selection or
narrow the time range.

Family graphs default to stacked areas. Set `chart: stacked_bar` for stacked
columns or `chart: line` for independent category lines. An explicit
`column_chart` overrides `chart: stacked_area` or `chart: stacked_bar`. Combining
`chart: line` with either `column_chart: true` or `column_chart: false` is a
configuration error.

A category line plots its own recorded values, including signed readings and
measured zeros. Dynamic counters use their recorded units unless
[rates](#rates-by-database), [event counts](#event-counts) or
[derived values](#derived-values) are enabled. The line and its
gradient fill connect consecutive snapshots that report the category. Isolated
readings have a visible mark. An absent category breaks its line and fill, and
a successful empty snapshot breaks every line. In dense history, each line uses
the mean of that category's observed values or the sum of its event counts. An interval without
observations for the category leaves a gap. One value type is required across
the selected range.

## Area smoothing

Both named and family stacked areas default to `smoothing_px: 11`. This
sets the target width of a centered moving average in CSS pixels. Use a
smaller value to show more short-term changes, a larger one to emphasize
sustained activity, or `0` to draw [readings or interval means](charts.md#display-limits-and-averaging)
directly. For example, to examine individual changes in wait activity,
use the following graph.

```yaml
graphs:
  - name: "Wait Activity"
    family: wait_activity
    smoothing_px: 0
```

Specify an unquoted nonnegative integer at graph level. A negative value,
fraction, quoted number or null stops startup. Only the effective area
mode accepts this field. A family with `chart: stacked_bar` and
`column_chart: false` accepts it. Lines, columns and tables reject it,
including `smoothing_px: 0`. Check the file, graph and field named in the
startup error.

The browser multiplies the selected duration by `smoothing_px` and divides
by the plot width between the axes, excluding labels and padding. It
rounds the result to a convenient full window such as 15, 20, 30 or 45
seconds, choosing the shorter one on a tie. At the default setting, a
30-minute period on a 770-pixel plot uses 30 seconds. At 1,440 pixels it
uses 15 seconds. A five-minute period at 770 pixels uses five seconds.
With readings every five seconds, that last view needs no smoothing.
See [how to interpret both values](charts.md#inspect-smoothed-values).

### Smooth a changing family

On a family area, choose how to treat a key that disappears from a
snapshot while other keys remain active.

- `smoothing_missing: break` ends that key's averaging window. This is
  the default. Use it to keep a one-snapshot spike at its recorded height.
- `smoothing_missing: zero` gives all visible keys the same times and
  weights. An absent key contributes zero to this calculation only. Use
  it to keep the top of the stack equal to the weighted average of the
  visible totals as membership changes.

Both settings respect gaps and [display limits](charts.md#display-limits-and-averaging).
In a dense chart, the browser first uses each key's mean of the readings
actually present in the interval. A key absent from that whole interval
can then receive a [display estimate](charts.md#inspect-smoothed-values).
With `smoothing_px: 0` the setting has no effect.

This option and [group colors](#inherit-group-colors) work independently.
Both require a family area after any `column_chart` override. Named charts,
lines, columns and tables reject them at startup.

## Event counts

With `yama-web` 0.21.0 or later, use `delta: true` to count events between
consecutive observations. For **Deadlocks**, use the existing `deadlocks`
counter or enable the optional item in
[metrics.yaml.example](../configs/metrics.yaml.example) for PostgreSQL 12+
and restart `yama`. Keep `changes_only: false` so unchanged readings are
available. Add this panel to `graphs.yaml` and restart `yama-web`.

```yaml
graphs:
  - name: Deadlocks
    category: "Databases & Workload"
    metric: deadlocks
    column_chart: true
    delta: true
    unit: events per interval
```

A rise from 7 to 8 in five seconds gives **one event**. The chart uses
the observed increase regardless of polling cadence. A decrease starts a
new baseline. A database reset or a change in membership can be hidden by
increases elsewhere in the aggregate. In that case the count may be wrong.
On 0.22.0+, add `aggregate_only: true` to explain this limitation, or
[use per-database counters](#database-identity-and-totals) for new history.

Use this graph-level Boolean with lines, columns or stacked areas.
For `metric`, every named series, including a `multi` child, must be a
counter. The dashboard relies on this declaration. For `family`, the
agent must serve dynamic counter snapshots from a standalone metric
or grouped output. A missing key breaks that key's sequence and an empty
snapshot breaks all sequences. A returning key needs another observation.
The optional `reset_family` follows the [same rules as family rates](#rates-by-database).
A reported reset suppresses that pair even if the counter rose.

Set thresholds in events per interval. [Inspect the bounds](charts.md#read-event-counts)
because interval lengths can vary. Before downgrading, remove `delta` and
its reset reference and restore cumulative units and thresholds, or
remove the chart. The stored history needs no conversion.

## Counter rates

Use `rate: true` on a `metric` graph to plot activity per second. Choose
only series declared as `counter` in the agent's metrics configuration.
The DBA selects the series and `yama-web` applies counter behavior to all
of them. The setting works with individual counters and children of a
`multi` query. For a dynamic counter, see [rates by database](#rates-by-database).

```yaml
graphs:
  - name: "Database Transactions"
    metric: [database_stats.commits, database_stats.rollbacks]
  - name: "Database Transactions per second"
    metric: [database_stats.commits, database_stats.rollbacks]
    chart: stacked_area
    rate: true
```

Enable `database_stats` from `configs/metrics.yaml.example` to use these panels.
The first shows cumulative levels. The second divides each counter's
increase by its own elapsed seconds before stacking. A rise of 40 commits
and 5 rollbacks in five seconds gives 8/s at the bottom, 1/s above and
9/s at the top. Adding a total series would count the transactions twice.

The first reading of each series in the selected range establishes a
baseline. A decrease creates a gap and establishes a new baseline. A zero
increase is a measured zero. At least one valid pair is needed to draw the
chart. In dense ranges the panel averages the calculated rates in each display
interval. Legend statistics use the rates before that averaging. Configure
thresholds in the same units per second. The legend and hover readings
default to two decimal places except with automatic
[byte](#byte-units-and-precision) or [duration](#duration-units) units.

### Rates by database

Use `yama-web` 0.20.0 or later with an agent that serves
[`/api/v1/dynamic/snapshots`](api.md#read-a-dynamic-family). Family rates
work with lines, stacked columns and stacked areas. Each exact key gets
its own rate, whether the counter is standalone or a grouped output.

With the [current example group](#database-identity-and-totals) use
both programs at 0.26.0+ and add `identity_keys: true` and
[`omitted_metric: stats_omitted`](#family-omissions) to the chart below.
For older versions or an existing group keyed by name, use the chart as
shown.
For a [custom group query](metrics.md#group-result-contract), use the
two output definitions below.
Return two JSONB objects keyed by the same database names. For each
database, return cumulative commits plus rollbacks in the first object
and the statistics reset time in Unix seconds in the second. Omit keys
with unknown reset times. Keep the counter on every poll. The gauge
can store changes only.

```yaml
outputs:
  - name: transactions_by_database
    type: dynamic
    value_type: counter
  - name: database_stats_reset
    type: dynamic
    value_type: gauge
    changes_only: true
```

Add this entry to `graphs.yaml` and restart `yama-web`. Keep total,
commits and rollbacks together as three independent lines on the existing
**Transaction Rate** panel. Never stack the total with its components or
add it to the per-database stack. Either would double-count transactions.
With both outputs already collected, the chart adds no PostgreSQL poll
or schedule change.

```yaml
graphs:
  - name: "Transaction Rate by Database"
    category: "Databases & Workload"
    family: transactions_by_database
    chart: stacked_area
    rate: true
    reset_family: database_stats_reset
    unit: tx/s
```

The dashboard divides the increase between consecutive successful
snapshots by the elapsed seconds. Both snapshots must be in the selected
period, including after zoom. A missed poll extends the interval. An
unchanged counter gives **0.00/s**. A missing key breaks its sequence,
and an empty snapshot breaks every sequence. A returning key or a
decreased counter needs one more reading. **Current** shows a dash
unless the latest snapshot ends a valid pair. Only valid rates enter
the statistics and [display averages](charts.md#display-limits-and-averaging).

For example, a rise from 100 to 130 over five seconds normally gives
6.00/s. If a gauge observation collected after the first reading and
through the second reports a reset later than the first reading, that
database gets a gap. The next rise from 130 to 140 over five seconds
gives 2.00/s. Old reset times repeated for other databases have no effect.

Without `reset_family`, decreases still break the sequence. An empty
gauge history or a missing timestamp provides no reset evidence. A late
or unreported reset can hide behind a rise. Collect the gauge alongside
the counter so the reset is available by the affected reading. Reusing
a database name can also hide a change of identity.

If the panel is unavailable, check **both** family histories for the
same source and time range. A failed read withholds the chart. Check
the [dashboard log](logging.md#diagnose-an-agent-request) for the affected
family. For a type warning, check `value_type` on every snapshot in the
range. The main family must be a counter and the reset family a gauge.
Startup validates the YAML offline. The panel checks the returned types
when opened.

Before downgrading, remove the chart or remove `reset_family` and set
`rate: false` to return to cumulative readings. Adjust the unit and
thresholds accordingly. Stored history needs no migration.

## Database identity and totals

Use `yama-web` 0.22.0+ with an agent serving
[dynamic snapshots](api.md#read-a-dynamic-family). The commented
`pg_stat_database` group in [metrics.yaml.example](../configs/metrics.yaml.example)
uses `yama` and `yama-web` 0.26.0+ and PostgreSQL 12+ with
[bounded families](metrics.md#bound-large-families) and the
[checksum pair](metrics.md#family-availability).
Enable the whole group and
restart `yama`. If you already query this view, extend that group to
keep a single poll. The example selects up to 256 databases accepting connections.
It uses the same key for transactions, deadlocks, block hits and reads,
temporary bytes and known reset times.

```sql
'v1:' || s.datid::text || '::' || s.datname::text AS member_key
```

Set `identity_keys: true` on **Transaction Rate by Database** and add
the following chart. Both entries are in [graphs.yaml.example](../configs/graphs.yaml.example).
Restart `yama-web` and allow two successful samples for a new member.

```yaml
graphs:
  - name: Deadlocks
    family: deadlocks_by_database
    omitted_metric: stats_omitted
    chart: stacked_bar
    identity_keys: true
    delta: true
    sum_members: true
    reset_family: database_stats_reset
    unit: events per interval
```

The key format is `v1:id:generation:label`. The first three colons
separate the fields. Use a nonempty ID and a generation without colons.
The label may contain colons. Keep the whole key within **256 UTF-8 bytes**.
The dashboard matches ID and generation within one verified source.
For example, renaming `v1:42::sales` to `v1:42::orders` preserves the
counter baseline, color and selection. Use `"v1:42::"` in `stack_order`.
A different ID or generation starts a new series even with the same
label. A malformed key starting with `v1:` or duplicate identities in a
counter or reset snapshot prevent display.

PostgreSQL may reuse a database OID. This query leaves the generation
empty because it has no creation identifier. If you can supply a stable
generation for each database lifetime, include it in every output.
Otherwise, a drop and recreation with the same OID between two polls
can go undetected. Use `reset_family` separately for statistics resets.

With `sum_members: true`, each pair of adjacent successful snapshots
supplies one **Total**. Only members with valid changes contribute.
Added, missing or reset members make the [coverage partial](charts.md#read-a-member-total).
No valid changes means a gap. For total transactions per second, apply
the same option to a separate family chart with `rate: true` in place
of `delta: true`. Stored named totals alone cannot recover these
contributions. Use `aggregate_only: true` on their rate or delta charts
to explain this limitation without changing the calculation. In
`yama-web` 0.32.0+, the explanation appears under the circled **i**
beside the title. This setting alone raises no warning.

**Migration and rollback.** Back up both configurations. Update the
counter and reset key expressions together. Keep existing named totals
for other consumers. Earlier plain keys retain their old meaning and
stay separate from structured keys, so the first new sample establishes
a baseline. If old keys used the reserved `v1:` prefix, choose new family
names. To roll back, restore the old queries and chart definitions
together, remove all three new fields before downgrading and restart
both processes. Stored history needs no conversion.

## Derived values

Use **`yama-web` 0.24.0+** with one named PostgreSQL line (a scalar or a
`multi` child) or a dynamic `family` with `chart: line`. The four options
`ratio`, `change`, `convert` and `precision` require typed history.
Named inputs use [scalar history](api.md#page-through-metric-history)
from `yama` 0.7.0+. Families need an agent serving
[dynamic snapshots](api.md#read-a-dynamic-family). Tables and OS panels
reject these options. Multiple named lines, columns and stacked charts
require an [automatic conversion](#automatic-units-for-comparisons-and-stacks)
to use typed history. Ordinary charts can still omit all four options.

Enable the matching items in [metrics.yaml.example](../configs/metrics.yaml.example)
and [graphs.yaml.example](../configs/graphs.yaml.example) or use existing
outputs with the same types and units. The example metrics require `yama`
0.18.0+ and the [bounded database examples](#family-omissions) require
both programs at 0.26.0+ and PostgreSQL 12+. The automatic byte targets
also require `yama-web` and the offline checker at 0.33.0+.
Extend an existing query to collect related values on the same poll.
Restart `yama` if its inputs changed, then restart `yama-web`. Graph
validation runs offline. Each opened panel checks types and source identity
when it reads history.

### Counter percentages

Use the exact name of a second counter of the same shape for
`denominator`. Both unit strings must be nonempty and equal. Check the
underlying SQL units yourself. The dashboard supplies `%` as the unit.

```yaml
graphs:
  - name: Rollback Share
    metric: database_stats.rollbacks
    ratio: {denominator: database_stats.commits, mode: sum, numerator_unit: tx, denominator_unit: tx}
    precision: 2
  - name: Cache Hit Percentage
    family: hits_by_database
    omitted_metric: stats_omitted
    chart: line
    identity_keys: true
    sum_members: true
    reset_family: database_stats_reset
    ratio: {denominator: reads_by_database, mode: sum, numerator_unit: blocks, denominator_unit: blocks}
    precision: 2
```

For increases A and B over the same two consecutive observations,
`mode: sum` gives **100 × A / (A + B)**. Two rollbacks and 98 commits
give 2%. If your query already returns all transactions, use
`ratio: {denominator: transactions.total, mode: total, numerator_unit: tx, denominator_unit: tx}`
with your rollback metric. This gives **100 × A / B**. Leave `rate`,
`delta`, `change` and `convert` off for percentages.

Both endpoints must match exactly within the selected window. A missed
poll on both sides can extend the interval. A sample on just one side
breaks alignment. A decrease on either side, a reported
[member reset](#rates-by-database), an absent member or a zero denominator
leaves a gap. A measured zero numerator with a positive denominator gives 0%.

Use `sum_members: true` for a weighted percentage. Each side sums changes
for the same eligible [identities](#database-identity-and-totals) before
division. For databases with 9 hits in 10 accesses and 1 hit in 90,
the combined reading is **10%**. Excluded members can leave a
[partial result](charts.md#read-derived-values). Omit `sum_members`
for separate database lines.

### Signed gauge changes

For a size gauge already stored in bytes, the following chart shows the
hourly change over two hours. The example configuration also demonstrates
a signed change using the `active_sessions` gauge.

```yaml
graphs:
  - name: Storage Change
    metric: storage_bytes
    change: {lookback: 2h, tolerance: 5m, per: 1h}
    convert: {from: bytes, to: GB}
    unit: GB/h
    precision: 2
```

At each endpoint, subtract the latest actual reading at or before
**endpoint − lookback**. A positive `lookback` is required. The baseline
can precede the target by at most `tolerance`, a nonnegative duration
that defaults to zero. At 14:00 the example accepts a baseline from
11:55 through 12:00. Earlier history can supply the baseline only.
Missing or stale evidence and a break in family identity leave a gap.
Keep regular readings for changes, including unchanged values.

With `per: 1h`, divide by the actual elapsed hours. A drop from 10 GB
to 9 GB in two hours gives **−0.50 GB/h**. Remove `per` and `unit` for the
signed difference **−1.00 GB**. Use positive duration strings such as
`1s`, `1m` or `1h` for `per`. Their suffixes are `/s`, `/min` and `/h`.
Other bases use the normalized duration, such as `/30s`.
Leave `rate` and `delta` off for gauges.

### Automatic units for comparisons and stacks

Use **`yama-web` and the `yama` template checker 0.35.0+** for these
forms. A serving agent that already supplies the required histories
can stay in place. Each graph declares one source unit for all its
numeric PostgreSQL inputs. Check the SQL for each input before combining
them. Omit `unit`, including an empty label.

```yaml
graphs:
  - name: Checkpoint Write and Sync Time
    metric: [checkpoint_ms.write_ms, checkpoint_ms.sync_ms]
    rate: true
    convert: {from: milliseconds, to: auto_duration}
  - name: Temporary File Writes by Database
    family: temp_bytes_by_database
    chart: stacked_area
    identity_keys: true
    reset_family: database_stats_reset
    omitted_metric: stats_omitted
    rate: true
    convert: {from: bytes, to: auto_iec}
```

Enable the corresponding [template examples](metrics.md#postgresql-monitoring-template).
Use the paired `checkpoint_ms` job in place of the single checkpoint job.
The stack uses the same snapshots as **Temporary Data Rate**. Leave
`sum_members` off to see each database separately.

Choose `auto_iec`, `auto_si` or `auto_duration` for levels, counter
rates, deltas or signed gauge changes. Optional `precision` applies to
the whole comparison. Use independent lines or adjacent columns when
changes can be negative. Stacks reject negative values and non-finite
totals. Ratios, fixed MB or GB, and precision alone keep their original
line restrictions.

The [chart type](#series-names-and-chart-types) determines the peak.
For independent lines and single or adjacent columns, the largest absolute
visible reading wins. With `column_chart: true`, a named list sharing
one parent prefix stacks automatically. Other named lists use adjacent
columns. Use `chart: stacked_area` for a named area. Families default
to areas and accept `chart: stacked_bar` for stacked columns.

A stack uses the largest simultaneous visible total after calculations,
ranking and filtering. Each named series contributes its last value at
that timestamp. Two 614,400 byte peaks show **600 KiB** each in adjacent
columns. Stacked at the same instant they share a MiB scale. If the peaks
never overlap and no other total reaches 1 MiB, the stack stays in KiB.
The chart checks totals before averaging. A larger interval sum on a
dense delta stack can also promote the unit.

Use the source units per result period for both literal and sampled
thresholds. Before downgrading, restore the previous graphs and threshold
settings. The histories need no rewrite.

### Byte units and precision

Use **`yama-web` and the `yama` checker 0.33.0+** for automatic byte units.
Verify that the query returns numeric bytes. The checker validates
the input type but cannot tell whether the SQL already divided by a
million. This version supports one named PostgreSQL line or a family
with `chart: line`. [Comparisons and stacks](#automatic-units-for-comparisons-and-stacks)
require 0.35.0+.
Leave out `unit` entirely, even a blank value. Ratios cannot use `convert`.

The [monitoring template](metrics.md#postgresql-monitoring-template) and
[optional examples](../configs/graphs.yaml.example) select `auto_iec`.
The following charts show a size gauge and a reset-aware rate.

```yaml
graphs:
  - name: Database Size
    family: database_size_bytes
    status_metric: database_size_status
    omitted_metric: size_omitted
    chart: line
    convert: {from: bytes, to: auto_iec}
    precision: 2
  - name: Temporary File Throughput
    family: temp_bytes_by_database
    omitted_metric: stats_omitted
    chart: line
    identity_keys: true
    rate: true
    sum_members: true
    reset_family: database_stats_reset
    convert: {from: bytes, to: auto_iec}
    precision: 2
    thresholds: [{value: 1000000, label: Warning}]
```

| `convert.to` | Step | Units in order |
| --- | --- | --- |
| `auto_iec` | 1,024 | B, KiB, MiB, GiB, TiB, PiB, EiB |
| `auto_si` | 1,000 | B, kB, MB, GB, TB, PB, EB |

The largest absolute visible result selects the unit after calculations,
member totals, ranking and filtering, before display averaging. Each
boundary uses the larger unit, up to EiB or EB. Zero and sub-byte peaks
stay in B. Hidden lines, thresholds and earlier lookback samples cannot
select the unit. [Changing the selection](charts.md#read-derived-values)
can change the shared scale.

For levels and counter deltas, specify literal and sampled thresholds in
bytes. For `rate: true`, use B/s. For a signed gauge `change`, match
its time basis, such as B/h for `per: 1h`, or use bytes without `per`.
The displayed unit keeps the same suffix. A peak increase of 5,000,000
bytes over five seconds gives **976.56 KiB/s** in the example. Change to
`convert: {from: bytes, to: auto_si}` for **1.00 MB/s**. In both modes
the warning stays at 1,000,000 B/s.

**Fixed decimal conversion** remains available from 0.24.0. Use
`convert: {from: bytes, to: MB}` or `to: GB` to divide by 1,000,000
or 1,000,000,000. An explicit `unit` must match the result. For fixed
MB/s, use a threshold of `1` for the same warning and supply sampled
gauges in MB/s. When switching to automatic units, convert both sources
to B/s and remove the explicit unit.

Set `precision` to an integer from 0 to 6, even on a numeric line without
other derived options. It rounds displayed readings, summaries and
threshold captions. Decimal ties round away
from zero. With `precision: 0`, 0.5 displays as 1 and −0.5 as −1.
Calculations, chart positions and stored values retain their original
precision.

Without `precision`, automatic units use up to three decimal places,
adding digits for small values to keep three significant digits where
available. This also applies to rates and means. Even with explicit
precision, automatic units retain extra digits when a nonzero reading
would otherwise round to zero.

For a rate with `precision` and no `convert`, a base label such as
`unit: calls` becomes `calls/s` throughout the chart. You can also supply
`calls/s` or `calls/second` directly. Other slash suffixes are invalid.
Rate charts without derived options keep their original free-form labels.

### Duration units

Use **`yama-web` and the `yama` checker 0.34.0+**. Enable the optional
[checkpoint counter](metrics.md#select-sql-by-version-and-role) in
`metrics.yaml` and its chart in `graphs.yaml`. The counter accumulates
milliseconds on PostgreSQL 12+. This example adds a reference at 0.5 ms/s.

```yaml
graphs:
  - name: Checkpoint Write Time
    category: WAL and Checkpoints
    metric: checkpoint_write_time_ms
    rate: true
    convert: {from: milliseconds, to: auto_duration}
    thresholds: [{value: 0.5}]
```

Version 0.34.0 supports one numeric PostgreSQL line or a family with
`chart: line`. [Comparisons and stacks](#automatic-units-for-comparisons-and-stacks)
require 0.35.0+. Match
`from` to the SQL result using `nanoseconds`, `microseconds`, `milliseconds`
or `seconds`. The dashboard cannot infer units from a metric name or
parse timestamps as durations. Omit `unit` entirely, even a blank value.
Ratios cannot use `convert`.

The largest absolute visible result after calculations, member totals,
ranking and filtering selects one unit before averaging or rounding.
At each boundary the chart switches to the larger unit. Each 1,000 ns
makes 1 µs, 1,000 µs makes 1 ms and 1,000 ms makes 1 s. The next steps
are 60 s to 1 min, 60 min to 1 h and 24 h to 1 d. Nonzero peaks below
1 ns stay in ns. Longer spans stay in days. An all-zero result keeps the
input unit. [Precision](#byte-units-and-precision) accepts 0–6 decimal
places and retains extra digits if a small reading would round to zero.

For literal and sampled thresholds, use the input unit for levels,
deltas and changes without `per`. Match the period for rates and
[signed changes](#signed-gauge-changes), such as ms/s for this example
or ms/h with `per: 1h`. A peak increase of 0.625 ms in five seconds
displays as **125 µs/s**, with the reference at **500 µs/s**.
Resets leave gaps. Hidden lines and thresholds do not choose the unit.
If a smaller unit would overflow a threshold or hidden summary, the
chart keeps the input unit for that view.

Before downgrading, restore your previous graph and threshold settings.
For this example, replace `convert` with `unit: ms/s` and keep thresholds
in ms/s. You can also remove the optional panel and job. The SQL and
recorded milliseconds need no conversion.

### History limits and rollback

Each named input can read up to **128 pages** of 25 records, with a
64 KiB limit per page, plus an opening value only when measured exactly
at the requested start. Include the lookback and tolerance when sizing
the period. Three hours at five-second intervals need about 87 pages.
Family reads use the existing [history limits](api.md#read-a-dynamic-family)
and can split a large request. Family changes retain at most 100,000
readings per member and 500,000 across members for the lookback.
All inputs share the panel timeout. The dashboard requests only visible
named series. A failed, incomplete or incompatible required read
withholds the whole comparison. Use the legend to isolate valid inputs
or shorten the period or lookback on a limit notice.

Keep existing MB history under its original names. Follow the
[byte migration and rollback steps](metrics.md#migrate-byte-histories)
for updated outputs and SQL. If inputs already use bytes, restore the
previous graph entries and threshold units before downgrading and
restart the dashboard.

## Plot sparse history

Charts use stored numeric readings and dynamic snapshots within the chosen
window. With [`changes_only`](metrics.md#save-only-changes), a window can
be empty even while polling succeeds. Widen it to include earlier changes.
Use a [metric table](#metric-tables) or the [latest endpoint](api.md#read-the-latest-value)
with `to` set to the window's end for stored scalar state, including text values.

Counter rates divide increases by the elapsed time between stored readings.
A filtered counter may have too few readings in the window to calculate a
rate. Repeated readings omitted by the filter contribute no zero-rate
points. Keep `changes_only: false` when the rate should reflect each
successful poll.

## Dynamic families

For the optional `wait_activity` query in [metrics.yaml.example](../configs/metrics.yaml.example),
put CPU at the bottom and IO immediately above it.

```yaml
graphs:
  - name: "Wait Activity"
    family: wait_activity
    chart: stacked_area
    stack_order: [CPU, IO]
```

Family areas keep the same bottom-to-top order at every timestamp and
interval. Without `stack_groups`, listed keys come first. Others follow in
ascending UTF-8 byte order. Omitting `stack_order` or using `[]` leaves
that order unchanged. A missing priority reserves no space. Hiding and
restoring a category preserves the relative order of the others.

Use distinct, nonblank YAML strings. Case and surrounding spaces inside
quotes matter. For example, `"IO:WALSync"` and `"io:WALSync"`
refer to different categories. Quote numeric keys. Nulls, repeated
entries and non-string values fail startup. The field only applies when
the effective display is a family area. Even `[]` is invalid elsewhere.
With `chart: stacked_bar` and `column_chart: false`, the dashboard draws
an area and accepts `stack_order`. With `column_chart: true`, it draws
columns and rejects the field.

Family columns rank each timestamp's readings or interval's means from
largest at the bottom to smallest at the top. Ties use ascending UTF-8
key order. On a [stacked area](charts.md#read-stacked-areas), a missing
category tapers to zero thickness by default. A successful empty snapshot closes
every band. A measured zero stays in hover and summaries without a
point marker. The legend shows a current value only for categories
present in the latest successful snapshot. Category names and
range statistics remain available. Stacked plots require nonnegative
observations. All family plots require one base type per range. The API
retains signed values and the recorded type. Narrow the range if it includes
a type change or exceeds the required plot detail.

See [dynamic SQL results](metrics.md#dynamic-metric-families) for the
input format and [series visibility](charts.md#series-visibility) for
category selection.

### Rank a family

In **`yama-web` 0.27.0+**, use `rank` to follow one set of members over
the entire selected period. An agent that already serves the required
[family history](api.md#read-a-dynamic-family) needs no changes.
For the **Table Live Rows** example, first enable the
[bounded table query](metrics.md#track-tables-indexes-and-queries) with
`yama` 0.26.0+ and PostgreSQL 12+. Enable its panel in
[graphs.yaml.example](../configs/graphs.yaml.example) and restart `yama-web`.

```yaml
graphs:
  - name: Table Live Rows
    category: "Databases & Workload"
    family: table_live_rows
    omitted_metric: table_rows_omitted
    chart: line
    identity_keys: true
    rank: {limit: 5, by: max}
    unit: rows
```

This selects up to five tables by their highest estimated live row count.
In `yama-web` 0.32.0+, the [title details](charts.md#open-chart-details)
show the rule and any label filter. The legend shows the ranked order.
Try `rank: {limit: 5, by: mean, contains: "public."}` for the five largest
sample means among labels containing `public.` anywhere.

- Both `limit` (a YAML integer from 1 through 256) and `by` (`max` or
  `mean`) are required. The optional `contains` is a nonblank, literal,
  case-sensitive substring. It matches the most recent nonempty label in
  the period or the key if no label is available. Quoted spaces matter.
- The dashboard ranks the original readings in the inclusive period.
  With rates, deltas, ratios or signed changes, it ranks the valid
  per-member results. A zero counts. Missing readings, invalid pairs
  and thresholds contribute nothing. Each valid reading has equal weight
  in the mean. Only members with a score qualify.
- Scores determine descending [legend order](charts.md#inspect-a-ranked-family).
  Ties use ascending UTF-8 bytes of the exact key, or ID and generation
  with [structured keys](#database-identity-and-totals). Ranking precedes
  rounding, interval reduction, stacking and smoothing. Lines can show
  signed values. Areas and columns keep their usual layer order and
  require nonnegative visible values.

Use `rank` only on PostgreSQL family charts with `sum_members` omitted
or false. Named metrics, tables and OS panels reject it at startup.
The selection affects display only. It cannot recover members lost to
[collection limits](#family-omissions).

Across all verified subranges a ranked panel accepts up to **100,000
primary snapshots, 500,000 primary observations and 48,000 distinct
identities**. Empty snapshots, baseline history and unusable pairs count
toward these limits, even when you filter the legend. The usual API,
auxiliary history and display limits still apply. A request over the
ranking limits asks for a shorter range and displays no partial result.

Remove `rank` and restart `yama-web` to show the full family or before
downgrading below 0.27.0. Stored history stays intact.

### Family omissions

In **`yama` and `yama-web` 0.26.0+**, set `omitted_metric` to the
exact gauge name from the [bounded group output](metrics.md#bound-large-families).
Declare `member_limit` only in the agent configuration.

```yaml
graphs:
  - name: Transaction Rate by Database
    family: transactions_by_database
    omitted_metric: stats_omitted
    chart: stacked_area
    identity_keys: true
    rate: true
    reset_family: database_stats_reset
    unit: tx/s
```

The loader accepts a nonblank string on PostgreSQL family charts only.
Use a name distinct from the family, reset family, ratio denominator,
sampled thresholds and `status_metric`. The loader checks these references
offline. The dashboard verifies the gauge type and source when you open
the panel. Set the field on each affected graph, including combined
percentages and `sum_members` charts.

The [omission peak](charts.md#read-family-omissions) uses the opening value
and all recorded changes through the inclusive end of the visible range.
The count stays outside the plots, legend, rankings and totals. The
dashboard reads [stored history](api.md#page-through-metric-history)
under the panel timeout and family request slot. The gauge shares the
[sampled threshold budget](#sampled-thresholds) of 64 pages per panel,
with up to 32 pages per gauge. Each page holds at most 25 changes and
must fit in 64 KiB. A source change invalidates the panel. A failed
optional read leaves verified measurements visible. Remove the binding
before downgrading below 0.26.0, then [restore the SQL and outputs](metrics.md#bound-large-families).

### Family status

Use **`yama` and `yama-web` 0.25.0+**. Set `status_metric` to the exact
name of the [paired text output](metrics.md#family-availability). The
[examples](../configs/graphs.yaml.example) also include separate
[omission counts](#family-omissions) for both programs at 0.26.0+.
The Database Size example below uses [automatic units](#byte-units-and-precision)
from 0.33.0.

With **both programs at 0.30.0+**, enable the
[statement inventory](metrics.md#require-postgresql-extensions) and
uncomment **Statement Entries by Call Count** in the graphs template.
Restart `yama-web` and open **Databases & Workload**. The panel pairs
`family: statement_frequency` with `status_metric: statement_status`.
The agent checks the extension once per eligible poll. Opening the
chart reads stored entries and their last reported status.

```yaml
graphs:
  - name: Checksum Failures
    family: checksum_failures
    identity_keys: true
    chart: line
    status_metric: checksum_status
    omitted_metric: checksum_omitted
  - name: Database Size
    family: database_size_bytes
    chart: line
    convert: {from: bytes, to: auto_iec}
    precision: 2
    status_metric: database_size_status
    omitted_metric: size_omitted
```

The field accepts a nonblank string on PostgreSQL family charts only.
Keep the name distinct from the family, reset family, ratio denominator,
omission count and sampled thresholds. The loader checks those references offline.
Check that the agent publishes the corresponding text history.

Opening the panel adds one [latest read](api.md#read-the-latest-value)
through the inclusive end on the same source. This uses the family
request slot and remaining timeout. It adds no PostgreSQL query.
In `yama-web` 0.32.0+, open the symbol beside the title to see the
[dated report](charts.md#read-family-status) and any omission count.
These details appear even if you omit `description`. Narrowing the
period or choosing **Reset** reloads the bound inputs. Remove
`status_metric` and restart `yama-web` before downgrading below 0.25.0.

### Inherit group colors

To compare a wait breakdown with its totals, name the totals chart in
`stack_groups.inherit_from`. Here `wait_event_types` and `wait_events` come
from one [sandbox query](metrics.md#sandbox-activity-query). The two panels
keep independent filters and periods.

```yaml
graphs:
  - name: "Wait Event Types"
    chart: stacked_area
    metric:
      - {name: wait_event_types.CPU, color_hex: "#3EA31C"}
      - {name: wait_event_types.IO, color_hex: "#264CC7"}
      - {name: wait_event_types.Lock, color_hex: "#F72107"}
  - name: "Wait Events"
    family: wait_events
    stack_groups:
      inherit_from: "Wait Event Types"
      metric_prefix: "wait_event_types."
      separator: ":"
      shades: contrast
    smoothing_missing: zero
```

The dashboard removes the literal `metric_prefix` from each matching
metric name. Here that gives CPU, IO and Lock in source order. A family
key belongs to the group before its first literal `separator` (default
`":"`). A bare key names its own group. Matching is case-sensitive.
For example, CPU stays at the bottom. `IO:DataFileRead` and `IO:WALSync`
appear together in blue below `Lock:relation`. `IOOther` and `io:WALSync`
use separate groups and automatic colors.

With grouping enabled, `stack_order` lists **group names**. For example,
`stack_order: [Lock]` moves all Lock events to the bottom. Other groups
follow in source order, then unmatched groups in UTF-8 byte order.
Within each group the full keys follow UTF-8 byte order. The legend and
tooltip use the same order and keep every event selectable by its full key.

The first assigned member gets the source color, including the palette
fallback at that metric's original list position. Other members get
lighter or darker shades. `contrast` is the default and only supported
`shades` setting. Shades can repeat when a group uses all nine. Hiding a
source series or changing its data has no effect on these assignments.
Inheritance reads only the graph configuration and adds no data requests.

Use nonblank strings for all fields. The required `inherit_from` must name
a `metric` chart in the same file, before or after the family. The required
`metric_prefix` must match at least one metric. Each matching name must
leave a distinct, nonblank group without the separator. Invalid references,
unknown fields and malformed values stop startup.

To try the [configuration templates](../configs/graphs.yaml.example),
[enable the inline group](metrics.md#compare-wait-totals-and-events)
and uncomment **Wait Event Types** and **Wait Events** together. Restart
`yama` for metric changes and `yama-web` for graph changes. For an exact
comparison, leave `changes_only` off and match raw readings by timestamp.
An event may be absent when a fixed series records zero. Interval averages,
different visible series and [smoothing](#area-smoothing) can therefore
produce different plotted heights.

## Upgrade stacked areas

Install `yama-web` 0.10.0 or later and restart it before enabling named
areas, `stack_order`, `stack_groups`, `smoothing_px` or `smoothing_missing`.
Existing graph files, agent versions that supply the plotted metrics and
stored history remain compatible.
Family areas now use stable ordering, straight transitions, full opacity
and [adaptive smoothing](#area-smoothing). To keep the previous 70% area
opacity and unsmoothed values, set `transparency: 70` and `smoothing_px: 0`.
Family colors also change on lines and columns. To restore independent
averaging, remove `smoothing_missing`. To restore automatic colors, remove
`stack_groups` and check that `stack_order` now names full keys. Before
rolling back to 0.9.0, remove `stack_groups`, `stack_order`,
`smoothing_missing` and `smoothing_px` everywhere. Remove
`chart: stacked_area` from named graphs and restart `yama-web`.
