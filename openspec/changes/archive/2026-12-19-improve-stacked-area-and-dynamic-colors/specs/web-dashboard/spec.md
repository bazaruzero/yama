## MODIFIED Requirements

### Requirement: Dashboard page from graphs config
The system SHALL serve an HTML dashboard for each configured agent at `/agents/{id}/` on the configured listen address, with one titled panel per configured graph in the ungrouped grid or its category, in file order within each grid. A table SHALL display one ordered scalar snapshot with optional on-demand history. In chart format a named metric graph SHALL render one line per referenced series by default and one stack in configuration order for an explicit area. With columns selected, a named multi group SHALL render stacked columns, and other named series SHALL render side-by-side columns on a common zero baseline. Chart series SHALL share a common absolute Y axis. A chart panel SHALL use the configured series order, identify each named series in its legend with its available current value and per-series range statistics regardless of the number of visible series, and render only one panel for any size of series list. A dynamic family graph SHALL render stacked areas by default and stacked columns when selected. The configured display SHALL apply to first display, focused chart tab, refreshed panels, and browser-local redraws.

Each panel with a nonblank configured `description` SHALL show a circled **i** button immediately after the title on the dashboard and in the standalone chart view. The description SHALL start hidden. Omitted, empty, and whitespace-only descriptions SHALL use the same compact header without the button. The popover SHALL show the configured text and its line breaks as plain text, retain the plot position, and keep the text readable in narrow views.

Hover or keyboard focus SHALL preview the description. A user SHALL be able to move the pointer onto the preview without dismissing it. Click, tap, or keyboard activation SHALL keep the description open. Repeated activation, Escape, or an outside click or tap SHALL dismiss it until a fresh interaction. Escape SHALL preserve focus on the trigger or return it there from the description. Opening another graph's description SHALL close the previous one. The button SHALL have an accessible name identifying the graph and expose its expanded state and association with the description.

Showing or hiding the description SHALL preserve the applied chart state, URL and plotted data. A panel body refresh SHALL preserve the header and its open description. The configured text SHALL be available when chart data or the agent is unavailable.
When the trigger leaves the viewport, a pinned description SHALL become hidden and resume when the trigger returns, provided it has not been dismissed. If focus was in the description when it becomes hidden, focus SHALL return to the trigger without scrolling the page.

Each named chart series SHALL use its configured `color_hex` within its graph when supplied. Otherwise it SHALL use the fixed repeating palette at its position in the full configured list, including positions occupied by hidden, overridden, or empty series. Its line and translucent gradient, area, column, legend marker, and tooltip marker SHALL use the same base color. Different graphs MAY use different overrides for the same series. The effective color SHALL persist through refresh, visibility changes, zoom, and history navigation. Dynamic category colors SHALL use automatic contrasting assignment unless a family area inherits group shades.

The dashboard SHALL retain the light warm theme, at most two panels per row, and one panel per row on narrow screens. The frontend SHALL serve all assets itself and start even when the agent is unreachable.

#### Scenario: Dashboard renders all configured panels
- **WHEN** the graphs config defines three grouped graphs and the browser opens that agent’s dashboard
- **THEN** the page shows collapsed categories and opening them exposes all three panels, each with its configured title and a description control if it has description text

#### Scenario: Preview and keep a graph description open
- **WHEN** the operator hovers over the circled i next to the graph title and moves the pointer onto the description
- **THEN** the text stays visible until the operator moves away or dismisses it
- **AND** activating the button first keeps the description available after moving the pointer away

#### Scenario: Keyboard and touch controls
- **WHEN** the operator focuses the button with the keyboard or taps it
- **THEN** keyboard focus previews the text and Enter or Space keeps it open, while the first tap directly keeps it open
- **AND** a repeat activation, Escape, or an outside tap or click dismisses it without reopening from the same pointer or focus position

#### Scenario: Descriptions belong to individual panels
- **WHEN** two graphs provide different descriptions and a third omits the field or supplies it blank
- **THEN** opening either description displays only that graph's text and the third graph has no button or reserved description row

#### Scenario: Description in a narrow standalone view
- **WHEN** a standalone chart has a long multiline description with characters such as `<` and `&`
- **THEN** its popup wraps and scrolls as needed and displays those characters and line breaks as configured
- **AND** the open description survives a body refresh and using it preserves the applied URL and chart data

#### Scenario: Description while the agent is unreachable
- **WHEN** the frontend renders a panel with a description and cannot reach the agent
- **THEN** the operator can open the configured description from the panel header

#### Scenario: Scrolling away from a pinned description
- **WHEN** the operator pins a graph description and scrolls until its button is outside the viewport
- **THEN** the popover becomes hidden until the graph's button returns to view or the operator dismisses the description

#### Scenario: Multi-series graph renders one panel
- **WHEN** a graph references three series without overrides and data exists for all of them
- **THEN** the dashboard renders one panel containing three differently colored lines with the name, current value, minimum, maximum and mean for each series

#### Scenario: Partial no-data series in a multi-series panel
- **WHEN** a graph references two series and only one has data points in the display window
- **THEN** the panel renders the line for the series with data, the per-series legend names both series, and other panels are unaffected

#### Scenario: Named readings in a column panel
- **WHEN** a column panel outside a named multi group contains two named readings at the same timestamp
- **THEN** it draws two adjacent columns at that timestamp, each extending from zero to its own value
- **AND** a timestamp containing just one of the series shows only that observed value

#### Scenario: Colors follow their named entries
- **WHEN** commits are configured as green and rollbacks as red and their list entries are reordered
- **THEN** the commits and rollbacks elements and markers retain their configured colors

#### Scenario: Uncolored series keeps its palette position
- **WHEN** the first of two configured series has a custom color and the second has no override
- **THEN** the second uses the second palette color even when the first is hidden or has no data

#### Scenario: Colors persist in chart views
- **WHEN** a viewer zooms locally, zooms using fetched data, refreshes, restores chart history, or opens the focused chart tab
- **THEN** each visible series uses the same color for its plot geometry and markers

#### Scenario: Assets served locally
- **WHEN** the dashboard page is loaded in a browser
- **THEN** all styles and scripts are fetched from the frontend's own origin and no external host is contacted

#### Scenario: Frontend starts with agent down
- **WHEN** the frontend is started while the agent is unreachable
- **THEN** the frontend starts, serves the dashboard page, and shows the backend-unreachable state instead of failing to start

#### Scenario: Listen port already in use
- **WHEN** the configured listen address is already bound by another process at startup
- **THEN** the frontend exits with a non-zero status and an error naming the address

### Requirement: Chart presentation and inspection
Named-series graphs in standard mode and dynamic family graphs configured for lines SHALL render smooth lines with translucent gradient fills. Each fill SHALL follow its series' line within each continuous run. Charts SHALL use rounded value ticks and a horizontal grid. Legend chips SHALL retain each series' identity and color. In raw mode a pointer over the plot SHALL reveal the nearest plotted sample timestamp with a crosshair and list the visible readings recorded at that exact timestamp. In interval mode inspection SHALL identify the interval under the pointer, label each displayed value as its series' mean and show the interval's start and end in browser-local time with UTC fallback. The accessible description SHALL distinguish an interval mean from a raw timestamp and reading. An empty interval SHALL offer no observed values. The chart SHALL highlight the matching legend entries. A single reading SHALL use the existing series and value format. Readings SHALL remain accessible to assistive technology.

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
For every dashboard or standalone time-series panel the web frontend SHALL choose raw or averaged detail automatically for the effective inclusive bounds and current visibility. This SHALL apply to named lines, single and adjacent columns, named stacked columns, named stacked areas, dynamic lines, dynamic stacked areas and dynamic stacked columns. The raw limits SHALL be 3,000 distinct time positions and 48,000 observed values per panel. Named series SHALL share the union of visible sample times. Dynamic series SHALL share the source snapshot times, including successful empty snapshots. Each present visible value, including zero, counts once. Hidden values and absent readings SHALL consume no value slots.

A nonempty valid range within both inclusive limits SHALL retain every original value at its recorded time. Crossing either limit SHALL use interval means within both limits. Stacked areas MAY smooth the displayed profile at that resolution as defined below. The chart type, series identities, colors, order or dynamic ranking, threshold lines and opacity settings SHALL apply at both resolutions. The axis SHALL fit the displayed values or visible stack totals with the usual baseline, headroom and thresholds. Range legends SHALL use original observations over the effective window. Windows of twelve hours or longer SHALL include the local calendar date on axis labels. A range with more than 48,000 distinct visible identities with readings, even after combining all times, SHALL offer a selection-size message and usable series controls.

#### Scenario: The original three-hour wait chart fits

- **WHEN** a three-hour Wait Event Types panel contains 1,080 ten-second timestamps with three readings per timestamp and Lock alternating between zero and one
- **THEN** the panel draws the original 1,080 time positions with all 3,240 values available for inspection

#### Scenario: Full day of second-resolution readings

- **WHEN** a viewer selects a full day containing 86,400 readings on a named line
- **THEN** the line plots interval means across the day within both limits with date-aware ticks and interval inspection, and its range legend uses all original readings

#### Scenario: Exact limits and the first extra timestamp

- **WHEN** 16 visible series each have one reading at the same 3,000 timestamps
- **THEN** all 48,000 readings are drawn raw
- **AND** a single visible series with 3,001 distinct timestamps selects interval means even though it contains only 3,001 values

#### Scenario: First extra value at an existing time

- **WHEN** a seventeenth visible series adds one reading at an existing time to the 3,000-timestamp, 48,000-value panel
- **THEN** the 48,001 values select interval means even though the timestamp count is still 3,000
- **AND** hiding the added series restores raw resolution

#### Scenario: Uneven cadence across named series

- **WHEN** two named series have 1,600 readings each at disjoint times, or share all 1,600 timestamps
- **THEN** the disjoint selection averages 3,200 time positions and the synchronous selection draws all originals at 1,600 positions

### Requirement: Interval means on time-series charts
In interval mode the web frontend SHALL divide the selected period into consecutive equal-duration intervals shared by all visible series, with a final interval clipped to the selection. It SHALL choose a width that fits both the time-position and plotted-value limits, and widen it when needed. On fixed bounds the same input SHALL produce the same intervals. Every original observation SHALL contribute to exactly one interval. An observation on an internal boundary SHALL belong to the following interval and one at the inclusive selection end SHALL belong to the last interval.

For each series or category the base interval value SHALL be the arithmetic mean of its own recorded values in that interval, including measured zeros. Missing series or snapshots SHALL NOT insert a zero or disqualify observations from their peers. A rate graph SHALL average valid calculated rates. Other counter graphs SHALL average cumulative readings in their original displayed unit. The data marks and inspection SHALL use those per-series means and interval bounds alongside configured threshold inspection, subject to the stacked area display filter. Each occupied interval SHALL have one base line, column or stack value per observed visible series. A wholly unobserved interval SHALL remain a gap. Lines SHALL NOT interpolate across missing series intervals. Areas SHALL join adjacent occupied interval centers linearly. In the base profile a missing layer SHALL taper to zero thickness without adding a reading. A stack SHALL NOT bridge a wholly unobserved interval. Range statistics SHALL weight original observations independently of interval sizes and sample counts.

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

### Requirement: Stacked dynamic family observations
Dynamic stacks SHALL use verified snapshots in the effective range. At each timestamp sum only present visible readings. Stacked columns SHALL rank values in descending order from bottom to top, breaking ties by ascending exact UTF-8 key. Areas SHALL follow the configured inherited group order when enabled. Other areas SHALL use configured priorities from bottom to top followed by all remaining exact UTF-8 keys in ascending order. Missing priorities SHALL reserve no space. Hiding, restoring and changing values SHALL preserve the relative area order. In raw mode each successful empty snapshot SHALL end the area at zero thickness and supply no column. A recorded zero SHALL remain inspectable without a painted column segment or an area point marker. Inspection SHALL identify original timestamps and observations and distinguish any smoothed value.

In interval mode the stacked column SHALL rank visible categories by their separate observed means with the same tie rule. The area SHALL keep its raw layer order. It SHALL omit a category whose interval has no measurements from the base data. A wholly empty interval SHALL be a gap. Interval inspection SHALL report the bounds and category means. In both modes the legend SHALL include every category observed in the verified range. A category SHALL show a current value only if present in the latest successful snapshot, including a measured zero. Range statistics SHALL include explicit zeros and exclude absent measurements.

The stack SHALL support non-negative observations of one base type in the selected range. The panel SHALL explain a mixed observed base type, a negative visible sample or a non-finite observed or displayed stack total. It SHALL distinguish no snapshots, successful snapshots without categories, and no selected categories. Valid dense histories within the representable category count SHALL use the common interval rule.

#### Scenario: Counts determine each column's order
- **WHEN** a raw sample reports Lock equal to 10, IO equal to 5, and CPU equal to 3
- **THEN** its stacked column shows Lock at the bottom, IO next, and CPU at the top
- **AND** hovering within the painted Lock band identifies Lock and reports 10
- **AND** a later column orders its categories by its own readings and retains their colors

#### Scenario: Category disappears and returns
- **WHEN** a raw chart with default missing-member behavior shows Lock at 8 at T1, absent at T2 and at 4 at T3
- **THEN** its layer breaks at T2 and inspection offers its own measured values only at its observed times

#### Scenario: A lower layer disappears while the stack remains active
- **WHEN** a lower category disappears between two visible raw snapshots on a stacked area chart with default missing-member behavior
- **THEN** the lower category tapers to zero at the second snapshot and the other layers retain their own thicknesses
- **AND** inspection supplies no reading for the missing category at the second snapshot

#### Scenario: Empty snapshot is a gap and zero is inspectable
- **WHEN** a raw chart contains a successful empty snapshot followed by a snapshot with CPU equal to zero
- **THEN** the empty result has no observations, the measured zero remains inspectable without a painted column segment or area marker, and absent legend categories have no current value displayed

#### Scenario: Stable history through changing membership
- **WHEN** a family reorders rows, adds a category or stops returning one
- **THEN** previously observed categories keep their identities and colors, and they remain in the legend while their history is in range

#### Scenario: Wait categories on both sides of a band
- **WHEN** the `wait_activity` chart includes `Client` and `Lock` with `LWLock` between them
- **THEN** each category has a distinct color in its band and legend, and local zoom keeps those colors

#### Scenario: Signed sample or cumulative value
- **WHEN** a selected family contains a negative visible reading or contains non-negative cumulative counters
- **THEN** the panel explains the negative-value case and shows cumulative levels at raw or interval-mean resolution

#### Scenario: Range spans a base type change
- **WHEN** the selected range contains nonempty gauge and counter snapshots for the family
- **THEN** the panel explains the type change and a period with one observed base type renders normally

#### Scenario: Dense activity has changing membership
- **WHEN** a dynamic family with changing membership exceeds either drawing limit
- **THEN** the configured area or column graph uses common intervals, preserves category colors, and draws each category's observed mean within those bounds

#### Scenario: Composition spike with a constant total
- **WHEN** two visible categories have readings 0 and 10 at the first instant and 10 and 0 at the second, with both instants in the same averaged interval
- **THEN** the interval draws two mean layers of 5, and a raw zoom distinguishes the two original instants

#### Scenario: Category ranking within an interval
- **WHEN** two observed categories have equal interval means
- **THEN** columns break ties by ascending exact UTF-8 category key, areas keep their configured order and inspection identifies each category's own mean

#### Scenario: Latest snapshot has no reading for a category
- **WHEN** a category was observed earlier in the selected period and is absent from the latest successful snapshot
- **THEN** its legend entry displays the name, color, visibility control, and range statistics
- **AND** the enhanced legend table shows a dash in the Current cell
- **AND** the server-rendered fallback without scripting omits the current-value element and any placeholder

#### Scenario: Latest successful snapshot is empty
- **WHEN** the selected range ends on a successful empty snapshot after earlier observations
- **THEN** the legend retains the observed categories and their range statistics with no current values

### Requirement: Horizontal threshold lines
For a graph that renders a plot with thresholds, the shared Y axis SHALL include the visible data and each configured value while preserving existing tick rounding, column baselines and headroom for data. For stacks, the visible data bounds SHALL account for the total height of the visible segments. Each threshold SHALL extend across the plot at the corresponding Y value with its configured or default color and line style. Its paint SHALL be independent of graph transparency and series colors. At rest, the line SHALL be the sole visual representation of each threshold. Series legend entries and summaries SHALL reflect observations. An empty threshold list SHALL use the ordinary chart scale, and empty or unavailable ranges SHALL use the corresponding panel message.

Hovering near a threshold anywhere along its span SHALL show its label and numeric value, or just its value if unlabeled, near the pointer. A dashed gap SHALL support inspection. The tooltip SHALL display label content as plain text, fit the viewport and dismiss its threshold detail when the pointer leaves the line. At a shared location, the tooltip SHALL make the threshold and sample readings available together. Keyboard focus and touch SHALL provide access to threshold details. Escape SHALL dismiss the detail. Tapping elsewhere SHALL dismiss the touch detail. Thresholds SHALL allow ordinary drag zoom through their line locations.

These behaviors SHALL apply to named lines, named single and adjacent columns, named stacked columns, named stacked areas, and dynamic lines, stacked areas and stacked columns in the dashboard and standalone chart. Thresholds SHALL follow the plotted geometry after refresh, series visibility changes, browser-local and fetched redraws, and resizing.

#### Scenario: Quiet period below both limits
- **WHEN** a graph with a peak of 91 has thresholds at 80 and 95 and is zoomed into an interval with readings from 36 to 42
- **THEN** both lines remain visible and the legend reports the actual range and its summaries

#### Scenario: Inspect a dashed threshold
- **WHEN** the pointer is over the gap of a dashed line labeled Warning at 80
- **THEN** the tooltip shows Warning and 80 and the operator can inspect a sample at that location
- **AND** the threshold detail clears when the pointer moves away

#### Scenario: Thresholds with transparent data
- **WHEN** a panel with `transparency: 0` has drawable data and a configured threshold
- **THEN** the threshold retains its color and the original samples remain inspectable

#### Scenario: Zero observations and empty range
- **WHEN** the graph initially has recorded zeros and then changes to an interval without data
- **THEN** the threshold is visible on the initial plot and the empty interval shows the ordinary no-data state

### Requirement: Display labels for named chart series

A graph with two or more configured named series SHALL use the part after the last dot as each series' display label when all configured series have a nonempty suffix and the same nonempty parent before their last dot. Matching SHALL be case-sensitive and labels SHALL preserve the suffix text. Eligibility SHALL use the full configured list, including hidden, empty, and unavailable series. Other named graphs SHALL display their configured names. Dynamic family graphs SHALL display the recorded category names.

The legend, sample tooltip, and accessible reading and legend descriptions SHALL use the same display label across line, adjacent column, stacked area and stacked column charts, for original readings and interval means. This SHALL apply on the dashboard and standalone chart on initial render, refresh, series selection, local redraw, and fetched zoom. Fetching data, selecting series, and sharing URLs SHALL use the full configured names.

#### Scenario: Grouped transactions and wait types

- **WHEN** the Transactions line graph uses `tx.total` and `tx.commits` and Wait Event Types stacks `wet.CPU` and `wet.IO`
- **THEN** their legends and reading descriptions show `total`, `commits`, `CPU`, and `IO`, preserving the case

#### Scenario: Isolating a series

- **WHEN** the operator isolates `tx.total` in the Transactions graph and opens the standalone chart from its link
- **THEN** the active series and the dimmed legend rows keep their short labels and the full name `tx.total` selects the same series in the shared URL

#### Scenario: Different metric groups and single-series graphs

- **WHEN** a graph mixes `tx.total` with `io.total` or with a plain `total`, or a graph configures a single named series `tx.total`
- **THEN** each legend and reading uses its full name

#### Scenario: Dotted parents and dynamic categories

- **WHEN** a named panel uses `db.stats.CPU` and `db.stats.IO` and a dynamic panel reports the keys `db.stats.CPU` and `db.stats.IO`
- **THEN** the named panel shows `CPU` and `IO` while the dynamic panel shows both keys in full

#### Scenario: Sparse data and redrawing an interval

- **WHEN** only one series in a configured named group has readings, the graph refreshes, and the operator zooms from aggregated intervals into individual samples
- **THEN** the tooltip and accessible sample descriptions identify the series by the same short label at both resolutions and any available legend rows use their configured group's short labels

### Requirement: Per-panel compact Y-axis view
Each dashboard and standalone panel SHALL have a default-off square compact-label toggle with a centered inward-arrow icon before the Reset/new-tab pair. It SHALL use the existing orange active styling when enabled, without a checkmark or reserved checkmark space, and provide an accessible pressed state, English name/tooltip and keyboard operation. Each panel SHALL be independent. There SHALL be no new graph configuration fields, unit captions or unit conversion.

Exactly one `p.<graph name>.compact=1` value SHALL enable the mode; absence, invalid or repeated values SHALL disable it. Toggling Off SHALL remove that parameter. The selected mode SHALL survive reload, history and copied/new-tab URLs, with unrelated panel state excluded from the selected chart's link. Existing raw-query and exact-name behavior SHALL remain intact.

Changing mode SHALL update the current captions and view history without a metric request or change to cadence, selected period, series, source coverage, samples or legend values. The domain and paths SHALL remain unchanged unless the new plot width selects a different smoothing window for a stacked area. In that case the browser SHALL recalculate the area profile from the original values and adjust the vertical scale only as needed to fit the new profile. Existing interrupted-request recovery remains valid when cancelling an invalidated drag. The choice SHALL persist through no-data/error states, successful refreshes, pending responses and local zoom. Exact raw tick values SHALL remain available independently of visible captions and accessible when abbreviated.

Compact captions SHALL use decimal K/M/B/T suffixes at 10^3/10^6/10^9/10^12, with fractions below 1000 retained in decimal form and zero normalized to 0. Signs SHALL be preserved. Initial scaled precision SHALL be at most two fractional digits, with half-away-from-zero rounding, trimmed zeroes and suffix promotion. Common precision SHALL increase as needed to distinguish neighboring distinct ticks; round-trip fallback SHALL prevent unresolved collisions. Values at 10^15 and above SHALL use canonical scientific captions. Go and browser renderers SHALL agree, including threshold and negative cases. Caption fitting in standalone pages SHALL use raw values and preserve usable hover/zoom geometry.

#### Scenario: Independent default-off controls
- **WHEN** two graphs display identical data and only one toggle is activated
- **THEN** only that graph has orange active styling and compact captions; the other retains current display and state

#### Scenario: Zero, fractions, signs and thresholds
- **WHEN** ticks include 0, 0.25, 999.5, 1000, 12000 and -12000
- **THEN** compact captions include 0, 0.25, 999.5, 1K, 12K and -12K respectively

#### Scenario: Rounding and distinguishable neighbors
- **WHEN** scaled captions round across a suffix boundary or large neighboring ticks initially collide
- **THEN** suffix promotion and additional precision retain meaningful distinct labels; 1125 displays 1.13K and 1000000/1000001 remain distinguishable

#### Scenario: Immediate display-only action
- **WHEN** an operator toggles a paused chart, including a dense chart without reusable sample arrays
- **THEN** captions, active styling and its URL update without browser/agent metric requests, while original readings, selection, cadence and summaries remain unchanged
- **AND** the chart keeps its paths and domain unless the plot width changes the smoothing window

#### Scenario: Compact labels widen a smoothed area plot
- **WHEN** compact labels widen a standalone stacked area plot from 770 to 840 CSS pixels with five-second readings over 30 minutes and default smoothing
- **THEN** the smoothing window changes from 30 to 20 seconds and the browser redraws the area from the original readings
- **AND** the vertical scale adjusts if needed while the selected range and legend summaries remain unchanged

#### Scenario: Reload, history and native chart links
- **WHEN** compact state is selected and the view is reloaded, restored through history, copied or opened using the native chart link
- **THEN** that URL restores its selected mode and exact panel identity, with no mode inherited from unrelated panels

#### Scenario: Pending response and local zoom
- **WHEN** mode changes while a response is pending, or a local/fetched zoom redraws the panel
- **THEN** the current URL's mode is applied to the replacement and the button remains consistent without losing reusable source coverage

#### Scenario: Narrow standalone layout and held drag
- **WHEN** a standalone chart is resized or compact mode changes during a held drag
- **THEN** labels retain the selected display, raw values and usable plot width, hover remains aligned, and an invalidated gesture is cancelled rather than committing mismatched bounds

#### Scenario: Recovery and invalid selections
- **WHEN** a no-data/unavailable panel recovers, or its URL contains invalid/duplicate compact values
- **THEN** recovery uses the retained valid mode and invalid selections fall back to Off without altering other view state

#### Scenario: Existing configuration stays strict
- **WHEN** existing graphs YAML is loaded or unsupported compact/unit fields are supplied
- **THEN** existing configuration behavior is preserved and unsupported fields remain rejected

## ADDED Requirements

### Requirement: Continuous stacked areas

A named area SHALL stack the union of visible numeric readings in configuration order irrespective of common parent. Rates SHALL be computed separately before stacking and averaging. Respect named colors, individual statistics, short labels and missing values. Both area forms SHALL use straight, shared cumulative boundaries, 100% default opacity, no point decorations and the existing signed-value and non-finite-total stack errors. Gaps in collection SHALL NOT be inferred from elapsed time. In the base profile an absent layer SHALL contribute zero thickness at a neighboring frame without contributing a measurement. No extrapolation beyond the first or last raw position is permitted. Inspection SHALL distinguish observed zeros, missing readings and successful empty family snapshots. Local and server renders SHALL agree across refresh, zoom, visibility and standalone views.

#### Scenario: Named counters
- **WHEN** commits rise by 40 and rollbacks by 5 over five seconds in a named rate area
- **THEN** the lower layer measures 8 per second and the upper layer 1 per second, with a top of 9 and no rate at the initial baseline

#### Scenario: Stable order and a transient middle layer
- **WHEN** an area with default missing-member behavior prioritizes CPU then IO, with CPU at 8 and Lock at 2 throughout, and IO only present at second 10 with 5 between snapshots at 5 and 15
- **THEN** IO forms a triangle between CPU and Lock across seconds 5 to 15 and Lock remains two units thick
- **AND** IO has a single reading in statistics and inspection

#### Scenario: Three empty results
- **WHEN** nonempty snapshots at seconds 5 and 25 surround successful empty results at seconds 10, 15 and 20
- **THEN** the area reaches zero at 10 and rises from 20 with no extra baseline
- **AND** inspecting second 15 shows `No observations` with no artificial zero, and a wholly absent time position supplies no snapshot

#### Scenario: Named chart cannot stack an input
- **WHEN** a visible signed reading is negative or the cumulative total is non-finite
- **THEN** the chart explains the failure and retains visibility controls

### Requirement: Distinct dynamic colors

Except for inherited shades, all family modes SHALL prefer distinct base colors by considering visible neighbors across the period, discouraging reuse and accounting for both hue and lightness. Preserve each category's assigned color in its panel and verified source across refresh, temporary disappearance, visibility changes and zoom. Keep plot, legend and tooltip colors consistent. When already assigned positive family stack neighbors have insufficient contrast, paint a fine neutral divider only along their shared edge and respect opacity. Lines and named charts SHALL have no such dividers.

#### Scenario: Waits with similar historical colors
- **WHEN** `IO:WALSync` and `Lock:extend` appear together in a fresh `we` panel
- **THEN** their colors are visibly distinct in areas, columns and lines and remain consistent on redraw

#### Scenario: Contact changes after filtering
- **WHEN** hiding an intervening layer brings two similar colors into contact
- **THEN** both keep their colors and a fine boundary distinguishes the touching portions only
- **AND** restoring the intervening layer removes that boundary where the pair no longer touches

### Requirement: Width-aware weighted area profiles

Both area forms SHALL use the measured CSS plot width and effective time range to select a centered moving mean when smoothing_px is positive. The target duration SHALL equal the time span multiplied by smoothing_px divided by the width between plot edges, rounded to a convenient interval. If the window is no wider than the displayed cadence or smoothing is disabled, use the base profile. Recompute for resize, visibility, refreshed data, local and fetched zoom, dashboard and standalone layout. Keep unsmoothed server output usable without a measured browser width.

Apply the filter independently per series after rate conversion and adaptive detail selection. Each sample within half a window SHALL have weight proportional to the full duration plus cadence minus twice its distance from the center. Renormalize at the edges. By default a missing member ends its run. A family area using smoothing_missing zero SHALL instead use a shared window. Preserve tapers and singletons. Empty snapshots, all-zero visible frames, missing intervals and rate reset breaks SHALL prevent cross-boundary contributions. A visible all-zero frame SHALL plot at zero. Preserve timestamps, colors, priorities, thresholds, opacity and hit geometry corresponding to the displayed layers.

Inspection SHALL retain each original value or base interval mean and append the smoothed value in parentheses when active. Keep units and accessible readings. Without smoothing retain single readings. Legend statistics, original coverage, public API, storage and drawing limits SHALL be unchanged.

#### Scenario: Five-second samples in a 30-minute window
- **WHEN** a 770 CSS pixel plot with default smoothing shows 30 minutes at five-second cadence
- **THEN** the full window is 30 seconds and the readings 4, 6, 8, 12, 7, 5 and 4 produce 8 at the center
- **AND** inspection includes 12 and 8, with the original peak of 12 retained for statistics

#### Scenario: Zoom, width and incoming data
- **WHEN** the same plot shows only five minutes or expands to 1440 CSS pixels at the original range
- **THEN** the five-minute view shows original values and the expanded 30-minute view uses 15 seconds
- **AND** arriving samples may refine the final half-window without fabricating future readings

#### Scenario: Quiet or absent measurements
- **WHEN** a family member disappears and returns under the default policy or an all-zero stack separates two bursts
- **THEN** no values leak through the break and the all-zero stack reaches the baseline
- **AND** only a successful empty result offers No observations

#### Scenario: Averaged rate area
- **WHEN** a named rate area crosses a display budget
- **THEN** valid per-series rates contribute to the original interval means before width-based filtering and inspection preserves interval bounds and each base mean
- **AND** repeated resizing produces the same result as displaying directly at the final width

### Requirement: Inherited family groups

A grouped family area SHALL keep the exact event names and group them by the text before the first literal separator, or the entire bare key, with case-sensitive matches. Order from the bottom by any explicit group priorities, then the source metric order, then remaining groups by UTF-8 bytes. Keep members contiguous and in exact UTF-8 order inside each group. Preserve that order in the grouped legend and tooltip. Inherit the base hue of each matched source series, including its palette fallback. Assign stable contrasting shades within the group and retain ordinary automatic colors for unmatched groups. Order and colors SHALL agree across refresh, filtering, local and fetched zoom, interval resolution and standalone charts. Parent data and visibility SHALL have no effect.

#### Scenario: Several IO events
- **WHEN** wet.CPU, wet.IO and wet.Lock appear in that order and wet.IO has color #264CC7
- **THEN** CPU is lowest, IO:DataFileRead and IO:WALSync are adjacent blue shades below Lock:relation, and IOOther is outside IO
- **AND** changing visibility or receiving a new IO member preserves existing color assignments

### Requirement: Common window and absent readings

With active smoothing_missing zero the family area SHALL use the same window of positive-total frames for all visible keys. Missing members contribute zero only when computing projected values. The projected total SHALL equal the weighted average of the visible base totals, including in interval mode. Preserve empty, zero, hidden and missing interval barriers. A projected-only positive band SHALL be inspectable with an em dash for the absent value followed by its estimate in parentheses in visual and accessible readings. A measured zero SHALL retain its numeric value. Preserve original statistics, latest values, selections, colors and coverage. Bypass, unsafe projections and expansion beyond 48,000 visible values SHALL restore original geometry and inspection without leftover targets.

#### Scenario: One reported lock surrounded by CPU readings
- **WHEN** nine five-second frames have CPU 5 and only the center reports Lock 5 with a 30-second window
- **THEN** CPU stays at 5 and the Lock band has heights 1.4 at the center and 1 at the adjacent position with a complete window
- **AND** the adjacent inspector shows the absent reading as — (1) while only the actual 5 contributes to Lock statistics

#### Scenario: Common windows respect boundaries
- **WHEN** a successful empty snapshot, an all-zero visible stack or a gap in interval coverage separates positive frames
- **THEN** no estimated layer crosses that boundary and only an actual empty snapshot yields No observations

#### Scenario: Width and selection changes
- **WHEN** zoom, resize, refresh or filtering changes the window or available series
- **THEN** recompute from base data and retain no estimated targets for hidden members or bypassed windows
