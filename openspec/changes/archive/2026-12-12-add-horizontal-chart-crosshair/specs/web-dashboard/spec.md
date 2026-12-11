## Purpose

Show the pointer level while the operator inspects chart readings.

## MODIFIED Requirements

### Requirement: Chart presentation and inspection
Named-series graphs in standard mode and dynamic family graphs configured for lines SHALL render smooth lines with translucent gradient fills. Each fill SHALL follow its series' line within each continuous run. Charts SHALL use rounded value ticks and a horizontal grid. Legend chips SHALL retain each series' identity and color. In raw mode a pointer over the plot SHALL reveal the nearest plotted sample timestamp with a crosshair and list the visible readings recorded at that exact timestamp. In interval mode inspection SHALL identify the interval under the pointer, label each displayed value as its series' mean and show the interval's start and end in browser-local time with UTC fallback. The accessible description SHALL distinguish an interval mean from a raw timestamp and reading. An empty interval SHALL offer no observed values. The chart SHALL highlight the matching legend entries. A single reading SHALL use the existing series and value format. Readings SHALL remain accessible to assistive technology.

On the dashboard and standalone chart, hovering over an inspectable sample or interval SHALL show a horizontal guide across the plotting area at the pointer's actual height. The guide SHALL match the vertical guide's color, stroke width and dash pattern. The vertical guide SHALL align with the sample timestamp or interval midpoint. Both guides SHALL end at the plot boundaries and clear when the pointer leaves plot inspection, enters an empty interval or begins drag zoom. Both guides SHALL use the current plot geometry after resize, refresh and redraw. The guides SHALL allow the existing inspection of readings and configured thresholds.

When a graph sets `transparency`, the percentage SHALL set the opacity of its plotted line strokes, solid column and stack fills, and sample marks, using each series' configured or palette color. This applies to named lines, single and adjacent named columns, named stacked columns, dynamic lines, dynamic stacked areas, and dynamic stacked columns. Line fills SHALL fade from their series color to zero opacity at the baseline. Their default peak opacity SHALL be 18% for one visible series or 9% for several. A configured `transparency` percentage SHALL multiply that peak opacity. At `0`, the data marks SHALL remain invisible during inspection. Axes, grid, crosshair, controls, legend, tooltip, and reported readings SHALL retain their normal presentation. Column highlighting SHALL respect an explicit opacity, and a graph with the field omitted SHALL retain its existing appearance at rest and during inspection. Opacity SHALL be consistent on the dashboard and in the standalone chart across refresh, selection changes, and local or fetched redraws.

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
