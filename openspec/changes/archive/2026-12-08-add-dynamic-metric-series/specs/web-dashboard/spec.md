## MODIFIED Requirements

### Requirement: Decimal chart summaries and range mean
Tooltip and legend values SHALL display large numbers in full decimal notation. The current, minimum, maximum and tooltip displays SHALL retain their existing precision. Y-axis captions SHALL use the existing display by default and MAY use the explicitly selected per-panel compact view. Caption formatting SHALL NOT alter metric values, axis domains or summary arithmetic. Each visible named series or dynamic category with readings SHALL show its arithmetic mean over all its observations within the effective panel range, before rendering reduction. The effective range SHALL use the panel override when present and otherwise the dashboard selection. Means SHALL display two decimal places, with halfway values rounded away from zero. Out-of-range readings and missing observations SHALL NOT contribute.

#### Scenario: Large current value
- **WHEN** a visible series has a current value of 1809010
- **THEN** the legend shows 1809010 in decimal notation

#### Scenario: Mean across a selected period
- **WHEN** the selected window contains readings 1, 1 and 2 for a series or category
- **THEN** its legend shows mean 1.33 on the initial render and after browser-local redraws covering the same readings

#### Scenario: Compact captions preserve full readings
- **WHEN** compact mode displays a tick for 12000 as 12K
- **THEN** a sample of 12000 retains its existing full decimal tooltip and legend formatting, with unchanged numeric domain and original sample positions

### Requirement: Dashboard page from graphs config
The system SHALL serve a single HTML dashboard page at the root path on the configured listen address, with one titled and described panel per configured graph, in configuration order. A named metric graph SHALL render one line per referenced series by default, or side-by-side columns on a common zero baseline when columns are selected. Series SHALL share a common absolute Y axis. The panel SHALL use the configured series order and fixed repeating palette, show the single-series min/max/current legend or a multi-series identity and current-value legend, and render only one panel for any size of series list. A dynamic family graph SHALL render stacked areas by default and stacked columns when selected. The configured display SHALL apply to the initial dashboard, focused chart tab, refreshed panels, and browser-local redraws.

The dashboard SHALL retain the light warm theme, at most two panels per row, and one panel per row on narrow screens. The frontend SHALL serve all assets itself and start even when the agent is unreachable.

#### Scenario: Dashboard renders all configured panels
- **WHEN** the graphs config defines three graphs and the browser opens the dashboard root
- **THEN** the page shows three panels in configuration order, each with its title and description

#### Scenario: Multi-series graph renders one panel
- **WHEN** a graph references three series and data exists for all of them
- **THEN** the dashboard renders one panel containing three differently-colored lines with a legend naming each series and its current value, instead of three separate panels

#### Scenario: Partial no-data series in a multi-series panel
- **WHEN** a graph references two series and only one has data points in the display window
- **THEN** the panel renders the line for the series with data, the per-series legend names both series, and other panels are unaffected

#### Scenario: Named readings in a column panel
- **WHEN** a column panel contains two named readings at the same timestamp
- **THEN** it draws two adjacent columns at that timestamp, each extending from zero to its own value
- **AND** a timestamp containing just one of the series shows only that observed value

#### Scenario: Assets served locally
- **WHEN** the dashboard page is loaded in a browser
- **THEN** all styles and scripts are fetched from the frontend's own origin and no external host is contacted

#### Scenario: Frontend starts with agent down
- **WHEN** the frontend is started while the agent is unreachable
- **THEN** the frontend starts, serves the dashboard page, and shows the backend-unreachable state instead of failing to start

#### Scenario: Listen port already in use
- **WHEN** the configured listen address is already bound by another process at startup
- **THEN** the frontend exits with a non-zero status and an error naming the address

### Requirement: Server-side metric retrieval from the agent
The dashboard SHALL query the read-only agent server-side with the effective panel bounds and verified source ID. A named-series panel SHALL fetch once per required series. A dynamic panel SHALL fetch its family snapshots once per load. The initial page load SHALL use one source for all series and panels. The frontend SHALL verify source ownership of successful responses before using the points. Browser requests SHALL stay on the dashboard origin.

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
Named-series graphs in standard mode SHALL render smooth lines with translucent gradient fills. Charts SHALL use rounded value ticks and a horizontal grid. Legend chips SHALL retain each series' identity and color. A pointer over the plot SHALL reveal the nearest plotted sample timestamp with a crosshair and list the visible readings recorded at that exact timestamp. The chart SHALL highlight the matching legend entries and the hovered column when present. A single reading SHALL use the existing series and value format. Readings SHALL remain accessible to assistive technology.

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

### Requirement: Dense and long-range chart display
On named-series charts the dashboard SHALL bound rendered points per series while retaining first, last and bucket extrema and computing the scale and legend from all in-range readings. Windows of twelve hours or longer SHALL include the local calendar date on axis labels.

#### Scenario: Full day of second-resolution readings
- **WHEN** the viewer selects a day containing an isolated spike on a named-series chart
- **THEN** the chart retains the spike, true summary values, accessible hover inspection and date-aware ticks within its rendering budget

### Requirement: Series visibility selection
On panels configured with multiple named metric series, a plain legend-chip click SHALL isolate that series, and Ctrl or Cmd click SHALL toggle its visibility. Clicking the sole visible series SHALL restore all series. Hidden series SHALL remain as dimmed readable controls. Selection SHALL persist in the URL across refresh, sharing, history and zoom. Invalid selection SHALL show all series.

#### Scenario: Isolated metric
- **WHEN** the viewer isolates one metric
- **THEN** only that metric is fetched and drawn with its configured color, a fitted scale and its minimum, maximum and current value

#### Scenario: Multiple metrics
- **WHEN** the viewer modifier-clicks a hidden metric
- **THEN** that metric joins the visible set and only selected metrics are fetched

#### Scenario: Restore and recover
- **WHEN** All is selected, the last visible metric is removed or a URL contains an unknown metric
- **THEN** all configured metrics are shown

#### Scenario: Composed view
- **WHEN** a zoomed panel with a series selection refreshes in a non-UTC browser
- **THEN** it retains the selected metrics, colors, fixed bounds and local timestamps

## ADDED Requirements

### Requirement: Stacked dynamic family observations
A dynamic stacked panel SHALL use verified snapshots in its effective range. At each plotted timestamp, the stack SHALL sum only present visible observations, in descending value order from bottom to top. Equal values SHALL use ascending exact UTF-8 category order. Each layer SHALL represent its own category value and retain its category identity and color when its position changes. When selected, stacked columns SHALL be separate timestamp-aligned bars. The panel SHALL omit layers for absent categories, leave a gap at a successful empty snapshot, and display actual zero and isolated observations at their recorded timestamps. It SHALL provide source-proven exact times and original category readings in inspection. Legend categories SHALL include those observed anywhere in the range. Latest values SHALL refer to the latest successful snapshot, with **No observation** shown for absence. Summaries SHALL exclude absent observations and include explicit zero.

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
- **THEN** the empty result breaks the stack, the zero has an inspectable observation, and absent legend categories show no latest observation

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

### Requirement: Source-proven dynamic panel retrieval
A dynamic panel SHALL verify the selected family, requested time bounds, snapshot validity, and source proof before displaying data. An unavailable dynamic route, invalid payload, range-limit or overload response SHALL show a panel state appropriate to the failure. A verified range-limit or overload response SHALL NOT mark the agent unreachable. Ordinary panels SHALL continue to render verified data for the current source. A verified source conflict SHALL invalidate old data from all panels and follow the existing source transition rules. The frontend SHALL process at most two dynamic histories at once and SHALL include admission wait in the existing agent timeout.

#### Scenario: Old agent or invalid family response
- **WHEN** a dynamic route is unavailable or returns invalid snapshots while ordinary data proves the current source
- **THEN** the dynamic panel explains the data failure and ordinary panels remain usable

#### Scenario: Source conflict in a mixed dashboard
- **WHEN** dynamic or ordinary requests for A overlap a verified switch to B
- **THEN** the whole assembled view or outgoing display is invalidated and neither renderer presents A's readings under B

#### Scenario: Accepted shorter range
- **WHEN** a wide dynamic request is refused by the history limit and the viewer narrows the time bounds
- **THEN** the limit state stays local to the affected panel, and a successful verified response replaces it with the requested chart

#### Scenario: Concurrent dynamic panels
- **WHEN** more dynamic panels need data than the frontend can process at once
- **THEN** admission waits within each existing timeout and releases capacity after completion or cancellation

### Requirement: Dynamic series selection and investigation state
Dynamic legends SHALL support click-to-isolate and Ctrl/Cmd visibility toggles. The default and exclusion views SHALL show newly observed categories. An explicit inclusion filter SHALL keep its exact identities when categories leave and reenter the range. Restore-all SHALL be available when an active filter leaves no visible observations. The filter SHALL remain scoped to its family and preserve exact UTF-8 identity in shared URLs, history and native chart links. An invalid, oversized or different-family filter SHALL restore all. An edit generating a request target larger than 8 KiB in the current view or native link SHALL keep its prior selection and show a sharing-size message. Restoring all SHALL be available.

Dynamic panels SHALL support existing range, calendar, refresh, Reset, browser history, standalone chart and compact-axis behavior. A local zoom SHALL use only complete original snapshots for the requested inclusive bounds and verified panel, family and source. Otherwise it SHALL fetch that period through the source-bound fragment path. Local rendering SHALL preserve original snapshot membership, gap geometry, numeric values, state and freshness semantics.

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
