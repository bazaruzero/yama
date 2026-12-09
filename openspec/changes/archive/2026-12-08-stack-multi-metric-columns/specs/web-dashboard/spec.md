## Purpose

Define how named-series columns display multi query results.

## MODIFIED Requirements

### Requirement: Dashboard page from graphs config
The system SHALL serve a single HTML dashboard page at the root path on the configured listen address, with one titled and described panel per configured graph, in configuration order. A named metric graph SHALL render one line per referenced series by default. With columns selected, a named multi group SHALL render stacked columns, and other named series SHALL render side-by-side columns on a common zero baseline. Series SHALL share a common absolute Y axis. The panel SHALL use the configured series order, show the single-series min/max/current legend or a multi-series identity and current-value legend, and render only one panel for any size of series list. A dynamic family graph SHALL render stacked areas by default and stacked columns when selected. The configured display SHALL apply to the initial dashboard, focused chart tab, refreshed panels, and browser-local redraws.

Each named series SHALL use its configured `color_hex` within its graph when supplied. Otherwise it SHALL use the fixed repeating palette at its position in the full configured list, including positions occupied by hidden, overridden, or empty series. Its line and translucent gradient, column, legend marker, and tooltip marker SHALL use the same base color. Different graphs MAY use different overrides for the same series. The effective color SHALL persist through refresh, visibility changes, zoom, and history navigation. Dynamic category colors SHALL continue to follow the existing automatic assignment.

The dashboard SHALL retain the light warm theme, at most two panels per row, and one panel per row on narrow screens. The frontend SHALL serve all assets itself and start even when the agent is unreachable.

#### Scenario: Dashboard renders all configured panels
- **WHEN** the graphs config defines three graphs and the browser opens the dashboard root
- **THEN** the page shows three panels in configuration order, each with its title and description

#### Scenario: Multi-series graph renders one panel
- **WHEN** a graph references three series without overrides and data exists for all of them
- **THEN** the dashboard renders one panel containing three differently colored lines with a legend naming each series and its current value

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

### Requirement: Stacked dynamic family observations
A dynamic stacked panel SHALL use verified snapshots in its effective range. At each plotted timestamp, the stack SHALL sum only present visible observations, in descending value order from bottom to top. Equal values SHALL use ascending exact UTF-8 category order. Each layer SHALL represent its own category value and retain its category identity and color when its position changes. When selected, stacked columns SHALL be separate timestamp-aligned bars. The panel SHALL omit layers for absent categories, leave a gap at a successful empty snapshot, and show isolated positive observations at their recorded timestamps. Recorded zeros SHALL remain available in inspection. Stacked columns SHALL omit painted shapes for recorded zeros. Stacked areas SHALL mark recorded zeros. It SHALL provide source-proven exact times and original category readings in inspection. Legend categories SHALL include those observed anywhere in the range. Latest values SHALL refer to the latest successful snapshot, with **No observation** shown for absence. Summaries SHALL exclude absent observations and include explicit zero.

Stacked rendering SHALL support non-negative observations of one base type in the selected range. The panel SHALL explain a mixed observed base type, a negative visible sample or a non-finite stack total without silently transforming values. The chart SHALL use a shared set of rendered timestamps and preserve membership, zero boundaries, and category extrema within continuous membership through plot reduction. It SHALL show a shorter-range state if required snapshots exceed 1,000 timestamps or 16,000 plotted observations. Latest and summary values SHALL use the complete verified range. The panel SHALL distinguish a range with no snapshots from successful snapshots with no categories and a filter with no selected categories.

#### Scenario: Counts determine each column's order
- **WHEN** a sample reports Lock equal to 10, IO equal to 5, and CPU equal to 3
- **THEN** its stacked column shows Lock at the bottom, IO next, and CPU at the top
- **AND** hovering within the painted Lock band identifies Lock and reports 10
- **AND** a later column orders its categories by its own readings and retains their colors

#### Scenario: Category disappears and returns
- **WHEN** Lock has value 8 at T1, is absent at T2, and has value 4 at T3
- **THEN** its layer breaks at T2 and inspection offers its own measured values only at its observed times

#### Scenario: A lower layer disappears while the stack remains active
- **WHEN** a lower category disappears between two snapshots with visible observations on a stacked area chart
- **THEN** every layer transitions at the shared midpoint and the observed stack fills from the baseline to its total on both sides
- **AND** inspection supplies no reading for the missing category at the second snapshot

#### Scenario: Empty snapshot is a gap and zero is inspectable
- **WHEN** a successful empty snapshot is followed by a snapshot with CPU equal to zero
- **THEN** the empty result breaks the stack, the zero remains inspectable without a painted column segment or marker, and absent legend categories show no latest observation

#### Scenario: Stable history through changing membership
- **WHEN** a family reorders rows, adds a category or stops returning one
- **THEN** previously observed categories keep their identities and colors, and they remain in the legend while their history is in range

#### Scenario: Wait categories on both sides of a band
- **WHEN** the `wait_activity` chart includes `Client` and `Lock` with `LWLock` between them
- **THEN** each category has a distinct color in its band and legend, and local zoom keeps those colors

#### Scenario: Signed sample or cumulative value
- **WHEN** a selected family contains a negative visible reading or contains non-negative cumulative counters
- **THEN** the panel explains the negative-value case and renders the cumulative case with its original values

#### Scenario: Range spans a base type change
- **WHEN** the selected range contains nonempty gauge and counter snapshots for the family
- **THEN** the panel explains the type change and a period with one observed base type renders normally

#### Scenario: Dense activity has changing membership
- **WHEN** the original range exceeds the detail of the plot
- **THEN** reduction retains shared snapshot boundaries and observed gaps, or the panel asks for a shorter range if those boundaries cannot fit

#### Scenario: Composition spike with a constant total
- **WHEN** a category reaches an extremum while other categories offset it and the stack total is unchanged
- **THEN** reduction retains that category's extremum within the uninterrupted run, or the panel presents the shorter-range state if required samples exceed the plot limits

## ADDED Requirements

### Requirement: Stacked named multi columns
A column panel for a named multi group SHALL render one column for each plotted timestamp. It SHALL place the present visible series from bottom to top in configured order. A segment SHALL use its series color and represent its recorded value in the stack. A missing observation SHALL contribute no segment. A recorded zero SHALL contribute no painted shape and SHALL remain inspectable and included in its series statistics. The domain SHALL include visible totals across the selected range. Tooltips and named series statistics SHALL retain their individual values and formatting.

Server reduction SHALL choose a shared set of timestamps, preserving the observed membership and zero transitions within the plot budget. Browser-local zoom SHALL use complete source-bound readings within the same plotting limits. The panel SHALL explain a negative visible sample, a non-finite total, or a range whose required detail exceeds the plot budget.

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
- **THEN** the visible readings form stacks in the configured order and inspection reports the individual measured values

#### Scenario: Unsupported stack range
- **WHEN** a visible sample is negative or a column total is non-finite
- **THEN** the panel explains why the range cannot be stacked and keeps the series controls available
