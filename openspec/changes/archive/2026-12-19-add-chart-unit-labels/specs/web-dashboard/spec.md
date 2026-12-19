## Purpose

Identify the unit of the plotted values alongside the Y axis.

## ADDED Requirements

### Requirement: Vertical chart unit label

A dashboard or standalone chart with a configured unit and a value axis SHALL display the unit once as plain text. It SHALL read from bottom to top, centered vertically beside the plot, to the left of the Y tick numbers. Charts without a unit SHALL retain their existing layout and reserve no space for a label. Views without a value axis SHALL omit the label.

A unit SHALL remain independent of compact labels, legends, tooltips, thresholds, rate formatting and numeric calculations. Refreshes, series changes, zoom and resize SHALL retain the correct label without obscuring values or disrupting plot alignment, inspection or drag selection. Long text SHALL stay within the space for the label and the full text SHALL remain available.

#### Scenario: Chart units beside the ticks

- **WHEN** an operator views a percentage chart and opens a rate chart with `unit: "calls/second"` in its own tab
- **THEN** each chart shows its own vertical unit to the left of the numbers
- **AND** the rate caption appears exactly as supplied without an extra suffix

#### Scenario: Units remain attached to the graph

- **WHEN** an operator changes compact mode, filters a family chart, zooms using loaded samples or refreshes the view
- **THEN** each plotted chart retains exactly its configured unit and its usual numeric formats

#### Scenario: Unlabeled and empty charts

- **WHEN** a chart has no configured unit or displays only a time axis during loading, a failure or an empty result
- **THEN** it displays no unit and keeps its previous dimensions
- **AND** a configured label returns when a value axis returns

#### Scenario: Long text in a narrow view

- **WHEN** a unit contains markup-like text and exceeds the available plot height
- **THEN** it is treated as text and the full caption is available without covering the ticks, data, time axis or legend

## MODIFIED Requirements

### Requirement: Per-panel compact Y-axis view
Each dashboard and standalone panel SHALL have a default-off square compact-label toggle with a centered inward-arrow icon before the Reset/new-tab pair. It SHALL use the existing orange active styling when enabled, without a checkmark or reserved checkmark space, and provide an accessible pressed state, English name/tooltip and keyboard operation. Each panel SHALL be independent. The compact toggle SHALL have no graph configuration field. It SHALL preserve any configured unit label and SHALL NOT convert values or supply a unit.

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
- **WHEN** a graphs file omits the unit, sets a chart unit or supplies an unsupported field such as `compact_y_axis` or `units`
- **THEN** charts with or without a unit are valid and unsupported fields remain rejected
