## MODIFIED Requirements

### Requirement: Full-width scalar tables

A table SHALL start a new row spanning the available columns in order and size itself to the rendered rows, including wrapped content. Normally cap dashboard panels at the height of one responsive chart with its legend closed and standalone panels at the available viewport. Leave room for the column headings and a readable row even when the controls wrap in a small window. Scroll excess rows under fixed headings and preserve the scroll position through refresh. Tables SHALL retain normal panel navigation, descriptions, loading rules for their placement, separate tabs, shared and individual ranges, refresh controls, status and source ownership. They SHALL omit chart-only controls, plots, gestures, statistics and legends. Adjacent charts SHALL continue to align within each actual row.

For scalar tables use one row per configured metric. Records panels use the fields and rows of the selected observation instead. When the columns fit, the scalar table SHALL allocate 27% of its width to Metric, 50% to Value and 23% to Last updated in both dashboard and standalone views. Align names and values to the left and stored timestamps to the right. At narrow widths the timestamp column SHALL allow a date above a time and all fields SHALL remain readable without horizontal page scrolling. Show the local period selector with the panel actions and a history glyph next to each actionable metric name. Rows SHALL follow configuration order. Show the display name where set and otherwise the full name. The configured identifier SHALL remain discoverable in a hint for labeled rows. Values SHALL use black text, including in history. Render strings as inert text and make shortened values available in full. Distinguish empty strings, zero, absent data and failures. Use local times consistent with the dashboard and distinguish the selected cutoff, observation time and successful refresh.

The dashboard and standalone views SHALL use one circled i immediately after the table title for its details. A closed header SHALL show no separate cutoff or clock. For a displayed snapshot the first line of the popover SHALL show bold `As of` followed by the selected upper bound in local time with its UTC offset. Preserve the exact timestamp in the time element and its hint. Show any configured description below it as plain text. If only one of these details is available, show just that detail. Without either, hide the button and popover. Changing the displayed snapshot SHALL update the details without extra requests. The cutoff of a server-rendered snapshot SHALL remain accessible without scripting.

The empty plot grid and time axis for loading, errors and missing data SHALL apply only to charts. A table SHALL show a status message while awaiting its first result or if the whole panel fails. Each row SHALL show a dash for a confirmed missing reading or `Unavailable` for a failed read.

#### Scenario: Inspect a table snapshot with a description
- **WHEN** the operator opens the information button next to a table title for a live or fixed period
- **THEN** the snapshot cutoff appears above the description and the row timestamps stay unchanged
- **AND** closing the popover leaves the table and its controls in place

#### Scenario: Table without description text
- **WHEN** a table with no description receives a snapshot in a standalone view or a dashboard category
- **THEN** the operator can inspect the cutoff using the same information button
- **AND** clearing the snapshot hides the button and any open cutoff until a new snapshot arrives

#### Scenario: Compare table to adjacent charts
- **WHEN** a table is placed before, between or after ordinary panels and the viewport changes
- **THEN** it occupies a whole row, charts retain their order and opening a chart legend does not grow the table
- **AND** long entries remain inspectable and additional rows scroll within the panel

#### Scenario: A short table
- **WHEN** the dashboard or standalone view shows a table whose rows fit within the available height
- **THEN** the panel ends after the last visible row with normal bottom padding and no unused scroll area
- **AND** if an entry wraps or expands the panel follows its height up to the limit

#### Scenario: Read a server version
- **WHEN** the available table width changes or the table opens in a separate tab
- **THEN** Metric, Value and Last updated keep their 27%, 50% and 23% shares at desktop widths and wrap as necessary on narrow screens
- **AND** a single-line version string that fits the Value cell is fully visible without interaction

#### Scenario: Historical snapshot
- **WHEN** a displayed panel requests text, gauges, counters and named multi children
- **THEN** the server uses one source and end instant and one latest-through-end request per metric, including when the last reading predates the start
- **AND** the row shows that stored timestamp, with no later sample or inferred value substituted

#### Scenario: No data or row failure
- **WHEN** one source-confirmed reading does not yet exist and another read fails
- **THEN** the former shows missing data, the latter indicates unavailability and successful rows stay visible
- **AND** an incomplete update cannot advance the last successful refresh

## ADDED Requirements

### Requirement: Current and historical operation records

The dashboard and standalone panel SHALL use the latest verified complete snapshot through the selected cutoff. Render headings and typed cells as safe inert text with the stored time distinct from the cutoff. Replace the entire set on refresh. Distinguish empty rows, missing points, zero, empty text and failed reads. Provide history even after completion. The frozen drawer SHALL load verified pages on demand, validating each snapshot including endpoints before success. Use each snapshot's schema and bound expanded content. Preserve access controls, source transitions, paging, timeouts, safe latest and history diagnostics and ordinary scalar tables.

#### Scenario: Completed operation remains inspectable
- **WHEN** a successful empty snapshot follows an operation
- **THEN** the current view shows no operations
- **AND** the earlier observation with all its original cells remains accessible

#### Scenario: Unusable response
- **WHEN** the source supplies malformed records or switches while loading history
- **THEN** no partial or cross-source records are shown
