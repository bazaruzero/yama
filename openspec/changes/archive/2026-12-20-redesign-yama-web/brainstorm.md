# Choosing a visual direction for yama-web

**Visual decisions confirmed on 19 December 2026.** The maintainer chose
Fleet in Copper, the simplified Agents list with status icons, the
Inline header, Rows for scalar tables and the current chart and history
layouts. The two pages form one redesign. The review of the running
application will follow implementation.

The starting point on `main` was
`b4d63e3791e2cc9bfdc93c733946bab35e8aede4` (0.12.0).

## Which decisions apply?

Use the approved directory and dashboard sections below. The five
initial directions, palette comparison, tree and earlier status studies
record the alternatives. The final layout has no tree, layout picker,
sample controls, status presets or group health subtotals. The user
chose those last two removals explicitly. Keep the rest of the product
behavior, including paths through loading, failures and recovery that
the mockup does not exercise.

Both pages use the same graphite header and compact A5 chart
and YAMA wordmark. Place controls on one line when they fit. Keep tables
and charts on white, with restrained dividers and flat group rows. Use
color for readings and status. Keep time and action controls neutral.
Use the same light gray as Server State (`#faf8f4`) to highlight a data
row under the pointer throughout the interface, including Agents,
history and the chart legend. Preserve the colors of status and series
indicators.

## What makes the current dashboard hard to scan?

The maintainer wants a straightforward monitoring console for PostgreSQL
DBAs with all existing functions intact. The current interface repeats
warm backgrounds, rounded outlines and copper accents across the deployment
details, category bars, panels and controls. A section heading and a control
can draw as much attention as a threshold crossing. The chart legend
divider gives little indication of the statistics behind it.

The studies give priority to the verified database address, the time window
and the readings. They use alignment, type weight and fine dividers for
structure. A failed agent check has a distinct symbol and an accessible name.
The demo shows the same synthetic incident in each layout. Lock waits
rise near 14:09, commits per second fall and connection utilization
crosses the configured warning threshold. These concurrent observations
do not establish a cause.

## What can a DBA do most easily in each layout?

1. **Console** keeps the source, time controls and a short server state
   table above paired plots. It draws on the way
   [Percona PMM](https://docs.percona.com/percona-monitoring-and-management/3/reference/dashboards/dashboard-postgresql-instance-summary.html)
   organizes an instance summary and the connection and wait views in
   [pganalyze](https://pganalyze.com/docs/connections). It fits routine
   checks well. Comparing the same instant across columns takes more effort.
2. **Timeline** aligns full-width tracks and puts the series names and
   readings beside each track. The time selection in
   [Oracle Enterprise Manager Cloud Control](https://docs.oracle.com/en/database/oracle/oracle-database/21/tdppt/monitoring-real-time-database-performance.html)
   and the [Grafana shared crosshair](https://grafana.com/docs/grafana/latest/visualizations/dashboards/build-dashboards/modify-dashboard-settings/)
   informed this direction. A shared guide would apply only to matching
   periods. It is a candidate addition. A long dashboard needs more scrolling.
3. **Fleet** keeps a collapsible tree of configured agents next to the
   current database. [AWS Database Insights](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Database-Insights-Fleet-Health-Dashboard.html)
   separates the fleet overview from the investigation of an instance.
   Here the directory still owns availability checks. The tree would
   navigate by configured ID without polling every agent. It speeds up
   switching targets at the expense of plot width.
4. **Night Shift** pairs dense plots with current readings in a dark
   workspace. [Okmeter's PostgreSQL examples](https://okmeter.io/i/integrations/postgresql-monitoring)
   show the value of comparing related signals such as disk writes and
   checkpoints. This direction favors a continuous overview. Custom
   series and threshold colors need special attention on a dark surface.
5. **Report** places a chart and its numerical legend in the same row,
   using the original warm identity and full logo.
   [Grafana's table legends](https://grafana.com/docs/grafana/latest/visualizations/panels-visualizations/configure-legend/)
   illustrate how to inspect and isolate series. Values are easier to
   compare across columns. Fewer plots fit in a viewport with legends open.

## How should Fleet look?

The maintainer wants a distinct YAMA identity. We compared three palettes
before working through the directory and the agent dashboard.
The studies use the same Fleet layout, sample data and controls. The
original blue Fleet study remains available as a reference.

| Study | Navigation | Workspace | Primary action | Selection |
| --- | --- | --- | --- | --- |
| Copper | Warm graphite `#2B2725` | `#F1F0EC` | `#97451C` | Copper edge on dark brown |
| Patina | Deep teal `#123D3D` | `#EEF3F1` | `#096662` | Copper edge on muted teal |
| Limestone | Pale stone `#ECE8DE` | `#F4F3F0` | `#653F61` | Plum block within a light tree |

**Selected direction.** Keep `#493B30` from the earlier coffee palette
for agent links. Use `#C56D3A` for the lower band in the
[YAMA mark](../../../../logo/README.md) and a darker copper for primary
actions. White text has a contrast ratio of 6.6 to 1 on `#97451C` and
3.73 to 1 on the lighter copper. The early study used a light copper marker in its proposed tree.
White plot surfaces leave room for the series and threshold lines.

All three studies keep the same status labels, shapes and colors. The
series preview can switch between suggested colors and examples from
`sandbox/graphs.yaml` with existing defaults. Configured series colors
and thresholds must retain their meaning under the chosen palette.
The comparison controls are for design review only.

## Agents directory study

The directory answers three questions. Which agent should I open?
Did its API respond with a valid source? Which PostgreSQL address did
it report, and is that address current or remembered?

The maintainer typically monitors more than 50 agents and sometimes
hundreds. The main sample has 100 agents in 26 groups. A second sample
has 500 agents in 66 groups. These are test cases for the presentation.
They imply no new connection limits, polling rates or backend load tests.

### Approved Agents directory

The maintainer approved the simplified full-width table with one header
and chose the Icons study without visible UP and DOWN labels. Use this
section as the reference for the directory. Earlier studies below record
the alternatives considered.

- Put the logo, Agents title, search, environment and group selectors,
  frontend address, last completed check and actions in one graphite bar.
  Use neutral control text and icons. Let the fields wrap on narrow screens.
- Remove the All, UP and DOWN status presets. Keep the per-agent status
  and its sortable column. Keep the environment and group filters,
  multi-term search and the distinction between clearing search and
  resetting the full selection.
- Place the expand or collapse action immediately before Refresh. Both
  are icon buttons with accessible names and hover labels. Change the
  chevrons and accessible name when the action changes.
- Each group heading shows its name and matching agent count in
  parentheses. Remove per-group UP and DOWN totals.
- Center a green circled check for UP and a red circled cross for DOWN
  under Agent status. Keep the status names available to screen readers
  and on hover. Use a gray dashed circle for Checking.
  The icons report the outcome of the agent API check.
- For a failed check with a remembered source, use a muted address and
  a history icon. Show the last successful verification date and time
  on hover, keyboard focus or tap. Omit the separate Last known line.
  Show Unavailable when the agent has no verified source. Keep
  dashboard navigation separate from inspecting
  the verification time.
- Use a full-width white table, warm gray group rows and fine horizontal
  rules. Keep desktop rows at least 35 px high. Place short descriptions
  beside the agent name where space allows. Stack the description below
  it at smaller widths. Pair the icon and name on phones, then label the
  environment, endpoint and source. Keep sorting available on phones.
- Keep the compact YAMA mark and wordmark, 54 px desktop graphite header,
  neutral controls, coffee-colored agent links and the copper chart band. Use
  the same header and table treatment on the agent dashboard where relevant.
- Keep groups closed on first entry. The preview opens Analytics and
  Billing to show the available, unavailable and remembered source cases.
  Preserve the sort direction, disclosure state and filters during checks.

The status presets and group health counts were part of the existing
directory contract. The maintainer explicitly requested their removal.
Reflect both changes, the icon labels and the presentation of source
verification time in the specification and tests.

### Earlier alternatives for the directory

The following comparisons are historical. The approved directory above
supersedes them.

#### Previous simplified study

The maintainer found the first detailed study too elaborate. The new
study uses a single full-width directory. The compact graphite header
holds the YAMA mark, title, Web UI address, last check and Refresh.
There is one search and filter row. Group names expand in place. The
directory has no duplicate tree, layout picker or density control.
This study left the dashboard tree undecided. The final navigation
decision removes it from both screens.

Show the sort arrow only on the active column. Use plain status text
and reserve red for DOWN. Keep Last known with its timestamp and
Unavailable visible. Remove the row tint, edge stripe and repeating
icons. Preserve the five sortable columns, keyboard access, filter
counts, disclosure choices, narrow layouts and all existing links.

The following notes describe the earlier comparison. Its navigation,
status decorations and measurements apply only to those prototypes.

#### Earlier navigation and search study

Use the graphite sidebar as an index of the configured fleet. Selecting
a group name scopes the directory to that group. Its chevron discloses
links to individual agents. The group selector and the sidebar reflect
the same selection. All agents clears the group scope. Environment,
status and search remain independent. The tree can close to free space
for long addresses and opens as a drawer on narrow screens.

Keep one directory search, with the existing `/` shortcut. Combine
case-insensitive terms across names, descriptions, environments, groups,
agent endpoints and reported sources. Editing filters reveals matches.
Clear search only removes the query. Clear filters restores the previous
group disclosures. Sidebar counts describe configuration. The status
filter counts reflect search, group and environment before status is
applied. The totals on each group describe its matching rows.
Highlight matching terms in the results. Keep the filter bar and column
headers visible during long desktop scrolls when height permits. Keep
the group index independently scrollable.

#### Which table structure works best?

1. **One table** shares a sticky header across all groups. This is the
   recommended study for comparing several expanded groups. A single
   heading row saves space and aligns addresses. Implementation would
   need to retain native disclosure and agent links without JavaScript.
2. **By group** repeats the headings in each open section. Individual
   groups have clearer boundaries and the layout is closer to the
   current native disclosure structure. Comparing many small groups
   takes more vertical space.

Both retain the sortable column order Agent, Environment, Agent endpoint,
Agent status and Metrics source. Sort within groups. The narrow layout
pairs status with the agent link and labels the remaining fields below.
Keep the sort selector available when the table headings are hidden.
Long addresses wrap and remain selectable.

**Earlier comparison.** Use compact rows with the shared header.
Keep the description beside the ID when space permits. Otherwise move it
below the ID. Let long descriptions and source timestamps increase the
row height. Counts below are complete agent rows visible before scrolling
in Chrome, with all groups expanded and the preview controls hidden.
These measurements depend on the samples, text size and viewport.

| Agents | Viewport | One table, compact | One table, regular | By group, compact | By group, regular |
| --- | --- | --- | --- | --- | --- |
| 100 | 1366 × 768 | 11 | 8 | 10 | 7 |
| 500 | 1366 × 768 | 11 | 8 | 10 | 7 |
| 100 | 1920 × 1080 | 19 | 13 | 15 | 11 |
| 500 | 1920 × 1080 | 20 | 13 | 15 | 11 |

#### Availability and error states

Keep the Web UI address and the last completed check together. Use a
dash until the first pass completes. Only a manual refresh replaces the
button label with arrows. Keep the previous time until the pass finishes.
No interval or countdown control belongs in the directory.

Combine a green circle with UP, a red diamond with DOWN and an outline
with Checking. Explain the API check on demand near the page title.
Mark failed rows with a thin red edge and a light tint. Keep the last
verified address and its success time explicitly labeled Last known.
Show Unavailable if no verified address exists. Keep all agent links
usable, including when checks are pending or have failed. A dashboard
still verifies its source before loading metric history.

The review opens two groups in a synthetic working example. First visit
starts with all groups closed. Further examples cover pending checks,
failures, an empty result, long labels and smaller fleets. In the
500-agent sample, searching for `eu west` and selecting DOWN isolates
two cases, a source with no verified address and one with a previous
successful check. The sample checks, density and layout switches and
links into the earlier dashboard study are local simulations. They do
not change the product defaults.

## Approved agent dashboard

**Navigation decision, 19 December 2026.** The maintainer chose the
Agents directory as the only place to switch agents. An always-visible
tree took width from both plots. A collapsible tree preserved plot width
when closed but duplicated the directory. Drop both trees, including the
one in the early Fleet study. Give the full width to the current agent.
Keep the agent ID visible and link back to Agents from the header.

### Approved Inline header

The maintainer chose Inline over Columns and Source first. Keep the
agent ID next to the Agents link. Place the verified PostgreSQL address
directly after the vertical divider, without a database icon. Keep the
information button after the address. It opens connection details,
including the agent and Web UI endpoints.

The range selector shows the clock and the selected duration, such as
`15m`. The adjacent selector shows a repeat icon and the refresh interval
or Off. Label the custom option **Custom** in both menus. The range
editor still takes start and end times. The refresh editor still takes
a duration. Keep the Last updated timestamp and the manual refresh
action separate. Size both selectors to fit their values. Center the
selected text between equal margins for the icon and arrow. Center all
options in each open menu, including Custom.

Aim for a 54 px header like Agents. As space runs out, reduce the
address from 14 to 12 px and the agent ID from 15 to 13 px.
Allow long addresses to wrap at natural breaks. Give the address its
own row on narrow screens. Keep the complete value available.

### Selected Server State layout

The maintainer selected **Rows** on 19 December 2026. Use one metric per
row in configuration order. Keep the stored time visible in the right
column and open history from the metric. The comparison controls stay
out of the dashboard.

The sandbox table contains Role and Version. Both are stored only on
change. Show the snapshot cutoff on the first line of the Details popover.
Preserve each stored timestamp even if it predates the selected period.
The dashboard refresh time describes a different event.

- **Rows** uses the full width for Metric, Value and Last updated with
  a fixed heading row. It accommodates long values and gives readers
  one column of timestamps to compare.
- **Pairs** places two readings on each line in configuration order.
  Each entry includes its label, value, timestamp and history action.
  Stack the entries for narrow screens and long values.
- **Summary** places the first two readings in the title row. The
  disclosure opens the full table with timestamps and additional rows.
  This gives plots the most space at the cost of another action to
  compare stored times.

The layout selector and expanded sample are prototype controls only.
The expanded sample uses a long version string and ten more scalar
readings drawn from the synthetic chart data. Keep tables driven by
configuration. Do not assume that a particular metric or label exists.
Retain the existing desktop column proportions of 27%, 50% and 23%.
On narrow displays let timestamps wrap between the date and the time
and keep the complete value readable.

### Chart legend control

Keep the series keys under each plot and use a chevron alone for the
legend control. The full row still opens the series statistics. Give
the button an accessible name and expose its expanded state.

### Panel layout and history

The example uses the panel order, table, category names and threshold
settings from `sandbox/graphs.yaml` with synthetic observations for
`billing-primary`. It shows one possible configuration. Keep the layout
driven by the operator's graphs, including installations without tables,
categories or descriptions.

- Use the Inline header described above. The last update is the oldest
  success among visible panels. Service endpoints are available through
  the information button. The period and refresh cadence selectors precede
  the category expansion and manual refresh buttons.
- Show ungrouped panels first. The example starts with Server State.
  The maintainer chose Details during review. Move the cutoff into the
  existing information popover next to each table title. This keeps
  the header short for live and fixed periods and avoids a second icon.
  Each row keeps its stored timestamp. Open the fixed-period history
  drawer from a metric name.
  The sample role changes twice even though the start and end values match.
  Show the identifier on demand, the selected bounds, the value and
  stored time at each bound and the recorded readings, newest first.
  Retain Newer and Older paging for longer histories.
- Use the same flat disclosure rows as Agents for Activity and Vacuum.
  The example opens Activity for visual comparison. Preserve closed
  categories on entry in the product, independent disclosure, on-demand
  loading, reuse of cached data and the behavior of ungrouped panels.
- Arrange charts in two equal columns with fine separators, one column
  on narrow screens. Keep the plot area aligned between panels. Keep
  descriptions, period overrides, compact axis captions and links to
  standalone panels in the panel header. Keep Reset available during zoom
  and when a panel has its own fixed period.
- Use a short row of color keys below each chart. Limit the visible keys
  to the space available and show how many more there are. The whole
  row opens the detailed series table with Current, Min, Max and Mean.
  Preserve selection, configured colors, units, dynamic series, grouped
  waits, thresholds and synchronized drag zoom across charts and tables.

The study simulates refresh, navigation and metric values locally. It
does not test transport, collection, rendering accuracy, all graph types,
source changes or every error state. The example has only two role changes
and fits on one history page. Keep the existing full paging contract.

## What must remain possible?

- Find and sort agents, combine search with environment and group filters,
  expand groups, open unavailable agents and distinguish Checking, UP,
  DOWN and a remembered source with its verification time. UP describes
  the API check. It says nothing about the freshness of observations.
- Identify the agent and web endpoints, agent ID and verified database.
  Keep source changes, blocked links, failures and recovery visible.
  Preserve the distinction between Last check, Last updated, the table
  cutoff and the timestamp of a stored reading.
- Keep configured panel order, ungrouped panels, independent categories,
  existing closed defaults, on-demand loads, cached results and refresh
  rules. The studies start with selected groups open for comparison.
- Preserve global and per-panel periods, custom local times, manual and
  automatic refresh, synchronized drag zoom and Reset, standalone tabs,
  bookmarks and browser navigation.
- Retain configured colors, thresholds, units, compact axes, descriptions,
  inspection, rates, all chart types, series selection and statistics,
  including dynamic families. Keep empty, unavailable and zero distinct.
- Keep tables and on-demand history with fixed bounds, source ownership,
  paging and keyboard dismissal. Support narrow layouts, long values,
  keyboard focus, reduced motion and existing no-script fallbacks.

The [web-dashboard specification](../../../specs/web-dashboard/spec.md)
needs revised presentation rules for the compact brand, control row,
deployment details, directory, category bars, panel headers, scalar
tables, manual load indicators and legends. Use the approved A5 artwork in the
page header, browser tab and repository heading.

No changes to collection, storage, metric semantics, API, YAML, CLI,
embedded asset delivery or diagnostics in either binary are proposed.
The studies simulate data and interactions outside the product. Browser
checks on the studies give no evidence of product feature parity.

The mockup's expanded examples are for comparison. Initial directory
groups and graph categories remain collapsed. A standalone chart still
shows its complete legend. The production calendar, precision and
source checks remain authoritative even where a preview simplifies them.

## Branding after maintainer review

The maintainer chose A5 from the chart studies. Two flowing chart bands
suggest monitored values even at tab size. Use the horizontal wordmark
in the header and the symbol alone on a graphite tile in the tab. The
GitHub version expands YAMA to Yet Another Monitoring Agent. Switch the
foreground to suit the reader’s light or dark theme.
