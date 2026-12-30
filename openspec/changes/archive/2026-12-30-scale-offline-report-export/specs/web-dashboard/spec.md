## Purpose

Specify lossless offline capture beyond the live per-view limits.

## MODIFIED Requirements

### Requirement: Bounded ranked history

The live dashboard and standalone view SHALL finalize one verified ranking across all pages and splits before plotting or deciding threshold eligibility. Limit the combined primary input to 100000 snapshots, 500000 observations and 48000 candidate identities, including empty snapshots and invalid pairs. Exceeding any bound SHALL request a shorter range without publishing partial results or causing another split. Keep normal range, rendering and incident limits. Ranked zoom and Reset SHALL fetch exact verified ranges on both views. Offline reports SHALL calculate exact winners from the complete selected evidence across all pieces without imposing the live cumulative snapshot or observation limits.

#### Scenario: Dense input
- **WHEN** a sharp spike would be hidden by reducing a long range
- **THEN** the spike still determines the maximum score

#### Scenario: Oversized history
- **WHEN** the combined valid subranges exceed a ranking limit
- **THEN** the graph offers a shorter period without presenting an approximate set

#### Scenario: Offline ranking
- **WHEN** the best candidate changes across capture boundaries
- **THEN** the ranking uses the full selected interval and recalculates after zoom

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
The chosen interval SHALL have no calendar limit. Preserve all observations across history pages and time boundaries, including repeated readings and ties. Stop on cancellation. Preserve existing diagnostic safety.

#### Scenario: Hidden content
- **WHEN** an ungrouped chart has a hidden series and a closed group has never loaded
- **THEN** the recipient can enable the hidden series and inspect the closed group's data

#### Scenario: Failed capture
- **WHEN** the source or pinned host changes, required reads fail, or a limit is exceeded
- **THEN** no partial attachment is offered and the operator receives a useful error
- **AND** a resource error identifies the file limit, an indivisible input, preparation time or temporary storage and offers a relevant remedy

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

#### Scenario: A day of readings
- **WHEN** a typed chart has 5,760 readings after Start at 15-second intervals and the expanded report exceeds 64 MiB within the configured resources
- **THEN** one file covers all 24 hours and every reading, including zeros, can be inspected

#### Scenario: Bounded upstream histories
- **WHEN** the agent can return complete history only in smaller pieces
- **THEN** the file preserves each observation exactly once with its original precision and type
- **AND** a failed required piece or inconsistent source yields no attachment

### Requirement: Offline investigation

The report SHALL operate from disk without any network requests. Identify
the agent, export time, saved bounds, selection and timezone. Support
category controls, panel focus, details, tooltips, crosshairs, legends,
series visibility, compact labels and nested synchronized zoom. Allow
explicit subintervals even with only tables. Reject selections outside
the saved period. Reset SHALL restore the saved bounds. Treat labels and
table contents as inert data. Open only the history needed for displayed panels, selections and history pages. A stale result SHALL NOT replace a newer selection. Provide no live actions.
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

#### Scenario: Inspect a boundary
- **WHEN** an interval spans adjacent saved pieces
- **THEN** percentages, counter baselines, resets, lookback results, colors, gaps and statistics match the uninterrupted selection
- **AND** tables preserve cutoff readings and page order at the join

#### Scenario: Damaged evidence
- **WHEN** a required saved piece is missing or corrupt
- **THEN** the affected report or panel indicates failure without showing a partial result as complete

## ADDED Requirements

### Requirement: Bounded offline export resources

The dashboard SHALL admit at most two concurrent exports across agents,
cap incoming settings at 64 KiB, apply one preparation deadline and bound
the final HTML size. It SHALL keep staging private, release temporary
storage on every exit and stop work on cancellation and shutdown.
A successful download SHALL require a complete response.

#### Scenario: Interrupted large download
- **WHEN** a client disconnects during preparation or delivery after temporary storage is used
- **THEN** the dashboard releases that storage and the slot without retaining a downloadable copy

#### Scenario: Capacity
- **WHEN** the configured final size or preparation time is exceeded, or private staging fails
- **THEN** no attachment is offered and a safe error explains the cause without exposing data or paths

#### Scenario: Provisional storage
- **WHEN** a chart's compressed evidence before filtering exceeds `export.max_size`
- **THEN** preparation fails with a distinct temporary chart size message and releases both staging buffers

#### Scenario: Proxy compression
- **WHEN** a proxy recompresses a completed report and changes its HTTP length
- **THEN** the browser verifies the decoded byte count supplied by the dashboard before saving the file
