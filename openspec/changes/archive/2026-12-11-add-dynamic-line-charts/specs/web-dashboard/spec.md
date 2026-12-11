## Purpose

Draw independent time-series lines from verified dynamic family observations.

## ADDED Requirements

### Requirement: Independent dynamic family lines

A family panel configured to use lines SHALL draw an independent series for each visible category observed in the verified range. A point SHALL use the category's own recorded value at the snapshot timestamp or its observed mean at the display interval midpoint. The axis SHALL cover the displayed values including finite signed values and configured thresholds. Dynamic counters SHALL use their recorded units. If nonempty snapshots span more than one base type, the panel SHALL explain the type change and keep the series legend available.

In raw mode a line SHALL connect adjacent successful snapshots only when both report the category. In interval mode it SHALL connect adjacent display intervals only when both contain observations of the category. An isolated reading SHALL have a visible mark at its plotted position. A measured zero SHALL be plotted and inspectable. A successful empty snapshot or an interval without observations SHALL supply no plot marks or reading targets. Inspection SHALL list the readings present in the hovered snapshot or interval. Category colors, range statistics from original readings and latest-successful-snapshot current values SHALL follow the existing family legend rules.

The selected mode SHALL apply on dashboard and standalone renders, after refresh, after local and fetched zoom, and after range and series changes. Local and fetched raw renders SHALL agree on category values, gaps and colors for the same verified window.

#### Scenario: Each line uses its own value
- **WHEN** a snapshot reports postgres at 10, application at 7 and monitoring at 3
- **THEN** the family line panel places three readings at 10, 7 and 3, and the same history can be displayed as a stacked column of height 20 in another panel

#### Scenario: A category is absent between readings
- **WHEN** monitoring reports 3 at T1, is absent at T2, and reports 3 at T3
- **THEN** T1 and T3 have isolated marks, the line and fill have a gap at T2, and inspection at T2 lists only the other observed categories

#### Scenario: Empty snapshot and measured zero
- **WHEN** a successful empty snapshot precedes a reading of zero and a newly discovered category
- **THEN** there are no marks or reading targets in the empty frame, the zero and new category are inspectable in the next frame, and the legend displays current values only for the categories present in that frame

#### Scenario: Signed readings and thresholds
- **WHEN** a line panel shows a finite negative gauge reading and a threshold above the displayed peaks
- **THEN** the plot includes both levels and exposes the recorded negative value in inspection

#### Scenario: Dense history and close zoom
- **WHEN** dense history containing explicit zeros and absent categories selects interval resolution
- **THEN** each line uses its own observed means, gaps remain for unobserved intervals, and zoom within the raw limits recovers the original values and gaps

#### Scenario: Same family in a separate chart view
- **WHEN** an operator isolates a category, zooms into a raw window and opens the native standalone link
- **THEN** both views show its independent line geometry and stable color for the same range and selection

## MODIFIED Requirements

### Requirement: Chart presentation and inspection
Named-series graphs in standard mode and dynamic family graphs configured for lines SHALL render smooth lines with translucent gradient fills. Each fill SHALL follow its series' line within each continuous run. Charts SHALL use rounded value ticks and a horizontal grid. Legend chips SHALL retain each series' identity and color. In raw mode a pointer over the plot SHALL reveal the nearest plotted sample timestamp with a crosshair and list the visible readings recorded at that exact timestamp. In interval mode inspection SHALL identify the interval under the pointer, label each displayed value as its series' mean and show the interval's start and end in browser-local time with UTC fallback. The accessible description SHALL distinguish an interval mean from a raw timestamp and reading. An empty interval SHALL offer no observed values. The chart SHALL highlight the matching legend entries. A single reading SHALL use the existing series and value format. Readings SHALL remain accessible to assistive technology.

When a graph sets `transparency`, the percentage SHALL set the opacity of its plotted line strokes, solid column and stack fills, and sample marks, using each series' configured or palette color. This applies to named lines, single and adjacent named columns, named stacked columns, dynamic lines, dynamic stacked areas, and dynamic stacked columns. Line fills SHALL fade from their series color to zero opacity at the baseline. Their default peak opacity SHALL be 18% for one visible series or 9% for several. A configured `transparency` percentage SHALL multiply that peak opacity. At `0`, the data marks SHALL remain invisible during inspection. Axes, grid, crosshair, controls, legend, tooltip, and reported readings SHALL retain their normal presentation. Column highlighting SHALL respect an explicit opacity, and a graph with the field omitted SHALL retain its existing appearance at rest and during inspection. Opacity SHALL be consistent on the dashboard and in the standalone chart across refresh, selection changes, and local or fetched redraws.

For a graph with columns and `transparency: 100`, the frontend SHALL keep the panel background and grid from showing through sustained bands of densely spaced marks at both raw and interval resolution. The interior of a solid band of one series SHALL show its base color at the rendered screen scale. Neighboring painted segments that share a screen pixel SHALL composite without the chart background in their shared interior. A spacing gap of less than one physical display pixel between the painted edges of adjacent columns SHALL qualify for dense paint even when both columns are individually wider than a pixel. The frontend SHALL keep distinct columns and spacing visible where the display can resolve them. Gaps with enough screen space to be seen SHALL reveal the background and grid. This treatment SHALL apply to paint only and preserve each plotted observation, its position, its series, its height, and its inspection at both resolutions. It SHALL follow resizing, refresh, series visibility changes and both local and fetched zoom on the dashboard and standalone chart. Configured threshold lines and the hover crosshair SHALL continue to paint above the data.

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
For every dashboard or standalone time-series panel the web frontend SHALL choose raw or averaged detail automatically for the effective inclusive bounds and current visibility. This SHALL apply to named lines, single and adjacent columns, named stacked columns, dynamic lines, dynamic stacked areas and dynamic stacked columns. The raw limits SHALL be 3,000 distinct time positions and 48,000 observed values per panel. Named series SHALL share the union of visible sample times. Dynamic series SHALL share the source snapshot times, including empty snapshots needed to show gaps. Each present visible value, including zero, counts once. Hidden values and absent readings SHALL consume no value slots.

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

### Requirement: Horizontal threshold lines
For a graph that renders a plot with thresholds, the shared Y axis SHALL include the visible data and each configured value while preserving existing tick rounding, column baselines and headroom for data. For stacks, the visible data bounds SHALL account for the total height of the visible segments. Each threshold SHALL extend across the plot at the corresponding Y value with its configured or default color and line style. Its paint SHALL be independent of graph transparency and series colors. At rest, the line SHALL be the sole visual representation of each threshold. Series legend entries and summaries SHALL reflect observations. An empty threshold list SHALL use the ordinary chart scale, and empty or unavailable ranges SHALL use the corresponding panel message.

Hovering near a threshold anywhere along its span SHALL show its label and numeric value, or just its value if unlabeled, near the pointer. A dashed gap SHALL support inspection. The tooltip SHALL display label content as plain text, fit the viewport and dismiss its threshold detail when the pointer leaves the line. At a shared location, the tooltip SHALL make the threshold and sample readings available together. Keyboard focus and touch SHALL provide access to threshold details. Escape SHALL dismiss the detail. Tapping elsewhere SHALL dismiss the touch detail. Thresholds SHALL allow ordinary drag zoom through their line locations.

These behaviors SHALL apply to named lines, named single and adjacent columns, named stacked columns, and dynamic lines, stacked areas and stacked columns in the dashboard and standalone chart. Thresholds SHALL follow the plotted geometry after refresh, series visibility changes, browser-local and fetched redraws, and resizing.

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
