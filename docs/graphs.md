# Configuring dashboard graphs

[Documentation](README.md)

[Fields](#graph-fields) · [Placement](#panel-placement) · [Tables](#metric-tables) ·
[Colors](#colors-and-transparency) · [Thresholds](#thresholds) ·
[Rates](#counter-rates) · [Sparse history](#plot-sparse-history) ·
[Families](#dynamic-families)

Edit the file selected by [yama-web](dashboard.md#configure-multiple-agents)
and restart `yama-web`. Invalid graph definitions stop startup. For a
worked example, [enable the query and panel together](metrics.md#show-active-sessions).
In an existing file add items under the current `graphs` key. The examples
below are separate configurations.

`graphs.yaml` defines one panel per entry. Charts fit two per row on wide
screens and one on narrow screens. Tables span a full row.
The [graph example](../configs/graphs.yaml.example) includes
optional panels for the metrics in [metrics.yaml.example](../configs/metrics.yaml.example).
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

## Graph fields

Charts use the fields below. [Tables](#metric-tables) use only `name`,
`format`, `category`, `description` and `metric`.

| Field | Rule |
| --- | --- |
| `name` | Required panel title, unique across the file |
| `format` | `chart` (default) or `table` |
| `category` | Optional category name or Boolean `false` for an [ungrouped panel](#panel-placement). Omit for `Default`. |
| `description` | Optional help text. Hover over or activate the circled **i** beside the title to read it. |
| `metric` | One exact series name or a nonempty ordered list of distinct series |
| `family` | One dynamic metric name in place of `metric` on a chart |
| `rate` | Optional YAML Boolean, defaults to `false`. Set `true` on a graph of named counters to show their increase per second |
| `color_hex` | Optional `"#RRGGBB"` for a named series |
| `transparency` | Optional graph-level YAML integer from `0` through `100` |
| `thresholds` | Optional list of horizontal reference lines for the graph |
| `column_chart` | YAML boolean, defaults to `false` |
| `chart` | Family-only display mode. Accepts `line`, `stacked_area`, or `stacked_bar` |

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
in file order. In the example above, **Default** contains Active Sessions and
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
in your copy of `graphs.yaml.example`, it appears above **Default**.
In the [sandbox](../sandbox/graphs.yaml) it appears above **Activity**.
Select **Role** or **Version** to
[inspect its history](charts.md#inspect-metric-history).

Use a single name or mix names and objects in a list. Tables accept text,
gauges, raw counters and named multi children such as `db_stats.commits`.
Set `display_name` only beside `name` in a table's metric list, even for
one metric. The dashboard trims surrounding spaces and rejects blank labels.
This table and its history show the label or, by default, the full name.
Lookups and duplicate checks always use the original name.

Omit `family`, `chart`, `column_chart`, `rate`, `transparency`, `thresholds`
and all `color_hex` fields on tables. Even `rate: false` or `thresholds: []`
stops startup. Before [rolling back](dashboard.md#upgrade-and-rollback)
to a dashboard older than 0.7.0, remove table entries and any explicit
`format: chart` and Boolean `category: false` fields on remaining charts.

## Colors and transparency

For a chart with a scalar `metric`, the optional `color_hex` goes at graph level.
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

Only `value` is required. Use a finite number in the metric's plotted units.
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

## Series names and chart types

Metric names and SQL aliases match exactly. For `AS "CPU"` in the `we`
query, use `we.CPU` or `"we.CPU"` in the graph. The value `we."CPU"`
contains literal quotes and queries a different series. The frontend validates
graph structure on startup and can start while the agent is down. It does
not check whether a named series or family exists on the agent at startup.
Enable the matching agent metric and allow it to collect before expecting data.

A named chart with at least two configured series uses the text after the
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

## Counter rates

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

See [dynamic SQL results](metrics.md#dynamic-metric-families) for the
input format and [series visibility](charts.md#series-visibility) for
category selection.
