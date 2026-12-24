## MODIFIED Requirements

### Requirement: Horizontal threshold lines
For a graph that renders a plot with thresholds, the shared Y axis SHALL include the visible data and each configured value while preserving existing tick rounding, column baselines and headroom for data. For stacks, the visible data bounds SHALL account for the total height of the visible segments. Each literal threshold SHALL extend across the plot at the corresponding Y value with its configured or default color and line style. Its paint SHALL be independent of graph transparency and series colors. At rest, the line SHALL be the sole visual representation of each threshold. Series legend entries and summaries SHALL reflect observations. An empty threshold list SHALL use the ordinary chart scale, and empty or unavailable ranges SHALL use the corresponding panel message.

Hovering near a threshold anywhere along its effective span SHALL show its label and numeric value, or just its value if unlabeled, near the pointer. A dashed gap SHALL support inspection. The tooltip SHALL display label content as plain text, fit the viewport and dismiss its threshold detail when the pointer leaves the line. At a shared location, the tooltip SHALL make the threshold and sample readings available together. Keyboard focus and touch SHALL provide access to threshold details. Escape SHALL dismiss the detail. Tapping elsewhere SHALL dismiss the touch detail. Thresholds SHALL allow ordinary drag zoom through their line locations.

These behaviors SHALL apply to named lines, named single and adjacent columns, named stacked columns, named stacked areas, and dynamic lines, stacked areas and stacked columns in the dashboard and standalone chart. Thresholds SHALL follow the plotted geometry after refresh, series visibility changes, browser-local and fetched redraws, and resizing.

#### Scenario: Quiet period below both limits
- **WHEN** a graph with a peak of 91 has thresholds at 80 and 95 and is zoomed into an interval with readings from 36 to 42
- **THEN** both lines remain visible and the legend reports the actual range and its summaries

#### Scenario: Inspect a dashed threshold
- **WHEN** the pointer is over the gap of a dashed line labeled Warning at 80
- **THEN** the tooltip shows Warning and 80 and the operator can inspect a sample at that location
- **AND** the threshold detail clears when the pointer moves away

#### Scenario: Thresholds with transparent data
- **WHEN** a panel with `transparency: 0` has drawable data and a configured threshold
- **THEN** the threshold retains its color and the original samples remain inspectable

#### Scenario: Zero observations and empty range
- **WHEN** the graph initially has recorded zeros and then changes to an interval without data
- **THEN** the threshold is visible on the initial plot and the empty interval shows the ordinary no-data state

## ADDED Requirements

### Requirement: Historical gauge reference steps

On a PostgreSQL named or family chart, each sampled reference SHALL use verified gauge evidence for that source and metric. It SHALL start with the latest known gauge at or before the left boundary when present. Later readings SHALL take effect at their own timestamps and remain constant up to the next change or the right boundary. The plot SHALL show steps and retain style, value, label and units, including through zoom, Reset, refresh and standalone use. It SHALL include only effective values in the axis and SHALL exclude references from database membership, selection, totals and statistics.

Reads SHALL respect the panel deadline, cancellation, admission and a bounded history budget. A missing, wrong-type, failed or incomplete reference SHALL leave verified data visible without guessing the setting. A source conflict SHALL invalidate the combined view. Inspection SHALL respect the effective time span. Redrawing a new window SHALL require verified coverage of both samples and references or an exact source-bound request.

#### Scenario: Changing freeze age
- **WHEN** a setting is 200000000 before the left edge and changes to 400000000 halfway through
- **THEN** the first half uses 200000000 and the second half uses 400000000
- **AND** a later window with no new point still starts at 400000000

#### Scenario: No earlier setting
- **WHEN** the first retained reference is halfway into a selection
- **THEN** nothing is painted for that reference before the reading

#### Scenario: Optional failsafe
- **WHEN** no gauge exists for the failsafe but database ages and a literal wraparound boundary exist
- **THEN** the database readings and literal boundary remain visible without a fabricated reference
