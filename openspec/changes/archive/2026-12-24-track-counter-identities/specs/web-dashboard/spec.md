## MODIFIED Requirements

### Requirement: Dynamic counter rates and per-member resets

A family rate chart SHALL use adjacent successful snapshots of one verified counter family within the inclusive selected range, whether collected independently or as a group output. For an exact key (the canonical identity when configured) present in both, it SHALL plot the finite nonnegative increase divided by positive elapsed seconds, including fractions, at the later timestamp. Row order, colors, selection, role and legend position SHALL NOT determine identity. Each source and range starts with no baseline. A decrease, non-increasing timestamp, invalid rate, missing key or explicit reset SHALL yield no rate for that member. A returning member needs a new baseline. An empty snapshot breaks continuity for every member. A missed poll extends elapsed time.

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

### Requirement: Observed counter changes

A delta chart SHALL subtract consecutive original observations inside one inclusive selection on one verified source for each named counter or exact family key (canonical identity when configured) before stacking, reduction and display filtering. Inspection SHALL label each raw pair's actual interval ending at the later observation. The first point, a decrease, a reported family reset under the rate reset rule, a non-finite difference or non-positive elapsed time SHALL yield no value. A missed poll extends the interval. A missing key or empty successful frame SHALL break continuity. A family of gauges SHALL produce a clear type error. A measured zero SHALL remain inspectable. Summaries and Current SHALL use the original valid differences, with no Current for an invalid latest pair.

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

## ADDED Requirements

### Requirement: Stable family identity

With `identity_keys` enabled the dashboard SHALL interpret `v1:id:generation:label` by splitting the first three separators. The nonempty ID and optional generation together identify a member of one verified source. The most recent nonempty label in the selection SHALL be displayed safely. Reset evidence, palette and selection SHALL match the same identity. Plain legacy keys SHALL be distinct from structured identities. Malformed reserved keys or duplicate identities in a snapshot SHALL prevent misleading values.

#### Scenario: Rename and replacement
- **WHEN** the label changes for an ID and later a different ID or generation reuses that label
- **THEN** only the rename continues the prior series

#### Scenario: Reset across a rename
- **WHEN** a matching reset marker reports a reset between readings of 100 and 130 with different labels
- **THEN** the pair is suppressed without affecting peers

### Requirement: Compatible member totals

A `sum_members` graph SHALL sum only valid changes or rates for the same adjacent snapshot times before display reduction. It SHALL expose partial coverage when members enter, leave or lose continuity. An interval without valid pairs SHALL leave a gap. A measured zero SHALL remain inspectable. Inspection SHALL preserve partial coverage through dense reduction and range changes. Covered local zoom, fresh requests, refresh, Reset and standalone views SHALL agree for the same selection. Graphs marked `aggregate_only` SHALL warn that membership and individual resets may be hidden.

#### Scenario: Reset with a valid peer
- **WHEN** a reported reset affects A while B contributes two events
- **THEN** the total shows two with partial coverage

#### Scenario: Missing members and zero
- **WHEN** a member disappears while a valid peer reports zero change
- **THEN** the total is a partial zero
- **AND** if the peer were absent too the total would be unknown
