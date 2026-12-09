## Purpose

Describe current-value display in the dynamic chart legend.

## MODIFIED Requirements

### Requirement: Stacked dynamic family observations
A dynamic stacked panel SHALL use verified snapshots in its effective range. At each plotted timestamp, the stack SHALL sum only present visible observations, in descending value order from bottom to top. Equal values SHALL use ascending exact UTF-8 category order. Each layer SHALL represent its own category value and retain its category identity and color when its position changes. When selected, stacked columns SHALL be separate timestamp-aligned bars. The panel SHALL omit layers for absent categories, leave a gap at a successful empty snapshot, and show isolated positive observations at their recorded timestamps. Recorded zeros SHALL remain available in inspection. Stacked columns SHALL omit painted shapes for recorded zeros. Stacked areas SHALL mark recorded zeros. It SHALL provide source-proven exact times and original category readings in inspection. Legend categories SHALL include those observed anywhere in the range. The legend SHALL display a current value only when a category has a reading in the latest successful snapshot, including explicit zero. An absent latest value SHALL leave the name, color, visibility control, and range statistics displayed. Summaries SHALL exclude absent observations and include explicit zero.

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
- **THEN** the empty result breaks the stack, the zero remains inspectable without a painted column segment or marker, and absent legend categories have no current value displayed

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

#### Scenario: Latest snapshot has no reading for a category
- **WHEN** a category was observed earlier in the selected period and is absent from the latest successful snapshot
- **THEN** its legend entry displays the name, color, visibility control, and range statistics without a current-value element or placeholder

#### Scenario: Latest successful snapshot is empty
- **WHEN** the selected range ends on a successful empty snapshot after earlier observations
- **THEN** the legend retains the observed categories and their range statistics with no current values
