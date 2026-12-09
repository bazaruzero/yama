## MODIFIED Requirements

### Requirement: Chart presentation and inspection
Named-series graphs in standard mode SHALL render smooth lines with translucent gradient fills. Charts SHALL use rounded value ticks and a horizontal grid. Legend chips SHALL retain each series' identity and color. A pointer over the plot SHALL reveal the nearest plotted sample timestamp with a crosshair and list the visible readings recorded at that exact timestamp. The chart SHALL highlight the matching legend entries. A single reading SHALL use the existing series and value format. Readings SHALL remain accessible to assistive technology.

When a graph sets `transparency`, the percentage SHALL set the opacity of its plotted line strokes, solid column and stack fills, and sample marks, using each series' configured or palette color. This applies to named lines, single and adjacent named columns, named stacked columns, dynamic stacked areas, and dynamic stacked columns. Named line fills SHALL remain gradients, fading to zero opacity at the baseline. Their peak opacity SHALL be the configured percentage multiplied by 18% for one visible series or 9% for several. At `0`, the data marks SHALL remain invisible during inspection. Axes, grid, crosshair, controls, legend, tooltip, and reported readings SHALL retain their normal presentation. Column highlighting SHALL respect an explicit opacity, and a graph with the field omitted SHALL retain its existing appearance at rest and during inspection. Opacity SHALL be consistent on the dashboard and in the standalone chart across refresh, selection changes, and local or fetched redraws.

#### Scenario: Dense window
- **WHEN** a panel displays 360 samples
- **THEN** its curve is continuous without per-sample dots and the operator can inspect an individual reading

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
- **WHEN** the earliest sample is in the latter half of the one-hour window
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
