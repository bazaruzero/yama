## Purpose

Select raw measurements or interval means for every time-series chart at the resolution of the visible window.

## MODIFIED Requirements

### Requirement: Server-side metric retrieval from the agent
The dashboard SHALL query the read-only agent server-side with the effective panel bounds and verified source ID. A named-series panel SHALL fetch once per required series. A dynamic panel SHALL request its full family window once and fetch smaller windows only following a verified dynamic history size refusal. The web frontend SHALL calculate display intervals from verified original readings. The initial page load SHALL use one source for all series and panels. The frontend SHALL verify source ownership of successful responses before using the points. Browser requests SHALL stay on the dashboard origin.

#### Scenario: Browser-origin-only data flow
- **WHEN** the viewer selects a range
- **THEN** the frontend retrieves source-bound data and serves the chart from the dashboard origin

#### Scenario: Agent queried with the one-hour range
- **WHEN** the dashboard opens without a valid time range selection and source discovery succeeds
- **THEN** the frontend queries all configured series for the last hour with the verified source ID

#### Scenario: Fixed period
- **WHEN** a panel with fixed bounds polls twice with the same current source
- **THEN** both requests use the same inclusive timestamps and source

#### Scenario: Agent cannot establish provenance
- **WHEN** the agent lacks discovery support, returns an invalid descriptor, or cannot prove the expected source for a data response
- **THEN** the affected view shows unavailable data and displays no unverified readings

### Requirement: Chart presentation and inspection
Named-series graphs in standard mode SHALL render smooth lines with translucent gradient fills. Charts SHALL use rounded value ticks and a horizontal grid. Legend chips SHALL retain each series' identity and color. In raw mode a pointer over the plot SHALL reveal the nearest plotted sample timestamp with a crosshair and list the visible readings recorded at that exact timestamp. In interval mode inspection SHALL identify the interval under the pointer, label each displayed value as its series' mean and show the interval's start and end in browser-local time with UTC fallback. The accessible description SHALL distinguish an interval mean from a raw timestamp and reading. An empty interval SHALL offer no observed values. The chart SHALL highlight the matching legend entries. A single reading SHALL use the existing series and value format. Readings SHALL remain accessible to assistive technology.

When a graph sets `transparency`, the percentage SHALL set the opacity of its plotted line strokes, solid column and stack fills, and sample marks, using each series' configured or palette color. This applies to named lines, single and adjacent named columns, named stacked columns, dynamic stacked areas, and dynamic stacked columns. Named line fills SHALL remain gradients, fading to zero opacity at the baseline. Their peak opacity SHALL be the configured percentage multiplied by 18% for one visible series or 9% for several. At `0`, the data marks SHALL remain invisible during inspection. Axes, grid, crosshair, controls, legend, tooltip, and reported readings SHALL retain their normal presentation. Column highlighting SHALL respect an explicit opacity, and a graph with the field omitted SHALL retain its existing appearance at rest and during inspection. Opacity SHALL be consistent on the dashboard and in the standalone chart across refresh, selection changes, and local or fetched redraws.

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

#### Scenario: Fully transparent data remains inspectable
- **WHEN** a graph with readings sets `transparency: 0` and the operator inspects a timestamp
- **THEN** the data marks stay invisible while the crosshair, legend, and tooltip show the usual inspection and readings

#### Scenario: Partial opacity survives redrawing
- **WHEN** a graph sets `transparency: 50` and is opened on the dashboard or in a standalone chart
- **THEN** its line strokes, solid bar and stack fills, or sample marks render at 50% opacity through refresh and zoom
- **AND** a named line gradient peaks at 4.5% with several visible series and 9% when only one is visible

#### Scenario: Inspect an interval

- **WHEN** a user inspects a ten-second averaged interval on a dashboard or standalone chart
- **THEN** the tooltip and accessible chart information identify both interval bounds and the observed means in the series' colors and units
- **AND** a source reading can be inspected at its individual timestamp when the user zooms to raw detail

### Requirement: Dense and long-range chart display

For every dashboard or standalone time-series panel the web frontend SHALL choose raw or averaged detail automatically for the effective inclusive bounds and current visibility. This SHALL apply to named lines, single and adjacent columns, named stacked columns, dynamic stacked areas and dynamic stacked columns. The raw limits SHALL be 3,000 distinct time positions and 48,000 observed values per panel. Named series SHALL share the union of visible sample times. Dynamic series SHALL share the source snapshot times, including empty snapshots needed to show gaps. Each present visible value, including zero, counts once. Hidden values and absent readings SHALL consume no value slots.

A nonempty valid range within both inclusive limits SHALL draw every original value at its recorded time. Crossing either limit SHALL draw interval means within both limits. The chart type, series identities, colors, order or dynamic ranking, threshold lines and opacity settings SHALL apply at both resolutions. The axis SHALL fit the displayed values or visible stack totals with the usual baseline, headroom and thresholds. Range legends SHALL use original observations over the effective window. Windows of twelve hours or longer SHALL include the local calendar date on axis labels. A range with more than 48,000 distinct visible identities with readings, even after combining all times, SHALL offer a selection-size message and usable series controls.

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

### Requirement: Panel-local drag zoom
The dashboard SHALL allow a desktop mouse drag inside a chart plot to select a fixed sub-period and immediately re-render that panel. It SHALL reuse loaded original samples without a request when every visible series has explicit complete coverage of the selected inclusive period. Completeness SHALL identify the interval for which all original samples were loaded; the first and last sample timestamps alone SHALL NOT establish it. Averaged intervals SHALL NOT establish original coverage. If any visible series lacks verified complete originals for the selected bounds, including when only interval means are available, the panel SHALL fetch the exact inclusive period through the existing frontend path.

Each local or fetched zoom SHALL re-evaluate both drawing limits on the original data in its own selected bounds. A selection within both limits SHALL use raw timestamp and value inspection. A still-dense selection SHALL compute means from its own original observations at the appropriate interval width. The scale SHALL fit the displayed values and the legend SHALL use original measurements. A completely covered period with zero readings SHALL show the usual no-data state without fetching. A local redraw SHALL preserve the last successful fetch timestamp. Reset SHALL restore the original range and fetch it unless a dynamic panel can restore a fixed period from complete verified original coverage. Manual and automatic refresh SHALL continue retrieving data for the currently selected bounds.

The selected bounds SHALL persist in the URL and browser history. Other panel selections and series visibility SHALL remain intact. Accidental drags shorter than eight screen pixels and releases outside the plot SHALL leave the view unchanged. A refresh SHALL NOT replace the plot during a gesture, and a superseded response SHALL NOT overwrite a completed local zoom.

#### Scenario: Precise drill-down
- **WHEN** a viewer drags over five minutes within a day of second-resolution readings
- **THEN** that panel renders the selected five-minute fixed period with all approximately 300 readings and its re-fitted vertical scale

#### Scenario: Complete hour reused without polling
- **WHEN** polling is paused and a viewer selects five minutes within an hour for which all visible series have complete original samples
- **THEN** the panel redraws with zero network requests, the same scale and summaries as rendering those original samples for the selected bounds, and hover identifies the original sample time and value
- **AND** the selected bounds create one history entry while other panel ranges and series selections remain intact

#### Scenario: Incomplete visible series
- **WHEN** any visible series offers only interval means or has partial, unknown, missing or invalid original coverage for the selection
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
- **WHEN** the viewer resets a zoomed panel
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

#### Scenario: Cancelled gesture
- **WHEN** a drag is too small or ends outside the plot
- **THEN** panel and URL state remain unchanged

#### Scenario: Wide, narrower and raw on the same graph

- **WHEN** an operator with refresh Off selects successively smaller periods of a dense chart, then resets it
- **THEN** each still-dense selection uses interval means, the first selection within both limits shows every original timestamp and value, and Reset fetches the prior range at its own resolution
- **AND** selection, source, chart type and paused polling are preserved on the dashboard and in the standalone view

### Requirement: Stacked dynamic family observations
A dynamic stacked panel SHALL use verified snapshots in its effective range. In raw mode at each timestamp the stack SHALL sum only present visible observations, in descending value order from bottom to top. Equal values SHALL use ascending exact UTF-8 category order. Each layer SHALL retain its category identity and color. Stacked columns SHALL be separate timestamp-aligned bars. At raw resolution the panel SHALL omit absent categories, break the plot at a successful empty snapshot and show isolated positive observations at their recorded times. Recorded zeros SHALL be inspectable, with no painted column segment and a zero mark on a stacked area. Raw inspection SHALL give source-proven original timestamps and readings.

In interval mode the same stacked area or column SHALL rank visible categories by their separate observed means, with the same tie rule. It SHALL omit a category whose interval has no measurements. A wholly empty interval SHALL be a gap. Interval inspection SHALL report the bounds and category means. In both modes the legend SHALL include every category observed in the verified range. A category SHALL show a current value only if present in the latest successful snapshot, including a measured zero. Range statistics SHALL include explicit zeros and exclude absent measurements.

The stack SHALL support non-negative observations of one base type in the selected range. The panel SHALL explain a mixed observed base type, a negative visible sample or a non-finite observed or displayed stack total. It SHALL distinguish no snapshots, successful snapshots without categories, and no selected categories. Valid dense histories within the representable category count SHALL use the common interval rule.

#### Scenario: Counts determine each column's order
- **WHEN** a raw sample reports Lock equal to 10, IO equal to 5, and CPU equal to 3
- **THEN** its stacked column shows Lock at the bottom, IO next, and CPU at the top
- **AND** hovering within the painted Lock band identifies Lock and reports 10
- **AND** a later column orders its categories by its own readings and retains their colors

#### Scenario: Category disappears and returns
- **WHEN** a raw chart shows Lock at 8 at T1, absent at T2 and at 4 at T3
- **THEN** its layer breaks at T2 and inspection offers its own measured values only at its observed times

#### Scenario: A lower layer disappears while the stack remains active
- **WHEN** a lower category disappears between two visible raw snapshots on a stacked area chart
- **THEN** every layer transitions at the shared midpoint and the observed stack fills from the baseline to its total on both sides
- **AND** inspection supplies no reading for the missing category at the second snapshot

#### Scenario: Empty snapshot is a gap and zero is inspectable
- **WHEN** a raw chart contains a successful empty snapshot followed by a snapshot with CPU equal to zero
- **THEN** the empty result breaks the stack, the zero remains inspectable without a painted column segment or marker, and absent legend categories have no current value displayed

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
- **THEN** their layers are ordered by ascending exact UTF-8 category key and inspection identifies each category's own mean

#### Scenario: Latest snapshot has no reading for a category
- **WHEN** a category was observed earlier in the selected period and is absent from the latest successful snapshot
- **THEN** its legend entry displays the name, color, visibility control, and range statistics without a current-value element or placeholder

#### Scenario: Latest successful snapshot is empty
- **WHEN** the selected range ends on a successful empty snapshot after earlier observations
- **THEN** the legend retains the observed categories and their range statistics with no current values

### Requirement: Source-proven dynamic panel retrieval
A dynamic panel SHALL verify the selected family, requested bounds, snapshot validity and source proof before displaying data. On a verified history size refusal the frontend SHALL request smaller disjoint time windows covering the full selection when the range can be subdivided within the existing deadline. Every successful piece SHALL match the selected source and family, and each source observation SHALL contribute exactly once to the full-window result. Each response SHALL obey the agent's dynamic identity and payload limits. Categories from separately verified windows SHALL retain their distinct identities when the combined history contains more categories than fit in one response. The panel SHALL publish a newly assembled chart only after every piece passes validation.

A route failure, invalid payload, overload, unsplittable refusal or exhausted deadline SHALL produce the appropriate panel-local failure. A verified range-limit or busy response SHALL NOT mark the agent unreachable. Ordinary panels SHALL continue to render verified data for the current source. A verified source conflict SHALL invalidate all earlier data and follow the existing source transition rules. The frontend SHALL process at most two dynamic histories at once. Admission, child requests and assembly SHALL share the original timeout and cancellation.

#### Scenario: Old agent or invalid family response
- **WHEN** a dynamic route is unavailable or returns invalid snapshots while ordinary data proves the current source
- **THEN** the dynamic panel explains the data failure and ordinary panels remain usable

#### Scenario: Source conflict in a mixed dashboard
- **WHEN** dynamic or ordinary requests for A overlap a verified switch to B
- **THEN** the whole assembled view or outgoing display is invalidated and neither renderer presents A's readings under B

#### Scenario: Size refusal with valid subranges
- **WHEN** an initial verified family request exceeds the response size limit and the two subranges can both be verified
- **THEN** the single chart covers the full selection with the same values, interval boundaries, gaps and range legend as an equivalent full history
- **AND** readings on either side of the split and at both selected endpoints are each counted once

#### Scenario: Accepted shorter range
- **WHEN** a dynamic window could not be completely retrieved within the deadline and the operator selects a smaller range that can be verified
- **THEN** the affected panel draws that range at the resolution of its own data

#### Scenario: Category limit per response
- **WHEN** two verified subranges contain a total of 513 distinct categories, one reading at each of 513 different timestamps
- **THEN** the selected complete range can show all 513 original readings, each with its own category and recorded time

#### Scenario: Concurrent dynamic panels
- **WHEN** more dynamic panels need data than the frontend can process at once
- **THEN** admission waits within each existing timeout and releases capacity after completion or cancellation

#### Scenario: Later child fails

- **WHEN** a later subrange is busy, invalid, times out or has a verified source conflict after an earlier subrange succeeded
- **THEN** no partial result is shown as the selected window, admission is released and the corresponding panel or source-transition behavior applies

### Requirement: Dynamic series selection and investigation state
Dynamic legends SHALL support click-to-isolate and Ctrl/Cmd visibility toggles. The default and exclusion views SHALL show newly observed categories. An explicit inclusion filter SHALL keep its exact identities when categories leave and reenter the range. Restore-all SHALL be available when an active filter leaves no visible observations. The filter SHALL remain scoped to its family and preserve exact UTF-8 identity in shared URLs, history and native chart links. An invalid, oversized or different-family filter SHALL restore all. An edit generating a request target larger than 8 KiB in the current view or native link SHALL keep its prior selection and show a sharing-size message. Restoring all SHALL be available.

Dynamic panels SHALL support existing range, calendar, refresh, Reset, browser history, standalone chart and compact-axis behavior. A local zoom SHALL use only complete original snapshots for the requested inclusive bounds and verified panel, family and source. Otherwise it SHALL fetch that period through the source-bound fragment path. The selected window SHALL use the same raw-or-interval decision as a server render. A raw local redraw SHALL preserve original snapshot membership, gap geometry, values, state and freshness. An interval representation alone SHALL require an exact source-bound fetch.

#### Scenario: Inclusion and exclusion on changing categories
- **WHEN** a category appears in an exclusion view or an explicitly included category is absent from a temporary range
- **THEN** the new unexcluded category appears and the included category's selection remains restorable when it returns

#### Scenario: Punctuation and family identity in a copied link
- **WHEN** a viewer shares a native chart link with a selection containing punctuation or non-ASCII keys
- **THEN** the independent view restores exactly those category identities and applies the filter only to its family

#### Scenario: Selection exceeds the shareable URL size
- **WHEN** adding a category to a dynamic filter would make either view URL exceed the request-target budget
- **THEN** the displayed and shareable selection stay the same, a size message is visible, and the viewer can reset the filter

#### Scenario: Paused local and fetched zoom
- **WHEN** the viewer zooms with refresh Off into complete source-bound snapshots or needs a range without complete reusable snapshots
- **THEN** the complete case redraws without a request, the other case fetches exact bounds, and both retain gaps and zero readings with polling still Off

#### Scenario: Shared controls through refresh and Back
- **WHEN** a dynamic panel changes range, refreshes, restores a history entry or opens in a separate chart tab
- **THEN** the verified source, category selection, bounds, and compact presentation are restored with the established source-aware behavior

### Requirement: Stacked named multi columns
A column panel for a named multi group SHALL render one column per original timestamp at raw resolution, or per occupied interval at averaged resolution. It SHALL place the present visible series from bottom to top in configured order. Its colored segments SHALL represent individual sampled values or, in interval mode, individual series means. A missing value SHALL contribute no segment. A measured zero SHALL remain inspectable and contribute to statistics, with no painted segment for a plotted zero. The axis SHALL include visible stack totals at the plotted resolution. The legend SHALL use original series statistics and inspection SHALL identify the displayed resolution.

A range within both drawing limits SHALL preserve all original timestamps, membership and zero transitions. A dense valid range SHALL use the shared interval grid. Raw browser-local zoom SHALL require complete source-bound readings within the same two drawing limits. A negative visible reading or non-finite observed or displayed total SHALL produce the existing explained state with usable series controls.

#### Scenario: Three wait event readings in one column
- **WHEN** the graph lists `we.CPU`, `we.IO`, and `we.Lock` at one timestamp and all three report positive values
- **THEN** the graph shows one column with CPU at the bottom, IO next, and Lock above it, with the assigned colors and the sum as the column height

#### Scenario: A series is absent or zero
- **WHEN** a timestamp has an IO reading of zero and no Lock reading
- **THEN** the IO zero remains inspectable and the column contains no visible IO or Lock shape and no Lock reading

#### Scenario: Idle snapshot has no visible stack
- **WHEN** every reported series at a timestamp has value zero
- **THEN** the plot shows no painted shape at that timestamp and hover still shows the recorded zero readings

#### Scenario: Zoom and visibility preserve stack order
- **WHEN** a viewer zooms into a stack, isolates or restores a series, refreshes, or opens a focused chart
- **THEN** the visible series retain their configured stack order and inspection reports the individual raw readings or interval means for that resolution

#### Scenario: Unsupported stack range
- **WHEN** a visible sample is negative or a column total is non-finite
- **THEN** the panel explains why the range cannot be stacked and keeps the series controls available

## ADDED Requirements

### Requirement: Interval means on time-series charts

In interval mode the web frontend SHALL divide the selected period into consecutive equal-duration intervals shared by all visible series, with a final interval clipped to the selection. It SHALL choose a width that fits both the time-position and plotted-value limits, and widen it when needed. On fixed bounds the same input SHALL produce the same intervals. Every original observation SHALL contribute to exactly one interval. An observation on an internal boundary SHALL belong to the following interval and one at the inclusive selection end SHALL belong to the last interval.

For each series or category the plotted value SHALL be the arithmetic mean of its own recorded values in that interval, including measured zeros. Missing series or snapshots SHALL NOT insert a zero or disqualify observations from their peers. Counter readings SHALL be averaged in their original displayed unit. The data marks and interval readout SHALL present only those per-series means and interval bounds alongside any existing configured threshold inspection. Each occupied interval SHALL draw one line value, one column value or one stack segment value per observed visible series. For each series, an interval with no observations SHALL leave a gap without line or area interpolation across it. Range statistics SHALL weight original observations independently of interval sizes and sample counts.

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
