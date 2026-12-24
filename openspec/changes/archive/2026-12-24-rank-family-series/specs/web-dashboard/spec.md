## MODIFIED Requirements

### Requirement: Independent dynamic family lines

A family panel configured to use lines SHALL draw an independent series for each visible category observed in the verified range, restricted to the selected winners when ranked. A point SHALL use the category's own reading (valid calculated rate or delta when enabled, recorded value otherwise) at the snapshot timestamp or its observed mean (sum for deltas) at the display interval midpoint. The axis SHALL cover the displayed values including finite signed values and configured thresholds. Dynamic counters SHALL use their recorded units unless rates or deltas are enabled. For rates and deltas, only valid pairs supply readings for drawing, inspection and summaries. If nonempty snapshots span more than one base type, the panel SHALL explain the type change and keep the series legend available.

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
Dynamic stacks SHALL use verified snapshots in the effective range. With rates or deltas enabled, only valid per-key results SHALL supply readings, including for means, rankings, summaries and inspection. An unranked legend SHALL still include original keys without a valid pair. At each timestamp sum only present visible readings. Stacked columns SHALL rank values in descending order from bottom to top, breaking ties by ascending exact UTF-8 key. Areas SHALL follow the configured inherited group order when enabled. Other areas SHALL use configured priorities from bottom to top followed by all remaining exact UTF-8 keys in ascending order. Missing priorities SHALL reserve no space. Hiding, restoring and changing values SHALL preserve the relative area order. In raw mode each successful empty snapshot SHALL end the area at zero thickness and supply no column. A recorded zero SHALL remain inspectable without a painted column segment or an area point marker. Inspection SHALL identify original timestamps and observations and distinguish any smoothed value.

In interval mode the stacked column SHALL rank visible categories by their separate observed means (sums for deltas) with the same tie rule. The area SHALL keep its raw layer order. It SHALL omit a category whose interval has no measurements from the base data. A wholly empty interval SHALL be a gap. Interval inspection SHALL report the bounds and category means or delta sums. In both modes the legend SHALL include every category observed in the verified range unless ranked, when it SHALL include exactly the selected winners. A category SHALL show a current value only if present in the latest successful snapshot, including a measured zero. Range statistics SHALL include explicit zeros and exclude absent measurements.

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

### Requirement: Dynamic series selection and investigation state
Dynamic legends SHALL support click-to-isolate and Ctrl/Cmd visibility toggles. The default and exclusion views SHALL show newly observed categories eligible for the view. Ranked graphs SHALL apply legend visibility after choosing the winners and fetch exact verified history for each new range. An explicit inclusion filter SHALL keep its exact identities when categories leave and reenter the range. Restore-all SHALL be available when an active filter leaves no visible observations. The filter SHALL remain scoped to its family and preserve exact UTF-8 identity in shared URLs, history and native chart links. An invalid, oversized or different-family filter SHALL restore all. An edit generating a request target larger than 8 KiB in the current view or native link SHALL keep its prior selection and show a sharing-size message. Restoring all SHALL be available.

Dynamic panels SHALL support existing range, calendar, refresh, Reset, browser history, standalone chart and compact-axis behavior. A local zoom SHALL use only complete original snapshots for the requested inclusive bounds and verified panel, family and source. Otherwise it SHALL fetch that period through the source-bound fragment path. The selected window SHALL use the same raw-or-interval decision as a server render. A raw local redraw SHALL preserve original snapshot membership, gap geometry, values, state and freshness. An interval representation alone SHALL require an exact source-bound fetch.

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

### Requirement: Observed counter changes

A delta chart SHALL subtract consecutive original observations inside one inclusive selection on one verified source for each named counter or exact family key (canonical identity when configured) before stacking, reduction and display filtering. Inspection SHALL label each raw pair's actual interval ending at the later observation. The first point, a decrease, a reported family reset under the rate reset rule, a non-finite difference or non-positive elapsed time SHALL yield no value. A missed poll extends the interval. A missing key or empty successful frame SHALL break continuity. A family of gauges SHALL produce a clear type error. A measured zero SHALL remain inspectable. Summaries and Current SHALL use the original valid differences, with no Current for an invalid latest pair.

Dense views SHALL sum valid differences by their end time within the existing chart limits. Inspection SHALL distinguish the sum, display bounds and partial coverage when a bucket includes a discontinuity. A bucket with no valid contribution for a series SHALL omit its reading. On complete bounded reusable coverage for an unranked chart local zoom SHALL require no agent read, discard the first incoming pair and agree with a fresh request. Reset, refresh and standalone presentation SHALL preserve these rules.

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

### Requirement: One ranked set over the verified window

A ranked family graph SHALL select up to its limit, ordered by descending maximum or arithmetic mean over each identity's valid calculated readings in the inclusive range, with ties broken by ascending canonical UTF-8 key. Match any contains literal case-sensitively on the latest nonempty raw label or key fallback. Use the original calculated series before reduction, smoothing, rounding or stacking. Zeros SHALL count. Unknown values, missing pairs and thresholds SHALL NOT count. Expose the ranking rule and order. Preserve source, color, gaps, per-member history and original plot ordering. Visibility and inspection SHALL NOT promote replacements.

#### Scenario: New contender
- **WHEN** a different identity wins in a narrower range
- **THEN** its graph follows only its own available observations and gaps
- **AND** the former winner supplies no baseline

#### Scenario: Equal scores
- **WHEN** two renamed series with equal maxima match a filter
- **THEN** the canonical keys determine the order regardless of row order and labels

#### Scenario: Hidden winner
- **WHEN** an operator hides the first result
- **THEN** the original winners retain their rank until the data or range changes

### Requirement: Bounded ranked history

The dashboard SHALL finalize one verified ranking across all pages and splits before plotting or deciding threshold eligibility. Limit the combined primary input to 100000 snapshots, 500000 observations and 48000 candidate identities, including empty snapshots and invalid pairs. Exceeding any bound SHALL request a shorter range without publishing partial results or causing another split. Keep normal range, rendering and incident limits. Ranked zoom and Reset SHALL fetch exact verified ranges on both views.

#### Scenario: Dense input
- **WHEN** a sharp spike would be hidden by reducing a long range
- **THEN** the spike still determines the maximum score

#### Scenario: Oversized history
- **WHEN** the combined valid subranges exceed a ranking limit
- **THEN** the graph offers a shorter period without presenting an approximate set
