## MODIFIED Requirements

### Requirement: Interval means on time-series charts
In interval mode the web frontend SHALL divide the selected period into consecutive equal-duration intervals shared by all visible series, with a final interval clipped to the selection. It SHALL choose a width that fits both the time-position and plotted-value limits, and widen it when needed. On fixed bounds the same input SHALL produce the same intervals. Every original observation SHALL contribute to exactly one interval. An observation on an internal boundary SHALL belong to the following interval and one at the inclusive selection end SHALL belong to the last interval.

For each series or category the base interval value SHALL be the arithmetic mean of its own recorded values in that interval, including measured zeros, except that Housekeeping Duration SHALL use the maximum and Housekeeping Space Reclaimed SHALL sum observed reductions for each reason. Missing series or snapshots SHALL NOT insert a zero or disqualify observations from their peers. A rate graph SHALL average valid calculated rates. A delta graph SHALL sum valid increases and flag incomplete coverage. Untransformed counter graphs SHALL average cumulative readings in their original displayed unit. The data marks and inspection SHALL use those per-series values and interval bounds alongside configured threshold inspection, subject to the stacked area display filter. Each occupied interval SHALL have one base line, column or stack value per observed visible series. A wholly unobserved interval SHALL remain a gap. Lines SHALL NOT interpolate across missing series intervals. Areas SHALL join adjacent occupied interval centers linearly. In the base profile a missing layer SHALL taper to zero thickness without adding a reading. A stack SHALL NOT bridge a wholly unobserved interval. Range statistics SHALL weight original observations independently of interval sizes and sample counts.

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

#### Scenario: Summarize housekeeping events

- **WHEN** an interval includes checks lasting 2 and 6 ms and recorded reductions of 2 and 6 MiB for age
- **THEN** show and identify a maximum of 6 ms and a sum of 8 MiB in interval inspection and accessible labels
- **AND** retain the original sample statistics in the legend

### Requirement: Independent dynamic family lines

A family panel configured to use lines SHALL draw an independent series for each visible category observed in the verified range. A point SHALL use the category's own reading (valid calculated rate or delta when enabled, recorded value otherwise) at the snapshot timestamp or its observed mean (sum for deltas) at the display interval midpoint. The axis SHALL cover the displayed values including finite signed values and configured thresholds. Dynamic counters SHALL use their recorded units unless rates or deltas are enabled. For rates and deltas, only valid pairs supply readings for drawing, inspection and summaries. If nonempty snapshots span more than one base type, the panel SHALL explain the type change and keep the series legend available.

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

### Requirement: Stacked dynamic family observations
Dynamic stacks SHALL use verified snapshots in the effective range. With rates or deltas enabled, only valid per-key results SHALL supply readings, including for means, rankings, summaries and inspection. The legend SHALL still include original keys without a valid pair. At each timestamp sum only present visible readings. Stacked columns SHALL rank values in descending order from bottom to top, breaking ties by ascending exact UTF-8 key. Areas SHALL follow the configured inherited group order when enabled. Other areas SHALL use configured priorities from bottom to top followed by all remaining exact UTF-8 keys in ascending order. Missing priorities SHALL reserve no space. Hiding, restoring and changing values SHALL preserve the relative area order. In raw mode each successful empty snapshot SHALL end the area at zero thickness and supply no column. A recorded zero SHALL remain inspectable without a painted column segment or an area point marker. Inspection SHALL identify original timestamps and observations and distinguish any smoothed value.

In interval mode the stacked column SHALL rank visible categories by their separate observed means (sums for deltas) with the same tie rule. The area SHALL keep its raw layer order. It SHALL omit a category whose interval has no measurements from the base data. A wholly empty interval SHALL be a gap. Interval inspection SHALL report the bounds and category means or delta sums. In both modes the legend SHALL include every category observed in the verified range. A category SHALL show a current value only if present in the latest successful snapshot, including a measured zero. Range statistics SHALL include explicit zeros and exclude absent measurements.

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
- **WHEN** a selected family contains a negative visible reading or contains non-negative cumulative counters with rates and deltas disabled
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

## ADDED Requirements

### Requirement: Observed counter changes

A delta chart SHALL subtract consecutive original observations inside one inclusive selection on one verified source for each named counter or exact family key before stacking, reduction and display filtering. Inspection SHALL label each raw pair's actual interval ending at the later observation. The first point, a decrease, a reported family reset under the rate reset rule, a non-finite difference or non-positive elapsed time SHALL yield no value. A missed poll extends the interval. A missing key or empty successful frame SHALL break continuity. A family of gauges SHALL produce a clear type error. A measured zero SHALL remain inspectable. Summaries and Current SHALL use the original valid differences, with no Current for an invalid latest pair.

Dense views SHALL sum valid differences by their end time within the existing chart limits. Inspection SHALL distinguish the sum, display bounds and partial coverage when a bucket includes a discontinuity. A bucket with no valid contribution for a series SHALL omit its reading. On complete bounded coverage local zoom SHALL require no agent read, discard the first incoming pair and agree with a fresh request. Reset, refresh and standalone presentation SHALL preserve these rules.

#### Scenario: Deadlock observations
- **WHEN** the readings at seconds 0, 5, 15, 20 and 25 are 7, 8, 10, 0 and 0
- **THEN** the observed counts are 1, 2 and 0 at seconds 5, 15 and 25
- **AND** a selection from second 15 through 25 contains just the last measured zero

#### Scenario: An incomplete bucket
- **WHEN** one bucket contains counts 1 and 2 and a counter decrease
- **THEN** it displays 3 events with a partial indication
- **AND** a longer interval between two successful observations alone does not mark it partial

#### Scenario: Family continuity
- **WHEN** a key disappears, returns, then increases by 4 while a peer reports a reset
- **THEN** the returning key contributes 4 only after reestablishing its baseline and the reset pair contributes nothing
