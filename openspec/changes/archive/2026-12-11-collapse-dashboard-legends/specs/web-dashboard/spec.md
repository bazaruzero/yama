## ADDED Requirements

### Requirement: Independent dashboard legend disclosure

With scripting enabled, each dashboard panel with legend entries SHALL start with its entries collapsed. The control SHALL span the divider below the plot and display only a centered downward chevron between two thin rules, with no visible label, count or palette, including during filtering. Activation SHALL reveal the table inline and point the chevron up. A second activation SHALL close only that panel's legend. A standalone chart SHALL always show its legend entries without the divider or control. A panel without legend entries SHALL reserve no legend space.

The control SHALL support pointer, touch, Enter and Space, provide a panel-specific accessible name and expansion state, and exclude collapsed rows from keyboard navigation. Disclosure SHALL NOT change plot data, inspection, selections, chart links, URLs or history, or request data. Each panel SHALL retain its disclosure state for the loaded dashboard through polling, manual refresh, range changes, series selection, local and fetched zoom and Reset. Panel replacement SHALL preserve keyboard focus on a surviving control or series without moving focus from elsewhere.

#### Scenario: Independent controls and reload

- **WHEN** a dashboard contains a single metric, a named multi-series panel and a dynamic family
- **THEN** all nonempty legends start closed, opening two and closing one leaves only the other open, and reloading the dashboard starts them closed again

#### Scenario: Initial rendering and script availability

- **WHEN** the dashboard renders before its deferred scripts finish loading
- **THEN** the entries remain collapsed and the divider replaces its reserved space without shifting following panels
- **AND** if scripting is disabled, the server-rendered labeled summaries remain readable without requiring activation

#### Scenario: Refresh and navigation

- **WHEN** an operator opens a legend, selects a series, waits for a poll, manually refreshes, changes range, zooms locally or through a request and resets the range
- **THEN** the legend remains open through each redraw, a surviving focused control retains focus, and a separate collapsed legend stays closed
- **AND** the series filter and chart link keep their established behavior regardless of disclosure

#### Scenario: Accessible inspection

- **WHEN** the operator opens a legend with Enter and closes it with Space or activates its divider by touch
- **THEN** the control reports the correct state, closed entries cannot receive keyboard focus and plot inspection still works without opening the legend
- **AND** toggling alone creates no data request or navigation

#### Scenario: Standalone investigation

- **WHEN** a filtered panel with a collapsed legend opens in a separate tab or an operator uses a direct standalone link
- **THEN** the standalone page shows the full legend without a disclosure control, including after refresh or zoom, and leaves the dashboard unchanged

#### Scenario: Empty or unavailable series

- **WHEN** no legend entries exist or an active filter leaves no visible observations
- **THEN** no empty divider appears for an absent legend and existing messages, warnings and any Show all series action remain available outside the collapsible content

### Requirement: Compact chart legend table

With scripting enabled, the dashboard and standalone chart SHALL arrange legend entries in a compact table with Series, Current, Min, Max and Mean in that order. Rows SHALL preserve their series color, full identity, order, existing statistics, units and precision. Numeric cells SHALL align to the right and maintain separation between adjacent values. An unavailable statistic SHALL display a dash. Actual zero readings SHALL retain their numeric representation. Rows SHALL retain existing click-to-isolate, Ctrl/Cmd toggles, dimmed selections and inspection highlights. Long names and large values SHALL remain readable without horizontal page overflow or clipped content.

#### Scenario: Comparing dynamic categories

- **WHEN** the selected range contains seven categories and only four occur in the last successful snapshot
- **THEN** all seven rows appear, the three missing current readings show a dash, earlier statistics remain available and a measured zero still reads as zero

#### Scenario: Responsive rendering and redraw parity

- **WHEN** a named or dynamic graph renders initially, refreshes or redraws from local samples, including at a narrow phone width
- **THEN** the same columns and series controls remain available for the applicable data, including rates and missing values
- **AND** a large legend preserves access to the final row and a usable plot in the standalone view

## MODIFIED Requirements

### Requirement: Stacked dynamic family observations
A dynamic stacked panel SHALL use verified snapshots in its effective range. In raw mode at each timestamp the stack SHALL sum only present visible observations, in descending value order from bottom to top. Equal values SHALL use ascending exact UTF-8 category order. Each layer SHALL retain its category identity and color. Stacked columns SHALL be separate timestamp-aligned bars. At raw resolution the panel SHALL omit absent categories, break the plot at a successful empty snapshot and show isolated positive observations at their recorded times. Recorded zeros SHALL be inspectable, with no painted column segment and a zero mark on a stacked area. Raw inspection SHALL give source-proven original timestamps and readings.

In interval mode the same stacked area or column SHALL rank visible categories by their separate observed means, with the same tie rule. It SHALL omit a category whose interval has no measurements. A wholly empty interval SHALL be a gap. Interval inspection SHALL report the bounds and category means. In both modes the legend SHALL include every category observed in the verified range. A category SHALL show a current value only if present in the latest successful snapshot, including a measured zero. Range statistics SHALL include explicit zeros and exclude absent measurements.

The stack SHALL support non-negative observations of one base type in the selected range. The panel SHALL explain a mixed observed base type, a negative visible sample or a non-finite observed or displayed stack total. It SHALL distinguish no snapshots, successful snapshots without categories, and no selected categories. Valid dense histories within the representable category count SHALL use the common interval rule.

#### Scenario: Counts determine each column's order
- **WHEN** a raw sample reports Lock equal to 10, IO equal to 5, and CPU equal to 3
- **THEN** its stacked column shows Lock at the bottom, IO next, and CPU at the top
- **AND** hovering within the painted Lock band identifies Lock and reports 10
- **AND** a later column orders its categories by its own readings and retains their colors

#### Scenario: Category disappears and returns
- **WHEN** a raw chart shows Lock at 8 at T1, absent at T2 and at 4 at T3
- **THEN** its layer breaks at T2 and inspection offers its own measured values only at its observed times

#### Scenario: A lower layer disappears while the stack remains active
- **WHEN** a lower category disappears between two visible raw snapshots on a stacked area chart
- **THEN** every layer transitions at the shared midpoint and the observed stack fills from the baseline to its total on both sides
- **AND** inspection supplies no reading for the missing category at the second snapshot

#### Scenario: Empty snapshot is a gap and zero is inspectable
- **WHEN** a raw chart contains a successful empty snapshot followed by a snapshot with CPU equal to zero
- **THEN** the empty result breaks the stack, the zero remains inspectable without a painted column segment or marker, and absent legend categories have no current value displayed

#### Scenario: Stable history through changing membership
- **WHEN** a family reorders rows, adds a category or stops returning one
- **THEN** previously observed categories keep their identities and colors, and they remain in the legend while their history is in range

#### Scenario: Wait categories on both sides of a band
- **WHEN** the `wait_activity` chart includes `Client` and `Lock` with `LWLock` between them
- **THEN** each category has a distinct color in its band and legend, and local zoom keeps those colors

#### Scenario: Signed sample or cumulative value
- **WHEN** a selected family contains a negative visible reading or contains non-negative cumulative counters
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
- **THEN** their layers are ordered by ascending exact UTF-8 category key and inspection identifies each category's own mean

#### Scenario: Latest snapshot has no reading for a category
- **WHEN** a category was observed earlier in the selected period and is absent from the latest successful snapshot
- **THEN** its legend entry displays the name, color, visibility control, and range statistics
- **AND** the enhanced legend table shows a dash in the Current cell
- **AND** the server-rendered fallback without scripting omits the current-value element and any placeholder

#### Scenario: Latest successful snapshot is empty
- **WHEN** the selected range ends on a successful empty snapshot after earlier observations
- **THEN** the legend retains the observed categories and their range statistics with no current values
