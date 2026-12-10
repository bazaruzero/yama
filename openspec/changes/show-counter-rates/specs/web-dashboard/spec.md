## Purpose

Display rates per second for configured counter graphs and support investigation at every chart resolution.

## ADDED Requirements

### Requirement: Rate display for named counter series

For each visible series on a rate graph, the dashboard and standalone chart SHALL calculate a rate for two consecutive original readings from the same verified source and within the inclusive effective range. The first reading SHALL establish a baseline. For a valid pair, the plotted value SHALL be the increase divided by the elapsed seconds, including fractional seconds, at the later timestamp. Missed collections SHALL extend the elapsed interval. A decrease SHALL establish a new baseline and create a gap in the line and fill or omit the column segment. A non-increasing timestamp or a non-finite computed rate SHALL yield no rate for that pair. A measured zero SHALL remain inspectable.

Full-resolution positions and display budgets SHALL use valid rates. Completeness for local zoom SHALL use original readings. Dense views SHALL average valid rates assigned by their later timestamps using the existing interval rules. A rate line and its fill SHALL break across a reset, including when consecutive display intervals have their last and first contributing rates on opposite sides of a reset. A dense column SHALL contain a series segment only when its interval has a valid rate. Thresholds and axis scale SHALL use the plotted units per second. Inspection SHALL identify these units and preserve individual rate precision.

The legend SHALL use valid rates before averaging. The current value for each visible series SHALL be available when its latest reading completes a valid pair. An effective range containing no valid pair across the visible series SHALL show a no-data state. A local zoom and a fetched view of the same effective bounds SHALL yield the same rates, gaps, and summaries. Zoom, refresh, series selection and history SHALL preserve these semantics.

#### Scenario: Irregular cadence and reset

- **WHEN** readings of 1000, 1050, 1150, 1200, 1200, 15 and 65 arrive at seconds 0, 5, 10, 20, 25, 30 and 35
- **THEN** the rates at seconds 5, 10, 20, 25 and 35 are 10, 20, 5, 0 and 10 per second
- **AND** there is a gap at the reset and the legend mean is 9.00 per second

#### Scenario: Latest reading resets one series

- **WHEN** commits decrease while rollbacks continue increasing on a rate stack
- **THEN** rollbacks have a segment and current rate at that timestamp and commits have neither
- **AND** historical rate summaries for commits remain available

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

## MODIFIED Requirements

### Requirement: Interval means on time-series charts
In interval mode the web frontend SHALL divide the selected period into consecutive equal-duration intervals shared by all visible series, with a final interval clipped to the selection. It SHALL choose a width that fits both the time-position and plotted-value limits, and widen it when needed. On fixed bounds the same input SHALL produce the same intervals. Every original observation SHALL contribute to exactly one interval. An observation on an internal boundary SHALL belong to the following interval and one at the inclusive selection end SHALL belong to the last interval.

For each series or category the plotted value SHALL be the arithmetic mean of its own recorded values in that interval, including measured zeros. Missing series or snapshots SHALL NOT insert a zero or disqualify observations from their peers. A rate graph SHALL average valid calculated rates. Other counter graphs SHALL average cumulative readings in their original displayed unit. The data marks and interval readout SHALL present only those per-series means and interval bounds alongside any existing configured threshold inspection. Each occupied interval SHALL draw one line value, one column value or one stack segment value per observed visible series. For each series, an interval with no observations SHALL leave a gap without line or area interpolation across it. Range statistics SHALL weight original observations independently of interval sizes and sample counts.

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
