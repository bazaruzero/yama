## Purpose

Compare two periods in one offline report.

## MODIFIED Requirements

### Requirement: Dashboard export period

The selected agent's main dashboard SHALL offer an icon-only download
arrow with the accessible name and tooltip Export HTML. It SHALL match
the neighboring controls and come first in the header icon group. It SHALL
open an independent editor matching Custom with local Start, End, timezone
and an Export button. Use the active dashboard zoom, applied custom period
or rolling preset fixed at opening, in that order. Preserve unchanged
fractional instants. Allow editing both bounds without changing live state.
The editor SHALL open in Single period mode. Compare periods SHALL show
editable A and B ranges with their draft durations. Initially offer the
preceding interval of equal length for B when representable. Both periods
SHALL use the same local time validation. Omit line-style keys, scissors,
trim notifications and extra footer explanations. Ignore B in single mode.
Only Export SHALL request a file. There SHALL be no warning or confirmation.

#### Scenario: Find the export action
- **WHEN** the agent dashboard shows category controls
- **THEN** visual and keyboard order is Export HTML, Show All or Hide All, Refresh
- **AND** without categories the download arrow remains immediately before Refresh

#### Scenario: Identify a downloaded report
- **WHEN** the DBA exports a single period from the editor
- **THEN** the suggested filename is `yama-{agent}-{start}-{end}.html` with each bound in browser-local `DDMMYYYYTHHmm` followed by its timezone abbreviation or compact UTC offset
- **AND** an export for agent-example from December 1, 2026 at 11:00 to December 2 at 16:00 in Europe/Moscow suggests `yama-agent-example-01122026T1100MSK-02122026T1600MSK.html`
- **AND** only the agent part may be shortened to fit a filename limit, with the full ID visible inside the file
- **AND** the file keeps exact bounds including seconds and fractions
- **AND** a direct HTTP attachment uses the same naming pattern in UTC

#### Scenario: Export a zoom with another end
- **WHEN** a DBA opens export while zoomed, edits End and selects Export
- **THEN** the file uses the exact zoom start and new end for all panels
- **AND** the online zoom, panel overrides, calendar draft and cadence remain intact

#### Scenario: Invalid or cancelled draft
- **WHEN** a period is invalid, ambiguous without a choice or cancelled
- **THEN** no file is requested and invalid fields have actionable feedback
- **AND** reopening uses the current applied dashboard period

#### Scenario: Rolling preset
- **WHEN** the DBA opens export during a rolling one-hour view
- **THEN** the draft spans one hour and remains fixed while the dashboard refreshes

#### Scenario: Compare two runs
- **WHEN** A spans 11:00 to 12:00 and B spans 09:00 to 10:30
- **THEN** Export keeps both starts and saves A through 12:00 and B through 10:00
- **AND** the suggested filename is `yama-{agent}-{startA}-{endA}-vs-{startB}-{endB}.html` using the effective bounds and single-period stamp rules

#### Scenario: Longer first period
- **WHEN** A is longer than B even across different UTC offsets
- **THEN** both exact starts are preserved and both durations equal the shorter elapsed time, including fractions

#### Scenario: Single mode after editing B
- **WHEN** the user switches back to Single period with an invalid B
- **THEN** only the current A is validated and exported

### Requirement: Complete agent report

One HTML attachment SHALL include every configured panel of that agent
across all categories and ungrouped placement, every selectable series at
original detail, and table histories over each inclusive export period.
A comparison SHALL keep the starts and truncate the longer end before
capture. It SHALL use one admission, deadline and set of report limits,
with independent histories, opening evidence and calculations for each
period. A single report SHALL require no comparison fields.
Preserve ordering, initial disclosure, compact axes, colors, legend and
series choices. Include the verified PostgreSQL metrics source in the
header. Exclude self-monitoring, other agents, credentials, the agent API
and Web UI addresses and other connection settings. Verify the same source and
applicable OS host for every read.
Bound work and stop on cancellation. Preserve existing diagnostic safety.

#### Scenario: Hidden content
- **WHEN** an ungrouped chart has a hidden series and a closed group has never loaded
- **THEN** the recipient can enable the hidden series and inspect the closed group's data

#### Scenario: Failed capture
- **WHEN** the source or pinned host changes, required reads fail, or a limit is exceeded
- **THEN** no partial attachment is offered and the operator receives a useful error
- **AND** an oversized report suggests selecting a shorter period

#### Scenario: No observations
- **WHEN** a chart is empty or an OS group is confirmed disabled or unsupported
- **THEN** its distinct state appears alongside other panels in the report

#### Scenario: Reject ambiguous comparison requests
- **WHEN** an export request includes an incomplete, duplicate, incorrectly typed or invalid comparison range
- **THEN** the dashboard rejects it without generating a file

#### Scenario: Independent capture
- **WHEN** a comparison has overlapping periods or a gap between periods
- **THEN** each period has its own chart, threshold, status and table evidence
- **AND** no pair of counter observations is formed across the two histories

#### Scenario: Failure in B
- **WHEN** A succeeds and a required B read fails, changes source or host, or exceeds the remaining budget
- **THEN** the entire export fails without an attachment

### Requirement: Offline investigation

The report SHALL operate from disk without any network requests. Identify
the agent, export time, saved bounds, selection and timezone. Support
category controls, panel focus, details, tooltips, crosshairs, legends,
series visibility, compact labels and nested synchronized zoom. Allow
explicit subintervals even with only tables. Reject selections outside
the saved period. Reset SHALL restore the saved bounds. Treat labels and
table contents as inert data. Provide no live actions.
In a comparison, distinguish A and B in Saved and Viewing. A drag in
either period or an explicit edit of A SHALL select the same elapsed
subinterval of each saved range across all panels. Present tables for
both periods with their own cutoffs and history.

#### Scenario: Identify the database offline
- **WHEN** a recipient opens the file
- **THEN** the header shows the agent ID and the verified `host:port/database` exactly as on the live dashboard, as inert text
- **AND** no connection popover, agent API endpoint or web endpoint is included

#### Scenario: Read the report times
- **WHEN** a recipient opens a report and zooms or resets the selection
- **THEN** a compact table-like summary below the header groups Exported, Saved and Viewing
- **AND** only Viewing changes and exact timestamps remain available
- **AND** the header omits the export timestamp and the summary fits narrow screens

#### Scenario: Short spike
- **WHEN** a recipient narrows a dense interval on one plot and opens another category
- **THEN** both use the same exact selection and reveal original readings when they fit
- **AND** calculations, gaps, units, threshold state, status, omissions and rankings follow the selected window as on the live dashboard

#### Scenario: Table cutoff
- **WHEN** a recipient inspects a table or operation after zoom
- **THEN** each row shows its last reading through the selected end with its stored timestamp
- **AND** history shows the opening and closing states and all readings after the start through the end in newest-first pages of 25, including repeats and viewable record snapshots

#### Scenario: Open offline
- **WHEN** both services are stopped and the file opens from disk
- **THEN** styles, data and interactions work without network requests
- **AND** markup-like values display as text and cannot execute
- **AND** Reset restores the export interval and reload restores the original view

#### Scenario: Navigate a comparison
- **WHEN** a reader zooms in B, zooms again in A and opens a previously closed group
- **THEN** both sides of every opened pair reflect the same elapsed offsets from their own saved starts
- **AND** Reset restores both full saved periods without changing the original saved bounds

#### Scenario: Inspect B history
- **WHEN** a reader opens a table row in B after a range edit
- **THEN** its history and record snapshots use B's evidence and selected cutoffs even if the periods overlap

## ADDED Requirements

### Requirement: Paired chart inspection

For each configured comparison chart the report SHALL display A on the
left and B on the right in one row with the original chart type,
a common Y scale, display unit, colors by
series identity, aligned plotting bounds and a local time axis for each.
Series visibility and compact mode SHALL apply to the pair. Keep original
series statistics accessible. Moving within a plot SHALL position dashed
vertical and horizontal guides styled like the live dashboard at the same
elapsed offset and relative plot height in all displayed charts.
Inspection SHALL keep the series statistics control visible and SHALL NOT
add a separate line of point details below the comparison grid.
A shared legend per pair SHALL identify both readings and their numerical
difference A minus B in matching units where available. Indicate missing
evidence without substituting zero. Keep labels inert and readable at
narrow widths. Clearing inspection SHALL remove linked cursors.

#### Scenario: Read charts side by side
- **WHEN** the DBA opens or expands a chart in a comparison report
- **THEN** A and B have equal plot widths and aligned time axes, with A on the left
- **AND** the shared legend stays below both plots, including after a resize
- **AND** single-period reports and table layout stay unchanged

#### Scenario: Compare a spike in Wait Event Types
- **WHEN** a DBA hovers 35 minutes into a stacked area chart starting at 11:00 with B starting at 09:00
- **THEN** the two plots show 11:35 and 09:35 on their respective timelines
- **AND** the pair shows the counts for each visible wait type, totals and differences
- **AND** other visible charts including those in different categories track the same offset

#### Scenario: Compare different magnitudes
- **WHEN** one period has a larger peak, signed change, threshold or automatic byte or duration unit
- **THEN** both plots have matching ticks and units and retain their own data and threshold spans
- **AND** zoom, resize and visibility changes preserve the common scale

#### Scenario: Inspect a database in either period
- **WHEN** the DBA points at a database in A or B and moves the pointer vertically
- **THEN** both dashed guides track the pointer inside each visible plot, including plots in other categories
- **AND** the shared grid updates A, B and A minus B for each series without repeating a reading below the grid
- **AND** Series statistics stays visible at desktop and narrow widths

#### Scenario: Compare independent series populations
- **WHEN** a member exists only in B or a compared interval lacks a valid reading
- **THEN** the available evidence remains visible and the missing value and difference are unavailable
- **AND** a measured zero remains distinguishable from a gap

#### Scenario: Exit the plot
- **WHEN** the pointer leaves the plots or inspection is interrupted by a redraw
- **THEN** no stale synchronized readings or cursors remain
