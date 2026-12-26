## ADDED Requirements

### Requirement: Dashboard export period

The selected agent's main dashboard SHALL offer an icon-only download
arrow with the accessible name and tooltip Export HTML. It SHALL match
the neighboring controls and come first in the header icon group. It SHALL
open an independent editor matching Custom with local Start, End, timezone
and an Export button. Use the active dashboard zoom, applied custom period
or rolling preset fixed at opening, in that order. Preserve unchanged
fractional instants. Allow editing both bounds without changing live state.
Only Export SHALL request a file. There SHALL be no warning or confirmation.

#### Scenario: Find the export action
- **WHEN** the agent dashboard shows category controls
- **THEN** visual and keyboard order is Export HTML, Show All or Hide All, Refresh
- **AND** without categories the download arrow remains immediately before Refresh

#### Scenario: Identify a downloaded report
- **WHEN** the DBA exports a period from the editor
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

### Requirement: Complete agent report

One HTML attachment SHALL include every configured panel of that agent
across all categories and ungrouped placement, every selectable series at
original detail, and table histories over the inclusive export period.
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

### Requirement: Offline investigation

The report SHALL operate from disk without any network requests. Identify
the agent, export time, saved bounds, selection and timezone. Support
category controls, panel focus, details, tooltips, crosshairs, legends,
series visibility, compact labels and nested synchronized zoom. Allow
explicit subintervals even with only tables. Reject selections outside
the saved period. Reset SHALL restore the saved bounds. Treat labels and
table contents as inert data. Provide no live actions.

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
