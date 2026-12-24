## MODIFIED Requirements

### Requirement: Server-side metric retrieval from the agent
The dashboard SHALL query the read-only agent server-side with the effective panel bounds and verified source ID. A named-series panel SHALL fetch once per required series. A dynamic panel SHALL request its full family window and any configured reset family on demand, with at most one request per family for that window. It SHALL fetch smaller windows only following a verified dynamic history size refusal for a required family. The web frontend SHALL calculate display intervals from verified original readings. The dashboard SHALL discover and verify its source without reading any metric history while serving the initial dashboard HTML. After successful source verification the browser SHALL request the ungrouped panels from the frontend on initialization. All subsequent reads SHALL use the verified source of that document. A standalone chart SHALL request its own history on entry. The frontend SHALL verify source ownership of successful responses before using the points. Browser requests SHALL stay on the dashboard origin.

#### Scenario: Browser-origin-only data flow
- **WHEN** the viewer selects a range
- **THEN** the frontend retrieves source-bound data and serves the chart from the dashboard origin

#### Scenario: Agent queried with the default fifteen-minute range
- **WHEN** an inheriting category panel first opens without a valid time range selection and source discovery succeeds
- **THEN** the frontend queries open inheriting panels for the last fifteen minutes with the verified source ID
- **AND** a subsequent refresh advances both rolling bounds while keeping the same duration

#### Scenario: Agent queried with the one-hour range
- **WHEN** a category opens with `range=1h` and source discovery succeeds
- **THEN** the frontend queries open inheriting panels for the last hour with the verified source ID

#### Scenario: Fixed period
- **WHEN** a panel with fixed bounds polls twice with the same current source
- **THEN** both requests use the same inclusive timestamps and source

#### Scenario: Agent cannot establish provenance
- **WHEN** the agent lacks discovery support, returns an invalid descriptor, or cannot prove the expected source for a data response
- **THEN** the affected view shows unavailable data and displays no unverified readings

### Requirement: Independent dynamic family lines

A family panel configured to use lines SHALL draw an independent series for each visible category observed in the verified range. A point SHALL use the category's own reading (valid calculated rate when enabled, recorded value otherwise) at the snapshot timestamp or its observed mean at the display interval midpoint. The axis SHALL cover the displayed values including finite signed values and configured thresholds. Dynamic counters SHALL use their recorded units unless rates are enabled. For rates, only valid pairs supply readings for drawing, inspection and summaries. If nonempty snapshots span more than one base type, the panel SHALL explain the type change and keep the series legend available.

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
Dynamic stacks SHALL use verified snapshots in the effective range. With rates enabled, only valid per-key rates SHALL supply readings, including for means, rankings, summaries and inspection. The legend SHALL still include original keys without a valid pair. At each timestamp sum only present visible readings. Stacked columns SHALL rank values in descending order from bottom to top, breaking ties by ascending exact UTF-8 key. Areas SHALL follow the configured inherited group order when enabled. Other areas SHALL use configured priorities from bottom to top followed by all remaining exact UTF-8 keys in ascending order. Missing priorities SHALL reserve no space. Hiding, restoring and changing values SHALL preserve the relative area order. In raw mode each successful empty snapshot SHALL end the area at zero thickness and supply no column. A recorded zero SHALL remain inspectable without a painted column segment or an area point marker. Inspection SHALL identify original timestamps and observations and distinguish any smoothed value.

In interval mode the stacked column SHALL rank visible categories by their separate observed means with the same tie rule. The area SHALL keep its raw layer order. It SHALL omit a category whose interval has no measurements from the base data. A wholly empty interval SHALL be a gap. Interval inspection SHALL report the bounds and category means. In both modes the legend SHALL include every category observed in the verified range. A category SHALL show a current value only if present in the latest successful snapshot, including a measured zero. Range statistics SHALL include explicit zeros and exclude absent measurements.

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
- **WHEN** a selected family contains a negative visible reading or contains non-negative cumulative counters with rates disabled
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

### Requirement: Dynamic counter rates and per-member resets

A family rate chart SHALL use adjacent successful snapshots of one verified counter family within the inclusive selected range, whether collected independently or as a group output. For an exact key present in both, it SHALL plot the finite nonnegative increase divided by positive elapsed seconds, including fractions, at the later timestamp. Row order, colors, selection, role and legend position SHALL NOT determine identity. Each source and range starts with no baseline. A decrease, non-increasing timestamp, invalid rate, missing key or explicit reset SHALL yield no rate for that member. A returning member needs a new baseline. An empty snapshot breaks continuity for every member. A missed poll extends elapsed time.

A configured reset family SHALL supply verified gauge snapshots on the same source and bounds. A matching observation collected after the earlier counter sample and through the later one that reports a reset time in Unix seconds later than the earlier sample SHALL invalidate the pair, even on an increase. Old reset times, unknown keys and an empty successful reset history SHALL NOT invalidate unrelated pairs. Both histories SHALL share admission, deadline, cancellation and the existing splitting limits. A failed read SHALL prevent partial publication. A source conflict SHALL invalidate the view. The frontend SHALL account for each logical family read with the existing dashboard diagnostics. It SHALL explain incompatible types on the panel without displaying misleading values.

Rate calculation SHALL precede ranking, stacking, interval means, smoothing and rounding. Inspection and statistics SHALL use valid rates with named-rate precision. Current SHALL require a valid pair at the latest snapshot. Zero SHALL remain inspectable. Missing pairs SHALL NOT contribute zeros. Lines SHALL break across a discontinuity even at adjacent interval boundaries. With no valid visible pairs, the panel SHALL show no data. Local zoom, Reset, refresh, series selection, a fresh request and a standalone chart SHALL agree for the same range. Local reuse SHALL require complete verified original coverage within existing budgets.

Area smoothing SHALL respect a visible member's counter decrease or reported reset, including between adjacent occupied display intervals. With `smoothing_missing: zero`, estimates SHALL NOT fill a reset or carry readings across it. An ordinary membership change SHALL retain the configured missing-member policy.

#### Scenario: Irregular polls and membership
- **WHEN** at seconds 0, 5, 15, 20 and 25, A reports 100, 125, 155, 4 and 14 while B reports 40, 40, absent, 80 and 85
- **THEN** A supplies 5, 3 and 2 per second at 5, 15 and 25 and B supplies 0 and 1 at 5 and 25
- **AND** selecting seconds 15 through 25 leaves only the last rate for each database

#### Scenario: Empty collection and reappearance
- **WHEN** an empty counter snapshot separates two populated snapshots
- **THEN** the later one supplies baselines only, with no current rates until a valid pair follows

#### Scenario: Busy database resets between samples
- **WHEN** A rises from 100 to 130 over five seconds but reports a reset two seconds into the interval, while B rises from 40 to 50 with an old reset time
- **THEN** only B contributes 2 per second and A has no current rate
- **AND** A rising to 140 five seconds later contributes 2 per second if no further reset is reported

#### Scenario: Sparse history and changing roles
- **WHEN** the gauge has no new observations and a role change skips a poll on the same verified source
- **THEN** each continuing key uses the full elapsed interval and a new source requires a fresh baseline

#### Scenario: Split retrieval or failure
- **WHEN** either family needs smaller windows
- **THEN** adjacent pairs across a split include the matching reset evidence exactly once
- **AND** failure of a later piece withholds this chart until recovery and a source conflict invalidates the previous source

#### Scenario: Wrong family type
- **WHEN** the requested rate family contains a gauge or the reset family contains a counter
- **THEN** the panel identifies the required type and displays no calculated rates

#### Scenario: Dense ranges
- **WHEN** valid rates of 5 and 0 share a display interval with an invalid pair
- **THEN** the mean is 2.5 per second and the legend retains the two valid original rates for its statistics

#### Scenario: Active smoothing across a reset
- **WHEN** a reset separates adjacent display means of 2.5 and 2 for A while B keeps reporting
- **THEN** the smoothed values for A on either side exclude readings across the reset and B retains its measured rates
- **AND** with a shared smoothing window, a raw snapshot containing the reset has no estimated reading for A, including after local zoom
