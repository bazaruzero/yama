## MODIFIED Requirements

### Requirement: Built-in self-monitoring dashboard
An enabled agent SHALL offer an icon link to /agents/{id}/self-monitoring with an accessible View hint. Disabled, Unavailable and Unsupported SHALL have distinct non-navigating hints. Use only the existing directory check and keep browser requests on the frontend origin. Use the selected agent's client and dashboard diagnostic rules. No web settings define this page.

#### Scenario: Mixed deployment
- **WHEN** a check returns an enabled header, a disabled header, fails, or returns no header
- **THEN** the directory respectively offers View, Disabled, Unavailable or Unsupported without an extra agent call

#### Scenario: Live housekeeping
- **WHEN** a user views an agent with housekeeping status
- **THEN** show enabled state, last check and cleanup times, reason, space reclaimed, removed segment count, duration and last safe error independent of the selected chart period
- **AND** missing status on earlier agents leaves the rest of the overview usable

#### Scenario: Inspect a running agent
- **WHEN** the page opens
- **THEN** it shows identity, version, commit, PID, start time, uptime, configured jobs, sampling interval, last success, connection and retry details, and a collapsible table of current failed jobs
- **AND** all nine categories are closed and no chart history is loaded

### Requirement: Fixed self-monitoring charts
The page SHALL provide exactly 34 charts in nine categories with English descriptions covering sources, units, calculations, relationships and limitations. Preserve normal dashboard controls, default range and refresh, standalone charts, visibility, legend and zoom. Only open categories request history. Indicate unavailable measurements and plot launch markers with local time and build identity and PostgreSQL outage bands.

#### Scenario: Inspect resources
- **WHEN** resource categories open
- **THEN** Process CPU shows user, system and total at three decimals for one logical CPU and host share
- **AND** Process Memory shows RSS with anonymous, file and shared portions and swap, allocated/live/goal/released heap and allocation rate
- **AND** Process I/O separates disk bytes including cancelled writes, logical bytes, system calls and block operations with read and write directions

#### Scenario: Diagnose collection
- **WHEN** collection categories open
- **THEN** Metrics Collection shows throughput, errors and health including suspended jobs
- **AND** Collection Performance shows average and maximum query, collection and queue wait durations, running and pending averages and peaks with worker limit and acquired/idle/total/max connections
- **AND** PostgreSQL Connectivity shows availability and retry counts per interval

#### Scenario: Investigate capacity
- **WHEN** Storage and Runtime Diagnostics open
- **THEN** Badger Disk Usage shows allocated SST, Value log, Memtable WAL, Other and Total plus dashed Retention limit and Cleanup target guides for the effective size policy
- **AND** Badger Storage Growth shows net change per hour after one hour of measurements in the current run
- **AND** Badger Logical Size by Source separately plots self-monitoring, each recorded PostgreSQL target labeled by host, port and database, and any unassigned legacy data, with automatic byte units and an explanation of the difference from disk usage
- **AND** Filesystem Space shows volume total, used and available and Filesystem Utilization shows percent used with 80% and 90% thresholds
- **AND** each description explains the scope, units, calculation and how to interpret the readings
- **AND** runtime shows goroutines and OS threads, automatic and forced GC rates, pause time per second, context switches, page faults and open descriptors with soft limit

#### Scenario: Inspect housekeeping
- **WHEN** the Housekeeping category opens
- **THEN** Housekeeping Duration shows Check and Rotation in time units, Housekeeping Space Reclaimed shows grouped Age, Size and Age and size columns in byte units, Badger Segments shows Active, Closed and Pending removal, and Badger Retention Depth compares Configured retention and Available history in days
- **AND** when reducing plot detail, take the maximum duration and sum reclaimed values for each displayed interval
- **AND** keep launch and outage context, unit selection, zoom, filters and correct no-data states and preserve original disk measurements on older agents

### Requirement: Chart presentation and inspection
Named-series graphs in standard mode and dynamic family graphs configured for lines SHALL render smooth lines with translucent gradient fills. Dashed size guides in Badger Disk Usage SHALL have no area fill. Each fill SHALL follow its series' line within each continuous run. Charts SHALL use rounded value ticks and a horizontal grid. Legend chips SHALL retain each series' identity and color. In raw mode a pointer over the plot SHALL reveal the nearest plotted sample timestamp with a crosshair and list the visible readings recorded at that exact timestamp. In interval mode inspection SHALL identify the interval under the pointer, label each displayed value with the series' interval statistic (mean by default, max for Housekeeping Duration and sum for Housekeeping Space Reclaimed) and show the interval's start and end in browser-local time with UTC fallback. The accessible description SHALL distinguish an interval statistic from a raw timestamp and reading. An empty interval SHALL offer no observed values. The chart SHALL highlight the matching legend entries. A single reading SHALL use the existing series and value format. Readings SHALL remain accessible to assistive technology.

On the dashboard and standalone chart, hovering over an inspectable sample or interval SHALL show a horizontal guide across the plotting area at the pointer's actual height. The guide SHALL match the vertical guide's color, stroke width and dash pattern. The vertical guide SHALL align with the sample timestamp or interval midpoint. Both guides SHALL end at the plot boundaries and clear when the pointer leaves plot inspection, enters an empty interval or begins drag zoom. Both guides SHALL use the current plot geometry after resize, refresh and redraw. The guides SHALL allow the existing inspection of readings and configured thresholds.

When a graph sets `transparency`, the percentage SHALL set the opacity of its plotted line strokes, solid column and stack fills, and sample marks, using each series' configured or palette color. This applies to named lines, single and adjacent named columns, named stacked columns, named stacked areas, dynamic lines, dynamic stacked areas, and dynamic stacked columns. Line fills SHALL fade from their series color to zero opacity at the baseline. Their default peak opacity SHALL be 18% for one visible series or 9% for several. A configured `transparency` percentage SHALL multiply that peak opacity. At `0`, the data marks SHALL remain invisible during inspection. Axes, grid, crosshair, controls, legend, tooltip, and reported readings SHALL retain their normal presentation. Column highlighting SHALL respect an explicit opacity, and a graph with the field omitted SHALL use 100% opacity on stacked areas and retain other chart types' existing appearance at rest and during inspection. Opacity SHALL be consistent on the dashboard and in the standalone chart across refresh, selection changes, and local or fetched redraws.

For a graph with columns and `transparency: 100`, the frontend SHALL keep the panel background and grid from showing through sustained bands of densely spaced marks at both raw and interval resolution. The interior of a solid band of one series SHALL show its base color at the rendered screen scale. Neighboring painted segments that share a screen pixel SHALL composite without the chart background in their shared interior. A spacing gap of less than one physical display pixel between the painted edges of adjacent columns SHALL qualify for dense paint even when both columns are individually wider than a pixel. The frontend SHALL keep distinct columns and spacing visible where the display can resolve them. Gaps with enough screen space to be seen SHALL reveal the background and grid. This treatment SHALL apply to paint only and preserve each plotted observation, its position, its series, its height, and its inspection at both resolutions. It SHALL follow resizing, refresh, series visibility changes and both local and fetched zoom on the dashboard and standalone chart. Configured threshold lines and the hover crosshair SHALL continue to paint above the data.

#### Scenario: Move vertically within one sample
- **WHEN** the pointer moves straight up or down between two visible series within one sample time
- **THEN** the horizontal dashed guide moves across the plot at the pointer level
- **AND** the vertical guide and the measured values in the tooltip stay at the inspected sample

#### Scenario: Leave the inspection area
- **WHEN** the pointer moves to an empty interval, onto an axis or legend, or out of the chart
- **THEN** both guides disappear
- **AND** scrolling from the portion of a scrollable tooltip outside the plot keeps its readings available and the guides hidden

#### Scenario: Start a drag at a threshold
- **WHEN** the pointer inspects a sample at a configured threshold and starts a drag
- **THEN** hover can show readings and threshold details together before the drag
- **AND** both guides clear during selection and follow the zoomed plot when inspection resumes

#### Scenario: Resize or refresh a chart with the pointer still inside
- **WHEN** resize or refresh leaves a stationary pointer over an inspectable part of a chart
- **THEN** the horizontal guide stays at the pointer level and spans the current plot width, and the vertical guide aligns to the time selected by the current plot

#### Scenario: Dense window
- **WHEN** a panel displays 360 samples
- **THEN** its raw curve is continuous without per-sample dots and the operator can inspect an individual reading

#### Scenario: Refresh during inspection
- **WHEN** a successful refresh arrives with the pointer stationary inside the plot
- **THEN** the chart updates and inspection continues at the pointer without a flash

#### Scenario: Several selected readings share one timestamp
- **WHEN** several visible series have plotted readings at the timestamp under the pointer
- **THEN** one tooltip lists those readings in legend order with their series colors
- **AND** the highlighted entries update when the viewer filters series or hovers at a different timestamp

#### Scenario: Empty series
- **WHEN** an earlier configured series has no points
- **THEN** the remaining lines retain their configured palette positions and the legend identifies the empty series

#### Scenario: Collection begins late in the display window
- **WHEN** the earliest raw sample is in the latter half of the one-hour window and the chart fits the drawing limits
- **THEN** the chart identifies the leading interval without readings, plots observations at their actual times, and keeps the current value easy to distinguish from the minimum and maximum

#### Scenario: Graph-local column intensity
- **WHEN** two graphs show the same series in columns and only one sets `transparency: 100`
- **THEN** that graph shows fully opaque columns in their base colors and the other retains its standard 70% opacity at rest and 100% opacity while inspected

#### Scenario: Wide and narrow columns use the same solid color
- **WHEN** a graph with `transparency: 100` shows a continuous band of Lock readings in columns narrower than a display pixel, either from original readings or interval means
- **THEN** an interior portion of the band paints in the Lock color across the horizontal grid and beside it
- **AND** after zooming so the spacing is visible, the Lock columns appear individually in the same color

#### Scenario: Drag zoom leaves a gap smaller than a pixel

- **WHEN** an operator drags to a 24-minute window of two-second readings on a wide opaque column chart, with column centers roughly 2.4 display pixels apart and spacing between their edges below one display pixel
- **THEN** the Lock band covers the grid in its occupied interior, including between neighboring columns that cannot be clearly separated at that width
- **AND** this holds when the zoom reuses raw readings and when it fetches a raw selection from an averaged view
- **AND** a closer zoom exposes individually spaced columns when their gaps fit the display

#### Scenario: Occupied and unoccupied parts of a dense stack
- **WHEN** a dense column view with `transparency: 100` contains a stretch with no Lock segment and a separate interval with no readings
- **THEN** that stretch shows the other recorded segments up to their total and the empty interval shows the grid and background
- **AND** inspection distinguishes a recorded zero from an absent series and preserves the displayed timestamps or interval bounds

#### Scenario: Fully transparent data remains inspectable
- **WHEN** a graph with readings sets `transparency: 0` and the operator inspects a timestamp
- **THEN** the data marks stay invisible while the crosshair, legend, and tooltip show the usual inspection and readings

#### Scenario: Partial opacity survives redrawing
- **WHEN** a graph sets `transparency: 50` and is opened on the dashboard or in a standalone chart
- **THEN** its line strokes, solid bar and stack fills, or sample marks render at 50% opacity through refresh and zoom
- **AND** a named or dynamic line gradient peaks at 4.5% with several visible series and 9% when only one is visible

#### Scenario: Inspect an interval

- **WHEN** a user inspects a ten-second averaged interval on a dashboard or standalone chart
- **THEN** the tooltip and accessible chart information identify both interval bounds and the observed means in the series' colors and units
- **AND** a source reading can be inspected at its individual timestamp when the user zooms to raw detail

### Requirement: Dense and long-range chart display
For every dashboard or standalone time-series panel the web frontend SHALL choose raw or interval detail automatically for the effective inclusive bounds and current visibility. This SHALL apply to named lines, single and adjacent columns, named stacked columns, named stacked areas, dynamic lines, dynamic stacked areas and dynamic stacked columns. The raw limits SHALL be 3,000 distinct time positions and 48,000 observed values per panel. Named series SHALL share the union of visible sample times. Dynamic series SHALL share the source snapshot times, including successful empty snapshots. Each present visible value, including zero, counts once. Hidden values and absent readings SHALL consume no value slots.

A nonempty valid range within both inclusive limits SHALL retain every original value at its recorded time. Crossing either limit SHALL use interval means within both limits except for Housekeeping Duration and Housekeeping Space Reclaimed, which preserve maxima and sums respectively. Stacked areas MAY smooth the displayed profile at that resolution as defined below. The chart type, series identities, colors, order or dynamic ranking, threshold lines and opacity settings SHALL apply at both resolutions. The axis SHALL fit the displayed values or visible stack totals with the usual baseline, headroom and thresholds. Range legends SHALL use original observations over the effective window. Windows of twelve hours or longer SHALL include the local calendar date on axis labels. A range with more than 48,000 distinct visible identities with readings, even after combining all times, SHALL offer a selection-size message and usable series controls.

#### Scenario: The original three-hour wait chart fits

- **WHEN** a three-hour Wait Event Types panel contains 1,080 ten-second timestamps with three readings per timestamp and Lock alternating between zero and one
- **THEN** the panel draws the original 1,080 time positions with all 3,240 values available for inspection

#### Scenario: Full day of second-resolution readings

- **WHEN** a viewer selects a full day containing 86,400 readings on an ordinary named line
- **THEN** the line plots interval means across the day within both limits with date-aware ticks and interval inspection, and its range legend uses all original readings

#### Scenario: Exact limits and the first extra timestamp

- **WHEN** 16 visible series each have one reading at the same 3,000 timestamps
- **THEN** all 48,000 readings are drawn raw
- **AND** a single ordinary visible series with 3,001 distinct timestamps selects interval means even though it contains only 3,001 values

#### Scenario: First extra value at an existing time

- **WHEN** a seventeenth visible series adds one reading at an existing time to the 3,000-timestamp, 48,000-value panel
- **THEN** the 48,001 values select interval means even though the timestamp count is still 3,000
- **AND** hiding the added series restores raw resolution

#### Scenario: Uneven cadence across named series

- **WHEN** two named series have 1,600 readings each at disjoint times, or share all 1,600 timestamps
- **THEN** the disjoint selection averages 3,200 time positions and the synchronous selection draws all originals at 1,600 positions

### Requirement: Interval means on time-series charts
In interval mode the web frontend SHALL divide the selected period into consecutive equal-duration intervals shared by all visible series, with a final interval clipped to the selection. It SHALL choose a width that fits both the time-position and plotted-value limits, and widen it when needed. On fixed bounds the same input SHALL produce the same intervals. Every original observation SHALL contribute to exactly one interval. An observation on an internal boundary SHALL belong to the following interval and one at the inclusive selection end SHALL belong to the last interval.

For each series or category the base interval value SHALL be the arithmetic mean of its own recorded values in that interval, including measured zeros, except that Housekeeping Duration SHALL use the maximum and Housekeeping Space Reclaimed SHALL sum observed reductions for each reason. Missing series or snapshots SHALL NOT insert a zero or disqualify observations from their peers. A rate graph SHALL average valid calculated rates. Other counter graphs SHALL average cumulative readings in their original displayed unit. The data marks and inspection SHALL use those per-series values and interval bounds alongside configured threshold inspection, subject to the stacked area display filter. Each occupied interval SHALL have one base line, column or stack value per observed visible series. A wholly unobserved interval SHALL remain a gap. Lines SHALL NOT interpolate across missing series intervals. Areas SHALL join adjacent occupied interval centers linearly. In the base profile a missing layer SHALL taper to zero thickness without adding a reading. A stack SHALL NOT bridge a wholly unobserved interval. Range statistics SHALL weight original observations independently of interval sizes and sample counts.

#### Scenario: Six hours of five-second collection

- **WHEN** three synchronous series have 4,320 timestamps from the start of a six-hour window through five seconds before its end
- **THEN** ten-second intervals draw 2,160 positions, each averaging two readings per series, for 6,480 visible values
- **AND** zooming to a fifteen-minute selection containing 180 timestamps shows those original 540 readings at their recorded times

#### Scenario: Missing values and explicit zeros

- **WHEN** an interval contains CPU values 0, 2 and 4 and IO is absent, zero and 8 at the same three times
- **THEN** a named stacked column contains a CPU segment of 2 and an IO segment of 4, with a total height of 6
- **AND** a following interval with no observations is a gap, while an observed all-zero interval has an inspectable zero

#### Scenario: Different numbers of readings

- **WHEN** one interval contains three readings of 2 and another contains one reading of 10
- **THEN** the plot shows means of 2 and 10 and the range legend shows a mean of 4

#### Scenario: Exact window and interval boundaries

- **WHEN** an averaged view contains a series with readings of 1 at the selected start, 5 at the boundary between two intervals and 9 at the selected end
- **THEN** the first interval has a mean of 1 and the second a mean of 7, including the end sample once

#### Scenario: Independent value budget

- **WHEN** the initial grid fits the time-position limit and contains more than 48,000 occupied series-interval pairs
- **THEN** wider common intervals reduce the plotted values to at most 48,000, and the resulting means reflect original sample counts across merged intervals

#### Scenario: Summarize housekeeping events

- **WHEN** an interval includes checks lasting 2 and 6 ms and recorded reductions of 2 and 6 MiB for age
- **THEN** show and identify a maximum of 6 ms and a sum of 8 MiB in interval inspection and accessible labels
- **AND** retain the original sample statistics in the legend

### Requirement: Panel-local drag zoom
A desktop mouse drag starting inside a chart plot SHALL select a fixed sub-period. On the dashboard it SHALL initiate shared zoom. On a standalone chart it SHALL remain local to that chart. Each displayed chart SHALL independently reuse loaded original samples without a request when every visible series has explicit complete coverage of the selected inclusive period. Completeness SHALL identify the interval for which all original samples were loaded; the first and last sample timestamps alone SHALL NOT establish it. Summarized intervals SHALL NOT establish original coverage. If any visible series lacks verified complete originals for the selected bounds, including when only interval summaries are available, the panel SHALL fetch the exact inclusive period through the existing frontend path.

Each local or fetched zoom SHALL re-evaluate both drawing limits on the original data in its own selected bounds. A selection within both limits SHALL use raw timestamp and value inspection. A still-dense selection SHALL compute the applicable means, maxima or sums from its own original observations at the appropriate interval width. The scale SHALL fit the displayed values and the legend SHALL use original measurements. A completely covered period with zero readings SHALL show the usual no-data state without fetching. A local redraw SHALL preserve the last successful fetch timestamp. Reset SHALL restore the original range and fetch it unless a dynamic panel can restore a fixed period from complete verified original coverage. Manual and automatic refresh SHALL continue retrieving data for the currently selected bounds.

While a drag is active the selection SHALL extend from its fixed starting point to the current horizontal pointer position, limited to the left and right edges of the plot. Vertical movement SHALL have no effect. The endpoint SHALL follow the pointer again as soon as its horizontal position returns within the plot. Releasing the mouse button anywhere during a valid drag SHALL apply the indicated period once. A release beyond an edge SHALL use the exact start or end of the displayed time range.

The selected bounds SHALL persist in the URL and browser history. The underlying panel selections and series visibility SHALL remain intact. Selections narrower than eight horizontal screen pixels within the plot, cancelled gestures and gestures starting outside the plot SHALL leave the view unchanged. Escape SHALL cancel an active drag. A refresh SHALL NOT replace the plot during a gesture, and a superseded response SHALL NOT overwrite a completed local zoom.

#### Scenario: Precise drill-down
- **WHEN** a viewer drags over five minutes within a day of second-resolution readings
- **THEN** that panel renders the selected five-minute fixed period with all approximately 300 readings and its re-fitted vertical scale

#### Scenario: Complete hour reused without polling
- **WHEN** polling is paused and a viewer selects five minutes within an hour for which all visible series have complete original samples
- **THEN** that panel redraws without making any network requests of its own, the same scale and summaries as rendering those original samples for the selected bounds, and hover identifies the original sample time and value
- **AND** the selected bounds create one history entry while underlying range preferences and series selections remain intact

#### Scenario: Incomplete visible series
- **WHEN** any visible series offers only interval summaries or has partial, unknown, missing or invalid original coverage for the selection
- **THEN** the panel fetches the selected period instead of inventing missing observations or mixing local and fetched series

#### Scenario: Covered empty period
- **WHEN** every visible series has complete coverage of the selected period but none has a reading in it
- **THEN** the panel shows the usual no-data state without a request and retains the last successful fetch timestamp

#### Scenario: Repeated local zoom
- **WHEN** a viewer makes another valid selection inside the original loaded coverage without an intervening fetch
- **THEN** the panel can reuse that source response again and includes only the original observations within the new inclusive bounds

#### Scenario: Inclusive original readings
- **WHEN** a complete selection contains readings exactly at its bounds, including sub-millisecond timestamps or multiple readings at one instant
- **THEN** local rendering retains those original readings and computes summaries without rounding timestamp comparisons to milliseconds

#### Scenario: Reset and history
- **WHEN** the viewer resets a zoomed standalone panel
- **THEN** the panel returns to its prior range at the appropriate detail, evaluating a restored rolling range at the new request time, and Back can restore the zoomed period
- **AND** a dynamic panel can restore a fixed period locally when its complete original snapshots still cover those bounds

#### Scenario: Refresh after local zoom
- **WHEN** a manual or scheduled refresh follows a local zoom
- **THEN** the panel fetches the selected fixed bounds and a successful response updates its observations and successful fetch timestamp normally
- **AND** the local redraw itself did not advance that timestamp

#### Scenario: Zoom while refreshing
- **WHEN** a zoomed panel refreshes in a non-UTC browser
- **THEN** it retains fixed bounds, correct local-time labels and hover inspection

#### Scenario: Superseded response
- **WHEN** a viewer completes an eligible local zoom while an older panel request is interrupted
- **THEN** the older response cannot replace the zoomed chart or cause an additional immediate fetch

#### Scenario: Select through the final instant
- **WHEN** a viewer starts a drag inside a dashboard plot, moves beyond its right edge and holds the button
- **THEN** the selection remains visible up to that edge without changing the period or URL
- **AND** releasing there after selecting at least eight pixels zooms the dashboard through the exact end of the originating plot

#### Scenario: Select from the first instant
- **WHEN** a viewer drags left by at least eight pixels inside a standalone plot and releases past its left edge
- **THEN** the chart alone zooms from its exact displayed start to the instant where the drag began

#### Scenario: Return from the edge
- **WHEN** a viewer drags beyond an edge, moves back horizontally over the time range and releases above or below the plot with a valid selection
- **THEN** the endpoint follows the returning pointer and the applied period ends at the selected horizontal position on that side of the starting point

#### Scenario: Cancelled gesture
- **WHEN** the viewer presses Escape before release, starts outside the plot or selects fewer than eight pixels within the plot even after moving far beyond an edge
- **THEN** no selection remains after release and the panel, URL and history remain unchanged

#### Scenario: Wide, narrower and raw on the same graph

- **WHEN** an operator with refresh Off selects successively smaller periods of a dense chart, then resets it
- **THEN** each still-dense selection uses interval summaries, the first selection within both limits shows every original timestamp and value, and Reset fetches the prior range at its own resolution
- **AND** selection, source, chart type and paused polling are preserved on the dashboard and in the standalone view

#### Scenario: Zoom with disk guides

- **WHEN** the browser has complete original Badger Disk Usage readings and size guides for a narrower selection
- **THEN** zoom locally and preserve the dashed lines, series colors and gaps between launches
