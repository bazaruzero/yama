# Using charts and metric tables

[Documentation](README.md)

On the [dashboard](dashboard.md), [ungrouped panels](graphs.md#panel-placement)
load as soon as the source is verified. Open a category to load its panels.
[Inspect metric history](#inspect-metric-history) to check for a role change.
[Inspect operation snapshots](#inspect-operation-snapshots) to see a worker's progress.
Use [series visibility](#series-visibility) to investigate missing values,
[zoom](#drag-to-zoom) for more detail and [refresh](#refresh-cadence)
to check for newer readings.

## Open chart details

Hover over the symbol beside a chart title or
focus it with **Tab**. Click, tap or press **Enter** or **Space** to keep
the details open. Repeat the action, press **Escape** or tap outside to
dismiss them. This works on the dashboard and in a standalone chart.

| Symbol | What to check |
| --- | --- |
| Circled **i** | Read the description, ranking rule or limitations of a stored total. Normal readings, a successful empty result, disabled checksums, an excluded role and an unsupported PostgreSQL version are informational. |
| Amber triangle | Check for positive omissions, limited privileges, a missing extension, an unavailable feature or an unconfirmed version, role, status or omission count. |
| Red cross | The last reported poll failed. Check the report time and any omissions. The error takes priority, and both details remain available. |

The button appears when a chart has details, even without a description.
Opening it leaves the range, plot and legend in place and sends no request.
While waiting for a new range, the button shows **i** and the details say
**Awaiting data**. Pinned details update with the displayed readings.
The description, ranking rule and aggregate caveat remain available even
when the agent cannot supply data.

## Chart time ranges

Choose **1m, 5m, 15m, 30m, 1h, 3h, 6h, 12h or 24h** for the dashboard. Each panel
inherits that range until you choose a panel override. Choose **Dashboard**
in the panel menu to restore inheritance. The menu shows the applied choice
as **Dashboard · 15m** or **Dashboard · Fixed**, for example.
[Dashboard zoom](#drag-to-zoom) temporarily overrides both choices.
A relative range advances with each poll.
The URL records your choices so you can share a view or revisit it with Back.

In the **Dashboard range** clock menu, choose **Custom** below **24h** to enter
a **Start** and **End** to the second in the displayed browser timezone.
Choosing **Custom** sets **Auto-refresh** to **Off** and stops polling.
The menu shows **Custom** while you edit. The current chart range
stays applied until you select **Apply**. Applying a new period refreshes
visible panels that inherit the dashboard range and keeps all series settings
and panel overrides. Arrows replace **Apply** while those panels load.
The label stays visible if the period is invalid or no panel needs data.
Automatic and manual refreshes reuse the fixed bounds.
Choose a dashboard preset to resume a rolling range and hide the calendar.
Choose **Custom** again to reopen the calendar with its draft intact.
Outside dashboard zoom, choosing the already applied preset closes the
calendar without refreshing the charts. Auto-refresh stays Off after Apply
or a preset change until you choose a cadence. You can still use **Refresh**
while paused.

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
| `?range=3h` | Each panel inherits a three-hour window. |
| `?range=3h&p.Active%20Sessions.range=15m` | Active Sessions shows fifteen minutes and other panels inherit three hours. |
| `?from=2026-10-20T18:00:00Z&to=2026-10-20T21:00:00Z` | Polls repeatedly fetch the same fixed period. |

Use either `range` or a complete, increasing RFC3339 `from` and `to` pair.
Prefix any of these keys with `p.<graph name>.` for one panel. URL-encode
graph names and timestamp offsets. Invalid or conflicting panel selections
inherit the dashboard range. The dashboard and standalone panels use a rolling
15-minute window when the dashboard range is absent or invalid.

## Share an offline report

Use `yama-web` [built with Make](development.md#build-and-test).
Existing agents work if they support the configured panels and their
history reads. For example, a scalar table needs [metric history](api.md#page-through-metric-history)
from the agent. No configuration change is needed.

1. On the agent's main dashboard, select **Export HTML**, the first icon
   after **Last updated**. The editor starts with the active zoom
   or the applied dashboard period if you haven't zoomed. A rolling **1h**
   ends when you open the editor and stays fixed as the dashboard
   refreshes. Unapplied Custom edits stay separate.
2. Check **Start**, **End** and the browser timezone. Edit either bound to
   the second. Unchanged bounds retain fractional seconds. If a local hour
   repeats, choose the occurrence by UTC offset. Both bounds are included.
3. Keep the default **Single period** or choose
   **Compare periods**. Your current range becomes A. When possible,
   B starts out as the preceding period of the same length. You can
   edit either period independently using the same local time rules.
   They can overlap. Switching back to **Single period** ignores B.
4. Select **Export** to download the HTML file. **Cancel** or **Escape**
   closes the editor and stops a pending export. Your live zoom, panel
   ranges, calendar draft and refresh cadence stay in place.

**Duration** shows each draft's elapsed time. For a comparison, **Export**
keeps both starts and shortens the longer period at the end to match the
shorter one, even across a clock change. For example, enter 11:00–12:00
on December 25 for A and 09:00–10:30 on December 18 for B. The report
saves **11:00–12:00** and **09:00–10:00**. You can then
[compare the two runs](#compare-two-runs) at matching elapsed times.

The browser suggests `yama-{agent}-{start}-{end}.html` for one period or
`yama-{agent}-{startA}-{endA}-vs-{startB}-{endB}.html` for a comparison.
The name reflects the saved bounds. Each timestamp uses
your local date and time to the minute (`DDMMYYYYTHHmm`) and the timezone
abbreviation or compact UTC offset in effect at that instant. For example,
an export for `agent-example` from December 1, 2026 at 11:00 to December 2
at 16:00 in Moscow suggests
`yama-agent-example-01122026T1100MSK-02122026T1600MSK.html`.
Direct HTTP downloads use UTC. The filename keeps up to 180 characters of
the agent ID for one period or 128 for a comparison. The file itself
retains the full ID and exact timestamps.

You can select any interval in the available history. Export has no limit
on the number of days. It reads history in smaller pieces as needed.
For example, a sample every 15 seconds gives 5,760 readings in 24 hours
after the opening instant. All 5,760 are available when you zoom in,
even if most of them are zero. An overview can show interval summaries.
Zooming recalculates them from the saved evidence. Export cannot restore
expired records or fill collection gaps.

Each saved period covers **every configured chart and table**, including
ungrouped panels, closed categories and panels with their own ranges.
The file starts with the category and legend openings, colors, visible
series and compact labels in use when you select **Export**. It includes
OS panels, with a message for disabled or unsupported OS metrics.
The separate Self-monitoring page and standalone panels have no export
button. The file excludes self-monitoring, other agents, credentials,
agent API and web addresses, and other connection settings. The dashboard
may use [private temporary storage](dashboard.md#plan-offline-export-capacity)
during preparation and transfer. It keeps no copy after the request ends.

**Share the file only with people allowed to see the underlying data.**
It identifies the verified PostgreSQL host, port and database. It also
contains original chart detail, hidden series, object names, panel
descriptions, host information, table values, stored history and operation
snapshots. Closing a group or hiding a series changes the opening view only.

### Investigate from disk

Open the HTML file directly in a current browser that allows local
JavaScript, WebAssembly and gzip decompression. No installation, network
connection or running YAMA service is needed. The header shows the same
agent ID and PostgreSQL `host:port/database` as the live dashboard.
The summary below it shows when the file was **Exported**, the full
**Saved** ranges and the ranges you are **Viewing**. Only **Viewing**
changes as you zoom or reset. Times use your browser timezone. If the
two bounds have different UTC offsets, the summary shows both offsets.
Hover over any time in the summary for its exact UTC timestamp.

- Expand a category or use **Show All**. Use the expand button on a
  chart or table to focus on it. Select it again to return to the grid.
  Open title details, hover to inspect readings with crosshairs, change
  [series visibility](#series-visibility) and switch compact labels.
- [Drag across a plot](#drag-to-zoom) as often as needed. The file
  recalculates the charts together, including rankings and automatic
  units. A short interval can reveal individual samples within an
  interval mean. Categories opened later follow the same selection.
- Enter **Start** and **End** and select **Apply**, even on a dashboard
  with only tables. In a comparison, edit **Period A**. Both bounds must
  stay within **Saved**. Tables show the last reading through the selected
  end and its observation time, which may predate the start.
  Select a metric for the opening and closing readings
  and every stored reading after the start through the end, newest first
  in pages of 25. Use **View snapshot** to inspect a recorded operation.
- **Reset** restores all saved ranges. Reloading the file also restores
  the original display choices. The report never refreshes or contacts
  the installation.

### Compare two runs

In a [comparison report](#share-an-offline-report), each chart shows A on
the left and B on the right. Each plot has its own local timeline. Both
use the same Y scale, unit and colors for matching series. Expanding the
panel, changing series visibility or switching compact labels affects both plots.

Hover over either plot to move dashed crosshairs across all displayed
charts. The vertical guide tracks elapsed time. With starts of 11:00
and 09:00, **+35 min** lines up 11:35 in A with 09:35 in B. The horizontal
guide follows the pointer's relative height in each plot. Charts for
different metrics can have different scales.

The shared legend below both plots shows each series and its **A − B**
difference. Additive stacks also show **Total** for the visible series.
For example, 28 sessions in A and 16 in B give **+12**.
The legend shows a measured zero as **0** and an unavailable reading
as **—**. It also shows **—** for the difference when a reading is
missing or partial, or when comparing incompatible values such as an
interval mean and a single observation.

The **Series statistics** button stays visible below the grid as you
inspect either plot. Open it to see each period's summaries. Move out of
the plot to clear the crosshairs and readings.

Drag in A or B to zoom, or edit **Period A** and select **Apply**.
Every panel uses the same elapsed offsets from the two **Saved** starts,
including categories opened later. Check both ranges under **Viewing**.
Each period uses its own counter readings and table cutoff. Open a row in
B for B's history and operation snapshots, even if the two periods overlap.

### If the download fails

Two exports can run across all agents at once. Both periods of a comparison
share one slot, one preparation deadline and one finished file. The editor
sends up to 64 KiB of settings with a ten-second read deadline. The default
limits are **1 GB of finished HTML** and **30 minutes of preparation**.
See [Plan offline export capacity](dashboard.md#plan-offline-export-capacity)
before changing the limits.

| Message or symptom | What to check |
|---|---|
| HTML file exceeds `export.max_size` | Allow more bytes for the full file or choose a smaller interval. |
| Temporary chart data exceeds `export.max_size` | The compressed input before filtering is large. Check free space and increase the limit if appropriate. |
| Temporary storage unavailable | Check the dashboard service's temporary directory, permissions, free space and quotas. |
| Preparation exceeded `export.timeout` | Increase the preparation time and check proxy timeouts. |
| Agent timeout or incomplete history | Check the agent's availability, per-request timeout and support for the configured history endpoints. |
| One history input is too large to split | Inspect the affected source readings. A larger HTML allowance cannot make an indivisible agent response smaller. |
| Busy or oversized settings | Retry after another export finishes, or simplify large series selections for a settings error. |
| Source or OS host changed | Reload the dashboard and verify the current agent before trying again. |
| Interrupted transfer or damaged file | Retry the download and open the complete file in a supported browser. |

If either period fails, the dashboard offers no download. Opening the
file still requires browser memory for the HTML, compressed data, visible
charts and labels. Test the recipient's browser before sharing very large
reports. Closing categories delays drawing their panels, while the file
continues to contain all of their evidence.

## Read family status

On a [panel with a status metric](graphs.md#family-status), open the title
details for the most recent confirmed state through the selected end.
**Last reported** dates that report to the second in your browser's
timezone, including the UTC offset. Hover over the time for the exact UTC
timestamp, including any fractional seconds. It can
predate the chart, particularly when the agent stores only changes.
The timestamp stays fixed when you inspect another point.

For example, a chart ending at 12:05 can show **Successful empty snapshot**
from 12:00. A **Poll failed** marker at 12:06 appears only when you extend
the end to 12:06 or later. Earlier readings remain visible. An absent
database has no reading, while a measured zero remains inspectable.
When the agent confirms **Checksums disabled** and the period has no
measurements, the empty plot shows that reason. Earlier measurements and
the option to restore hidden series remain available. **Partial coverage
due to limited privileges** means the size query retained only the
readable subset.

**Required PostgreSQL extension missing**
means the agent confirmed at least one [required extension](metrics.md#require-postgresql-extensions)
was absent in the selected database. The job sent no measurement query
for that poll. Check the date and the [agent log](logging.md#check-extension-requirements)
to distinguish this from a permission error or a later successful poll.

An empty plot can still show a [version, role or poll decision](metrics.md#selection-and-poll-failures).
**No confirmed status** means the status was missing, unrecognized or
unreadable. A gap alone cannot establish a reason. To inspect the changes,
add the text metric to a [metric table](graphs.md#metric-tables).

## Read family omissions

In the title details of a [bounded family chart](graphs.md#family-omissions), **Peak omissions
per snapshot** shows the largest number of eligible members the query
excluded at any one observation in the selected range. For example, if
the opening count is 1 and changes to 0 at 12:05, the peak is 1. Zoom
to a period starting at 12:05 and the peak is 0 if it stays there.
Repeated polls with one omission still give a peak of 1.

- **Opening count unknown** means the first available count came after
  the range began. **Peak recorded omissions per snapshot · 0** stays
  informational on its own. The opening period remains unverified.
- **Omissions unknown** means no usable count was available. Check the
  gauge name and [history logs](logging.md#diagnose-an-agent-request).
  Try a shorter range if the gauge exhausted its page budget.
- **Peak omissions per snapshot · 0** means the query reported no
  exclusions due to its selection limit. Check [family status](#read-family-status)
  for limited privileges, failed polls or disabled features. A count can
  predate the plot when the agent only stores changes.

Hiding a series leaves the count unchanged. Rates, percentages and
[member totals](#read-a-member-total) still use only observed members.
Their tooltip can report partial coverage for other reasons such as resets.
Zoom, **Reset** and refresh read the count again in both views.

## Inspect a ranked family

Open the title details on a [ranked panel](graphs.md#rank-a-family)
to check the rule and any label filter. **Top 5 by max** means
the legend lists up to five series in descending order of their peaks
over the whole period. A peak can be higher than the displayed
interval mean. Check [peak omissions](#read-family-omissions) to see
whether the collector excluded members.

Hover to compare readings at a particular time. The same series stay
in the legend, even when one has a gap at that instant. Click a row
to isolate it or Ctrl+click (Cmd+click on macOS) to hide it. Hidden
members keep their places and colors. No replacement moves up.
Use **Show all series** if the selection leaves the plot empty.

Zoom, **Reset** and refresh verify the range again in both views.
A different table can enter the list as the period or observations
change. Its line follows its own readings, including any gaps. A new
counter needs its own baseline before it can show a rate or delta.

## Inspect metric history

To investigate a failover, find the [Server State table](graphs.md#metric-tables)
at the top of the example dashboard. Choose the **Dashboard** entry in
the panel's range menu. In **Dashboard range** choose **Custom**,
enter the incident's start and end in your browser's
timezone and select **Apply**. The new-tab icon opens the table separately.

In either view, hover over or focus the circled **i** beside the table
title. Click, tap or press **Enter** to keep the details open. Press
**Escape** to close them. The first line shows **As of** in your browser's
local time with its UTC offset. Any configured description appears below.
If the table is waiting for its first result, only the description is
available and tables without one have no button yet.

- **As of** is the cutoff for every row. **Value** shows the last reading
  saved at or before that instant. **Last updated** is the reading's own
  time. With [change filtering](metrics.md#save-only-changes), an unchanged
  version can predate the entire period.
- **Last updated** in the page header tracks [dashboard refreshes](#refresh-cadence).
  If a row says **Unavailable**, other rows can still load, but the table's
  last successful refresh time stays unchanged. `yama-web` also marks a row
  **Unavailable** if its `/latest` response body exceeds 32 MiB, even when
  the agent returns `200 OK`. [Check the response directly](api.md#read-the-latest-value)
  using the same metric and cutoff.
- A dash in **Value** means the source has no reading through the cutoff.
  **Empty string** and `0` are stored values. Focus or tap a shortened
  **Version** value to read it in full.

The table grows with its rows, including wrapped text and expanded values.
On the dashboard it can grow as tall as a chart with its legend closed.
In a separate tab it can use the available window height. Scroll inside
longer tables to see more rows while the column headings stay in view.

Click or tap **Role** or the history icon beside it under **Metric**.
With a keyboard, focus the metric and press **Enter** or **Space**.
The **Metric history** drawer opens on the right. Select **i** beside the
label to see the original name, `server_role`. Compare **At start** and
**At end** with **Stored readings**. Both ends can say `Replica` even if
the agent recorded `Master` in between.

The list includes every stored reading after the start through the exact
end, newest first, including repetitions. A reading at the start goes in
**At start** and is excluded from the list. Scroll through up to 25
readings per page. **Records 1–25** shows the positions on that page.
Use **Older** to go back and **Newer** to return. The dashboard requests
table history only when you open the drawer or change pages.

The drawer keeps the exact period it opened with, even if the table's
rolling range advances. Use **Close history**, press **Escape** or click
outside to return focus to the metric. Reopen it for the refreshed period.
A verified [source change](dashboard.md#source-context-and-shared-links)
clears the old readings and closes the drawer.

| Drawer message | What to check |
| --- | --- |
| No stored readings in this period. | The list is empty. An earlier value can still explain both endpoints. |
| This agent does not support metric history. | Check support for `/history`. Snapshots can still work through `/latest`. |
| History exceeds the response limit. | Try a shorter period. The [32 MiB limit](api.md#page-through-metric-history) includes both endpoint values. |
| History unavailable. | Check the [dashboard log](logging.md#diagnose-an-agent-request) and retry. A failed page request leaves the previous page visible. |

## Inspect operation snapshots

Open [Vacuum Progress](graphs.md#records-panels) in **Activity** or
in a separate tab. Each row shows one visible worker. Read `operation`
as the PID, `phase` as the current activity and `scanned` and `total`
as heap block counts. Scroll inside the table to see more rows and columns.

- **As of** in the details popup is the selected cutoff. **Recorded**
  is the last stored observation through that cutoff. It can predate the
  interval with [change filtering](metrics.md#save-only-changes). The
  page's **Last updated** tracks successful refreshes.
- **No records** means the query returned an empty set. **No data** means
  there is no retained observation through the cutoff. **Unavailable**
  indicates a failed read or invalid snapshot. A numeric `0` and **Empty
  string** are real values.
- Each successful poll that omits a worker removes that row. A failed
  poll cannot confirm completion. Check the recorded time and the
  [group log](logging.md#investigate-a-missing-sample).

Select **vacuum_progress** or its history icon, even when the table is
empty. In the [history drawer](#inspect-metric-history), choose **View
snapshot** at either endpoint or beside a stored time. The selected
snapshot opens below the list with its own headings. Select another
to replace it or the same one to close it. **Older** and **Newer** page
through observations, up to 25 per page. Refreshes leave the drawer's
period frozen. A source switch closes it.

## Read sampled thresholds

On a [chart with a sampled setting](graphs.md#sampled-thresholds), hover
over a horizontal span, tap it or focus it with the keyboard to read its
value. A step marks the timestamp of a new reading. The last known gauge
at or before the left edge applies until the next change. If retention or
a new metric leaves no opening reading, the line starts at its first
recorded value. A missing line can also mean an unavailable setting or a
failed read. Zero is a measurement.

For example, suppose the freeze limit was 200 million XIDs before noon
and the first 400 million reading arrived at 12:30. A noon to 13:00 chart
shows 200 million until 12:30 and 400 million from then on. Zooming to
12:40–12:50 still shows 400 million with no new writes. Steps show the
last recorded setting, even through a missed poll. A verified source
change invalidates the whole view.

## Display limits and averaging

At twelve hours and above, ticks include the local date. Charts draw
individual readings, rates or event counts through 3,000 distinct timestamps and 48,000
visible values per panel. When either limit is exceeded, the chart uses a
shared time grid and draws each series' arithmetic mean in each interval
by default. [Event counts](#read-event-counts) use sums. Two [housekeeping charts](self-monitoring.md#check-housekeeping)
use different summaries. Duration preserves the maximum and Space
Reclaimed sums each reason. Inspect the plot to see the interval bounds
and the operation used for each reading. A measured zero
counts as a reading. An interval without readings is a gap. The legend uses
values before grouping, and the vertical scale fits the values drawn.

Three hours of ten-second samples across three synchronized series fit as
1,080 time positions and 3,240 original values. Six hours of five-second
samples across the same series use 2,160 ten-second intervals showing 6,480
means. Visibility changes recalculate both budgets for the selected series.

## Read derived values

On a [derived chart](graphs.md#derived-values), the axis, inspection,
thresholds and legend share the result's scale. For example, an increase
of 5,000,000 bytes in five seconds gives **1.00 MB/s** on a fixed MB
rate chart with two decimals. The level chart for that counter still
shows accumulated MB. A negative signed change means the gauge fell
over the lookback.

With [automatic byte units](graphs.md#byte-units-and-precision),
**Database Size** can show a 2 TiB peak beside
a 16 MiB database. The smaller reading appears as **0.0000153 TiB**
even with two decimal places configured. Isolate it in the
[legend](#series-visibility) to see **16.00 MiB**. Restore both
databases to return to TiB. Measured zero stays zero and missing
readings stay missing.

With [automatic durations](graphs.md#duration-units),
a family of waits with peaks of 125,000 ms and 0.025 ms shares a minute
axis. Isolate the shorter wait to see **25 µs**. A 0.5 ms threshold now
reads **500 µs**. On **Checkpoint Write Time**, **1 s/s** means one second
of checkpoint writing per elapsed second. A counter reset leaves a gap.

With [automatic comparisons and stacks](graphs.md#automatic-units-for-comparisons-and-stacks),
two 600 ms readings at the same instant appear
as **600 ms** each in adjacent columns. In a stack they appear as
**0.6 s** each and reach **1.2 s** together. Isolate one layer and the
unit returns to ms. A 900 ms threshold moves from **0.9 s** to **900 ms**.
On a smoothed area, **0.6 (0.5) s** gives the reading followed by its
smoothed value. **— (0.5) s** marks an estimate without a reading.

Zooming past a spike can also change the unit. Refresh, **Reset** and
standalone views use the visible results in their own
period. Thresholds move to the new scale without
choosing it. On **Temporary File Throughput**, inspect the per-second total
for [partial coverage](#read-a-member-total) when a database resets.

For percentages, hover over a point to check coverage.
**Partial** means only compatible members contributed to the total.
For example, if one database resets while a second records nine hits
and one read, the chart shows **partial 90.00 %** at precision 2.
An interval with no eligible pairs or a zero denominator has no percentage.
**Current** shows a dash if the latest result is unknown. A measured zero
still contributes to the statistics.

If a family switches between gauges and counters, its derived chart
keeps the series controls available and withholds statistics. Select a
period with a consistent input type.

Dense charts average valid percentages or signed changes in each display
interval. The legend uses the individual results before display grouping
and rounding. Zoom to see a shorter period. Counter percentages need
two aligned readings inside it. A gauge change can use an earlier
baseline within its configured tolerance.

## Read event counts

On a [Deadlocks chart](graphs.md#event-counts), hover over a column to see
the actual start and end of the observation interval. The count appears at
the later time. The first reading in the selected range is a baseline.
A missed poll extends the next interval. A decrease, reset or invalid time
difference leaves a gap. An unchanged counter gives a measured **0**.

| Seconds into the selection | 0 | 5 | 15 | 20 | 25 |
| --- | --- | --- | --- | --- | --- |
| Stored counter | 7 | 8 | 10 | 0 | 0 |
| Events | — | 1 | 2 | — | 0 |

Zoom from second 15 to 25 and only the last zero remains. **Current**
requires a valid final pair. The legend summarizes the original valid
counts, including zeros.

A dense chart groups counts by their end times. Hover to see the display
interval bounds. A bucket containing the first two counts shows **sum 3**.
If it also includes the decrease, **partial sum 3** flags incomplete
coverage. Missing or returning family keys can also make their sums
partial. A bucket with no valid pair for a series has no reading for it.

### Read a member total

For a stored counter total marked `aggregate_only`, the title details
explain how increases in one member can hide another member's reset or
departure. This limitation applies to every period. The circled **i**
alone gives no evidence of a reset or membership change.

On a [member total](graphs.md#database-identity-and-totals), inspect
**Total** to see what the continuing counters recorded. Suppose A rises
from 100 to 130 after a reported reset, while B rises from 40 to 42.
The tooltip reads **partial 2**. If A then disappears and B stays at 42,
the next reading is **partial 0**. If neither member supplies a valid
pair, the chart leaves a gap and **Current** has no value.

A dense bucket keeps the warning as **partial sum** for event counts
or **partial mean** for rates. Each original total with at least one
valid contribution still counts in the legend statistics. Zoom in to
inspect individual intervals. The first snapshot inside the zoom sets
new baselines.

On a chart of individual databases, the legend and tooltip use the last
nonempty label in the selected window. After a rename, zooming into the
earlier period can bring back the old label. Hover over an expanded legend
row to see the identity when two databases have the same display name.

## Read stacked areas

Read a band's thickness as that series' plotted value and the top of the
stack as the sum of the plotted values. [Named areas](graphs.md#series-names-and-chart-types) follow
the configured list from the bottom. [Family areas](graphs.md#dynamic-families)
keep priority keys at the bottom followed by the other keys in UTF-8
order. A [grouped area](graphs.md#inherit-group-colors) keeps related
events together in shades of the source color. Read the grouped legend
and tooltip from top to bottom to follow the stack from bottom to top.
Changing values never reorders the bands. On a family stack,
a thin divider appears where similarly colored bands touch.
The plot, legend and tooltip keep the same colors through filtering
and zoom.

Straight edges join neighboring timestamps. For named series, each time
with a visible reading contributes a position. For families, each stored
snapshot contributes one. By default, if IO appears only at second 10 between
snapshots at 5 and 15, its band forms a triangle. Only the reading at 10
enters the tooltip and statistics. A lone timestamp remains inspectable
without extending the band outside the observed period.

Hover over a measured zero to read its value. An absent category has
no reading. A successful empty family snapshot shows **No observations**
when the range also contains categories. With empty results at seconds
10, 15 and 20, the stack reaches zero at 10 and can rise again from 20.
If every snapshot is empty, the panel shows **No categories observed**.
With no snapshots at all, it shows **No data in the selected period**.
A long delay between stored samples alone cannot tell you whether
collection failed or [unchanged readings were suppressed](graphs.md#plot-sparse-history).

On a [family rate chart](graphs.md#rates-by-database) or family event chart, the first snapshot
inside a zoom supplies baselines. Only later valid pairs produce readings.
When no visible key has a valid pair at a snapshot, the area breaks there.
An isolated positive value has a short vertical mark. A measured zero
remains inspectable. If the period contains keys but no valid visible
pairs, the chart shows **No data in the selected period**.

In a dense view, each layer uses its own observed interval mean or event sum. For
[counter rates](graphs.md#counter-rates), each counter's rate is calculated
first. Edges join adjacent occupied interval centers and extend to the
edges of the first and last intervals in each run. An interval without
readings leaves a gap. Zoom in for the original timestamps.

### Inspect smoothed values

With [area smoothing](graphs.md#area-smoothing) active, a tooltip such as
**CPU · 12 (8)** shows a recorded 12 and a plotted 8 at the same instant.
For a dense chart, **mean** identifies the original interval mean. A
rate such as **20.00/s (17.50/s)** gives both values per second. The
accessible reading includes the same pair. The legend keeps its original
statistics. Smoothing leaves collection, storage and the HTTP API unchanged.

The browser takes one centered weighted average per series after counter
calculation and interval aggregation. For five-second readings and a
30-second window, the weights are **1, 3, 5, 7, 5, 3, 1**. On the readings
4, 6, 8, 12, 7, 5, 4 this gives 8 at the center. Only available readings
contribute at an edge. As new data arrives, the most recent half-window
can change. Resizing recalculates from the original values without a
request. Zoom, changing the selection or opening a wider chart can all
change the window.

By default a missing series breaks its own average. A short-lived key may
still show a sharp spike. When membership changes, independently smoothed
bands can add up to more than any recorded total.

With [`smoothing_missing: zero`](graphs.md#smooth-a-changing-family), each
family band uses the same window. Suppose CPU records 5 in nine snapshots
five seconds apart. Only the middle snapshot also records Lock at 5. In
a 30-second window CPU stays at 5, and Lock contributes 1.4 in the middle
and 1 at the next snapshot.

| Reading | What happened |
| --- | --- |
| **Lock · 5 (1.4)** | The middle snapshot recorded 5. The plotted estimate is 1.4. |
| **Lock · — (1)** | The next snapshot had no Lock reading. The band shows an estimate of 1. |
| **Lock · 0 (1)** | If the next snapshot explicitly records zero, the estimate stays at 1 and the zero counts in the legend. |

With just one Lock reading, its minimum, maximum and mean all equal 5.
The legend shows a dash for **Current** when the latest snapshot omits
the key. Dense charts show a dash before an estimate when the key has no
interval mean. Accessible readings include the dash and estimate too.

In both modes, empty snapshots, snapshots with every key hidden, missing
intervals and visible stacks of all zeros cut the window. Counter resets
also break smoothing. In a family, a decrease or a reported reset removes
that key's rate for the affected pair. By default, the key's average
restarts even when adjacent intervals both have a mean. Other keys keep
their own windows. With `smoothing_missing: zero`, a visible reset cuts
the shared window on both sides of that snapshot or interval. Other
keys keep their readings, and no estimate fills the reset.

An all-zero stack stays at zero. A measured zero alongside a positive band
participates in the average. To investigate a threshold crossing, inspect
the original readings and narrow the period or set `smoothing_px: 0`.

Single values appear when smoothing is disabled, the plot cannot be
measured, or the window is no wider than the displayed cadence. The
cadence is the median positive spacing of raw positions or the full
interval width. Without enough positions to estimate it, the browser
keeps the base chart. Smoothing adds no timestamps. If estimates would
push a panel over 48,000 visible values or the result cannot be plotted
safely, the whole panel returns to its original readings or interval means.
The server SVG also keeps those values when JavaScript is unavailable.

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

Use **Dashboard** in the header to take the current panel settings back to
the same agent's dashboard in this tab. A focused zoom and its **Reset**
target apply only to this panel. Other open tabs keep their own settings.

## Chart units

A configured chart unit, such as `%` or `calls/second`, reads from bottom to top
beside the Y-axis numbers. Hover over a shortened unit to read the full text.
The caption applies to the entire chart. Outside [derived values](#read-derived-values),
numeric values, compact tick labels, rate suffixes, tooltips, legends and
thresholds keep their usual formatting.

## Compact Y-axis labels

Select the inward-arrows button labeled **Compact Y-axis labels** in a
panel header to shorten its Y-axis captions with suffixes such as **K**
for thousands and **M** for millions. A shaded background and outline
show when compact labels are active. The control defaults to off and
changes the captions immediately without fetching metric data.
Tooltips and legends keep full
decimal values. The selected time range, original readings and legend
summaries stay the same.

In a standalone stacked area chart, shorter labels can give the plot
more width. If that changes the [smoothing window](#inspect-smoothed-values),
the browser redraws the area from the original values and adjusts the
Y-axis scale if needed to fit the new profile.

The setting belongs to the panel and is saved in the URL as
`p.<graph name>.compact=1`. Switching it off removes that field. Reload,
browser history and links to individual charts restore the setting from
their URLs. Graph YAML requires no changes.

## Series visibility

The row below a dashboard plot shows the selected series in legend order
with their colors. If the names need more room, a count such as **+3**
shows how many are omitted. Widening the panel can reveal more names.

Select anywhere on this row, including a colored key or the chevron, to
open the full legend. Select it again to close it. You can also focus
the row and press **Enter** or **Space**. Each dashboard panel remembers this
choice through refreshes, range changes, zoom and **Reset**. Reloading
the dashboard closes all legends. Opening or closing a legend leaves the
series selection and shared link unchanged.

The legend lists **Series**, **Current**, **Min**, **Max** and **Mean**.
Each row uses the series color. A dash means the statistic is unavailable.
Each visible series has its own minimum, maximum and arithmetic mean for
the panel's selected period. These statistics use the original observations
before display averaging, even in a stack. Measured zeros count. Missing
observations are excluded. **Mean** normally shows two decimal places.
On derived charts, `precision` sets the number of places for all four statistics.
Automatic [byte](graphs.md#byte-units-and-precision) and
[duration](graphs.md#duration-units) scales use their own
default and keep extra digits when rounding would hide a nonzero value.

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
repeated URL fields such as `p.Database%20Transactions.series=database_stats.commits`
and `p.Database%20Transactions.series=database_stats.rollbacks`. Invalid names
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

Start inside the plot and drag with a desktop mouse. The band follows your
horizontal position even above or below the plot. Drag past either edge to
select the first or last instant shown. Move back toward the plot to adjust
the endpoint again. Release anywhere to apply the selected interval across
this agent's dashboard, or press **Escape** before release to cancel.
The band must span at least eight screen pixels inside the plot.

In the [sandbox dashboard](../sandbox/configs/graphs.yaml), select 14:05
to 14:12 on **Transaction Rate Total**. Compare **Transaction Rate by Database**,
**Wait Event Types** and **Wait Events** over those same seven minutes.

While zoomed, **Dashboard range** shows **Fixed period**. The individual
**Panel range** controls are disabled. Series choices, compact labels and
legends stay in effect. The dashboard keeps your chosen refresh cadence.
Both scheduled and manual refresh use the same fixed bounds. Closed
categories wait until you open them.

- **Narrow the interval** by dragging again on any chart. Use browser Back
  and Forward to revisit individual steps. On navigation, categories start
  closed as usual.
- **Restore all periods** with **Reset** in the header or on any chart.
  One click returns to the choices before the first drag, including each
  panel's own range. A restored rolling range ends at the new request time.
  If a calendar draft was open before that drag, Reset also brings it back
  on the same page. Reloading the page clears unsaved drafts.
- **Change the dashboard period** by choosing a preset or applying a valid
  custom period. Either ends zoom and restores individual overrides.
  Dragging with the calendar open updates its fields in place. If the
  calendar is closed, choose **Custom** to see the interval and
  pause polling. Editing one endpoint keeps the other's exact time.
  A preset hides the calendar and keeps the draft for the next time
  you open it.
- **Share the investigation** by copying the dashboard URL. The
  `zoom.from` and `zoom.to` fields record the selected instants alongside
  the original periods. Older frontends use the original periods.
- **Explore one chart** by opening its [own tab](#open-a-chart-in-its-own-tab).
  It starts at the selected interval. Further drags and **Reset** in that
  tab affect only that chart.

Each chart reuses complete original readings from the verified source when
available. A local redraw keeps the last successful fetch time. A chart
with only interval summaries or incomplete coverage requests the exact period.
Charts with sampled thresholds, [family status](#read-family-status),
[omission counts](#read-family-omissions), [ranked families](#inspect-a-ranked-family)
or [derived values](#read-derived-values)
fetch the required inputs together for each selection, zoom and **Reset**,
including in a separate tab.
As you narrow the window, each chart shows original values and timestamps
once it fits both [display limits](#display-limits-and-averaging). A covered
period without readings shows a no-data message.

## Refresh cadence

In the **Auto-refresh** repeat menu, choose Off, 5s, 10s, 30s, 1m or 5m.
Choose **Custom** to enter a whole number of minutes or hours such as
`15m` or `2h` (one minute through 24 hours). An invalid entry shows
an error and restores the configured interval.
`?refresh=30s` shares the cadence. Without a valid URL cadence, the dashboard
uses `refresh.interval` from `webui.yaml`. The interval defaults to `5s` when
the config omits it. Cadence changes replace the current history entry.

Scheduled updates and **Refresh** check connectivity and the metrics
source even when all categories are closed. **Off** stops both status
and panel polling. **Refresh** runs one update even while paused. Both
manual and scheduled updates refresh ungrouped panels and panels in open
categories. A standalone tab refreshes only its own panel. Relative ranges
advance to the current time and fixed ranges retain their bounds.

When you select **Refresh**, the arrows stay highlighted until the
connectivity check and all requested panels finish, even if a request
fails. Scheduled updates leave the icon unchanged. The arrows on **Refresh**
and the calendar's **Apply** button rotate while loading unless your device
requests reduced motion.

On the dashboard and standalone panel, **Last updated** follows the
refresh menu. Open **Connection details** for the full date and timezone.
The time shows the oldest successful update among the displayed panels.
After **Hide All**, it still tracks ungrouped panels. A dash means all configured
panels are in closed categories. **Awaiting data** means at least one
visible panel has yet to load successfully. Pausing preserves each panel's
update time.
If a panel fails to refresh, it keeps its last successful update time.
**Last updated** can still advance when another panel with older data
refreshes successfully.

**Last updated** tracks successful requests. Check the latest sample
time in the plot or [agent API](api.md#read-a-series) to confirm that the
agent is still collecting. A five-second dashboard refresh can show the
same ten-second sample twice.
