## MODIFIED Requirements

### Requirement: Vertical chart unit label

A dashboard or standalone chart with a configured unit and a value axis SHALL display the unit once as plain text. It SHALL read from bottom to top, centered vertically beside the plot, to the left of the Y tick numbers. Charts without a unit SHALL retain their existing layout and reserve no space for a label. Views without a value axis SHALL omit the label.

Outside explicit typed presentation settings a unit SHALL remain independent of compact labels, legends, tooltips, thresholds, rate formatting and numeric calculations. Refreshes, series changes, zoom and resize SHALL retain the correct label without obscuring values or disrupting plot alignment, inspection or drag selection. Long text SHALL stay within the space for the label and the full text SHALL remain available.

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

### Requirement: Decimal chart summaries and range mean
Tooltip and legend values SHALL display large numbers in full decimal notation. For recorded metric values, the current, minimum, maximum and tooltip displays SHALL retain their existing precision unless an explicit presentation precision applies. Y-axis captions SHALL use the existing display by default and MAY use the explicitly selected per-panel compact view. Caption formatting SHALL NOT alter metric values, axis domains or summary arithmetic. Each visible named series or dynamic category with readings SHALL show its minimum, maximum and arithmetic mean over its own observations within the effective panel range, before display averaging. A named rate series SHALL use valid unrounded rates from pairs inside that range. A stacked series SHALL use its individual values, independent of the other layers. A measured zero SHALL count. A named series with no usable observations SHALL have no numeric range statistics. The effective range SHALL use the active dashboard zoom first, then a valid panel override, then the dashboard selection. Means SHALL display two decimal places by default. An explicit presentation precision SHALL apply to readings, means and threshold captions. Halfway values SHALL round away from zero. Out-of-range readings and missing observations SHALL NOT contribute.

#### Scenario: Large current value
- **WHEN** a visible series has a current value of 1809010
- **THEN** the legend shows 1809010 in decimal notation

#### Scenario: Mean across a selected period
- **WHEN** the selected window contains readings 1, 1 and 2 for a series or category
- **THEN** its legend shows mean 1.33 on the initial render and after browser-local redraws covering the same readings

#### Scenario: Compact captions preserve full readings
- **WHEN** compact mode displays a tick for 12000 as 12K
- **THEN** a sample of 12000 retains its existing full decimal tooltip and legend formatting, with unchanged numeric domain and original sample positions

#### Scenario: Named wait counts in one stack
- **WHEN** a selected range contains CPU readings of 0, 2 and 1 and Lock readings of 8 and 4 with one missing observation
- **THEN** CPU shows a minimum of 0, a maximum of 2 and a mean of 1.00
- **AND** Lock shows a minimum of 4, a maximum of 8 and a mean of 6.00

#### Scenario: Rates with a reset and a constant counter
- **WHEN** over the selected period a transaction series has valid rates of 20, 5 and 0 per second followed by a reset and a second series has only valid rates of zero
- **THEN** the first series has no current rate and shows a minimum of 0.00/s, a maximum of 20.00/s and a mean of 8.33/s
- **AND** the second series shows 0.00/s for its current value and all three statistics

#### Scenario: Zoom and refresh with several selected series
- **WHEN** an operator narrows a chart with multiple named series to exclude an earlier peak
- **THEN** the dashboard and standalone legends use only the new range for each series' minimum, maximum and mean on local redraw, refresh and a fetched view of the same bounds
- **AND** hidden named series and those with no usable points display no numeric statistics

### Requirement: Rate display for named counter series

For each visible series on a rate graph, the dashboard and standalone chart SHALL calculate a rate for two consecutive original readings from the same verified source and within the inclusive effective range. The first reading SHALL establish a baseline. For a valid pair, the plotted value SHALL be the increase divided by the elapsed seconds, including fractional seconds, at the later timestamp. Missed collections SHALL extend the elapsed interval. A decrease SHALL establish a new baseline and create a gap in the line and fill or omit the column segment. A non-increasing timestamp or a non-finite computed rate SHALL yield no rate for that pair. A measured zero SHALL remain inspectable.

Full-resolution positions and display budgets SHALL use valid rates. Completeness for local zoom SHALL use original readings. Dense views SHALL average valid rates assigned by their later timestamps using the existing interval rules. A rate line and its fill SHALL break across a reset, including when consecutive display intervals have their last and first contributing rates on opposite sides of a reset. A dense column SHALL contain a series segment only when its interval has a valid rate. Thresholds and axis scale SHALL use the plotted units per second. The legend and hover readings SHALL display rates with the configured presentation precision, defaulting to two decimal places, and identify the units per second. Halfway values SHALL round away from zero. Rate calculations, interval aggregation, and plot geometry SHALL use the original precision.

The legend SHALL use valid rates before averaging. The current value for each visible series SHALL be available when its latest reading completes a valid pair. An effective range containing no valid pair across the visible series SHALL show a no-data state. A local zoom and a fetched view of the same effective bounds SHALL yield the same rates, gaps, and summaries. Zoom, refresh, series selection and history SHALL preserve these semantics.

#### Scenario: Irregular cadence and reset

- **WHEN** readings of 1000, 1050, 1150, 1200, 1200, 15 and 65 arrive at seconds 0, 5, 10, 20, 25, 30 and 35
- **THEN** the rates at seconds 5, 10, 20, 25 and 35 are 10, 20, 5, 0 and 10 per second
- **AND** there is a gap at the reset and the legend mean is 9.00 per second

#### Scenario: Latest reading resets one series

- **WHEN** commits decrease while rollbacks continue increasing on a rate stack
- **THEN** rollbacks have a segment and current rate at that timestamp and commits have neither
- **AND** historical rate summaries for commits remain available

#### Scenario: Display of fractional rates

- **WHEN** the latest rate is 2.999398685050719 per second
- **THEN** the legend and sample tooltip show 3.00 per second after initial rendering, refresh, and local zoom
- **AND** summaries and chart positions are calculated from the unrounded rates

#### Scenario: Zoom and exact range

- **WHEN** an operator zooms the irregular example to seconds 5 through 20 inclusive
- **THEN** 1050 becomes the baseline and the resulting rates are 20 and 5 per second, with mean 12.50
- **AND** local reuse of verified originals and an exact fetch agree

#### Scenario: Dense view

- **WHEN** the display interval from second 20 up to second 30 contains rates of 5 and 0
- **THEN** the plotted mean is 2.5 per second and inspection identifies the interval
- **AND** a full-resolution zoom including the predecessor shows both rates separately

#### Scenario: Insufficient readings or source transition

- **WHEN** the effective range contains only a baseline for each visible series, including after a source change
- **THEN** the panel shows no data for the rate and uses only the new source for subsequent pairs

## ADDED Requirements

### Requirement: Aligned counter percentages

A counter ratio SHALL combine increases only on identical consecutive intervals, identities and verified sources. The denominator SHALL be either the second increase or both increases added. The dashboard SHALL multiply the fraction by 100. A decrease, reported member reset, invalid pair, absent input or zero total denominator SHALL produce no invented percentage. With member aggregation the dashboard SHALL sum the eligible numerators and denominators over the same members before dividing and identify partial coverage.

#### Scenario: Rollback share
- **WHEN** two rollbacks occur within 100 transactions over the same interval
- **THEN** the result is 2 percent

#### Scenario: Weighted hit percentage
- **WHEN** matched databases contribute 9 hits out of 10 accesses and 1 hit out of 90
- **THEN** the hit percentage from the combined counts is 10

#### Scenario: Mismatched endpoints
- **WHEN** two pairs have the same end but different starts
- **THEN** the chart has no ratio for that interval

### Requirement: Signed gauge lookback

A signed change SHALL use the most recent actual gauge sample at or before the target lookback time within its age tolerance. The default tolerance SHALL be zero. Pre-selection samples MAY supply baselines only. A missing or stale baseline or interrupted family identity SHALL yield no result. The optional time basis SHALL divide the signed difference by the actual elapsed time measured in those units.

#### Scenario: A falling gauge
- **WHEN** a gauge falls from 10 to 9 GB in two hours
- **THEN** the change is -1 GB, or -0.5 GB per hour when normalized

#### Scenario: Stale sample
- **WHEN** the only baseline is older than the target plus permitted age
- **THEN** the result remains unknown

### Requirement: Derived chart presentation and coverage

The dashboard SHALL calculate over original samples before reduction and presentation rounding. It SHALL convert bytes to decimal MB or GB exactly once, including per-second displays, with thresholds in the resulting units. Precision SHALL affect presentation without changing the input or arithmetic. Summaries, displayed levels, inspection and axes SHALL use the same scale. Typed histories SHALL be bounded and source-verified and SHALL discard incomplete reads. Range changes, refresh, Reset and standalone views SHALL use complete verified evidence for their selection or request it again.

#### Scenario: Throughput
- **WHEN** the counter rises by 5000000 bytes over five seconds
- **THEN** the display is 1 MB/s and a threshold of 1 remains 1

#### Scenario: Wrong type or source
- **WHEN** a typed input has an incompatible type or a different source
- **THEN** no derived value is shown from the incompatible data
