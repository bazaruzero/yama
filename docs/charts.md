# Using charts

[Documentation](README.md)

Open a category on the [dashboard](dashboard.md) to load its panels.
Use [series visibility](charts.md#series-visibility) to investigate missing values,
[zoom](#drag-to-zoom) for more detail and [refresh](#refresh-cadence)
to check for newer readings.

## Chart time ranges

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
and panel overrides. Arrows replace **Apply** while those panels load.
The label stays visible if the period is invalid or no panel needs data.
Automatic and manual refreshes reuse the fixed bounds.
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

## Display limits and averaging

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

## Open a chart in its own tab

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
range, series, zoom and refresh controls. Its changes apply only to that tab.
Refresh requests for named graphs fetch only the visible series, while
dynamic graphs fetch complete family snapshots. Edits to calendar fields enter
the link when you select **Apply**.

## Compact Y-axis labels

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

## Series visibility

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

For [counter rates](graphs.md#counter-rates), all three statistics use the valid
per-second rates in the selected period, rounded only for display. If the
counter resets at the latest sample, **Current** shows a dash and earlier
valid rates still contribute to **Min**, **Max** and **Mean**.

On a named multi-series panel, click a legend row to isolate that metric.
Ctrl+click (Cmd+click on macOS) adds or removes a series. Clicking
the sole visible series, or removing the last selected series restores
the complete graph. Dimmed rows remain available for selection.

For named graphs the server fetches only selected metrics and fits the scale and summaries
to them. Each metric retains its configured color. Selection is shared by
repeated URL fields such as `p.Database%20Transactions.series=db_stats.commits`
and `p.Database%20Transactions.series=db_stats.rollbacks`. Invalid names
or duplicate selections show all series. Selection survives polling, zoom,
reset and browser history.

For a [dynamic family](graphs.md#dynamic-families), the dashboard
fetches complete snapshots. Click a category row to isolate it, or
Ctrl+click or Cmd+click to toggle it. The URL preserves the category
selection through refresh, zoom and opening a chart separately. If no
observations are visible, use **Show all series** even with the legend
closed. If the [API range limit](api.md#read-a-dynamic-family) is reached,
shorten the time window.

## Drag to zoom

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

## Refresh cadence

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

When you select **Refresh**, centered arrows replace the label until the
connectivity check and all requested charts finish, even if a request
fails. Scheduled updates leave the label visible. The arrows on **Refresh**
and the calendar's **Apply** button rotate unless your device requests
reduced motion.

On the dashboard and standalone chart, **Last updated** appears below
the database address in **Metrics source**. It shows the oldest successful
update among the displayed panels in your browser's timezone. It shows a
dash with all categories closed and **Awaiting data** while any displayed
panel lacks a first success. Pausing preserves each panel's update time.
If a panel fails to refresh, it keeps its last successful update time.
**Last updated** can still advance when another panel with older data
refreshes successfully.

**Last updated** tracks successful requests. Check the latest sample
time in the plot or [agent API](api.md#read-a-series) to confirm that the
agent is still collecting. A five-second dashboard refresh can show the
same ten-second sample twice.
