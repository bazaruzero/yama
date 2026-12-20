## ADDED Requirements

### Requirement: Built-in self-monitoring dashboard
An enabled agent SHALL offer an icon link to /agents/{id}/self-monitoring with an accessible View hint. Disabled, Unavailable and Unsupported SHALL have distinct non-navigating hints. Use only the existing directory check and keep browser requests on the frontend origin. Use the selected agent's client and dashboard diagnostic rules. No web settings define this page.

#### Scenario: Mixed deployment
- **WHEN** a check returns an enabled header, a disabled header, fails, or returns no header
- **THEN** the directory respectively offers View, Disabled, Unavailable or Unsupported without an extra agent call

#### Scenario: Inspect a running agent
- **WHEN** the page opens
- **THEN** it shows identity, version, commit, PID, start time, uptime, configured jobs, sampling interval, last success, connection and retry details, and a collapsible table of current failed jobs
- **AND** all eight categories are closed and no chart history is loaded

### Requirement: Fixed self-monitoring charts
The page SHALL provide exactly 30 charts in eight categories with English descriptions covering sources, units, calculations, relationships and limitations. Preserve normal dashboard controls, default range and refresh, standalone charts, visibility, legend and zoom. Only open categories request history. Indicate unavailable measurements and plot launch markers with local time and build identity and PostgreSQL outage bands.

#### Scenario: Inspect resources
- **WHEN** resource categories open
- **THEN** Process CPU shows user, system and total at three decimals for one logical CPU and host share
- **AND** Process Memory shows RSS with anonymous, file and shared portions and swap, allocated/live/goal/released heap and allocation rate
- **AND** Process I/O separates disk bytes including cancelled writes, logical bytes, system calls and block operations with read and write directions

#### Scenario: Diagnose collection
- **WHEN** collection categories open
- **THEN** Metrics Collection shows throughput, errors and health including suspended jobs
- **AND** Collection Performance shows average and maximum query, collection and queue wait durations, running and pending averages and peaks with worker limit and acquired/idle/total/max connections
- **AND** PostgreSQL Connectivity shows availability and retry counts per interval

#### Scenario: Investigate capacity
- **WHEN** Storage and Runtime Diagnostics open
- **THEN** Badger Disk Usage shows allocated SST, Value log, Memtable WAL, Other and Total
- **AND** Badger Storage Growth shows net change per hour after one hour of measurements in the current run
- **AND** Badger Logical Size by Source separately plots self-monitoring, each recorded PostgreSQL target labeled by host, port and database, and any unassigned legacy data, with automatic byte units and an explanation of the difference from disk usage
- **AND** Filesystem Space shows volume total, used and available and Filesystem Utilization shows percent used with 80% and 90% thresholds
- **AND** each description explains the scope, units, calculation and how to interpret the readings
- **AND** runtime shows goroutines and OS threads, automatic and forced GC rates, pause time per second, context switches, page faults and open descriptors with soft limit

### Requirement: Readable self-monitoring units
The dashboard SHALL choose one shared display unit per size, byte-rate or duration graph using the largest absolute visible sample inside the selected period. Use binary byte units and decimal time units, preserving rate denominators. Apply the same scale to the axis, legend, tooltips, standalone charts and zoom. Leave other panels and stored values unchanged.

#### Scenario: Pending or disabled logical storage
- **WHEN** the breakdown is starting, disabled or lacks trustworthy accounting data
- **THEN** display Initializing, Disabled or Unavailable respectively and keep other panels usable

#### Scenario: Inspect a period before a selected source was registered
- **WHEN** an operator selects one or more lines on Badger Logical Size by Source and zooms to a period without one of those sources
- **THEN** only selected sources with data can contribute points and affect the scale
- **AND** the graph shows an empty state when no selected source has measurements

#### Scenario: Inspect disk usage at different scales
- **WHEN** the visible peak is 604 KiB, then 3 GiB, then a zoom or series selection excludes the large readings
- **THEN** the panel displays KiB, then GiB, then the unit appropriate to the remaining data
- **AND** a small nonzero series retains a nonzero displayed reading alongside a large total

#### Scenario: Inspect a decrease or a short duration
- **WHEN** the peak magnitude is a decrease of 2 GiB per hour or a query duration of 250 microseconds
- **THEN** the graph shows negative growth in GiB/h or query latency in µs respectively
- **AND** missing readings stay missing and zero-only ranges have a stable default unit

## MODIFIED Requirements

### Requirement: Grouped agent directory

A bare GET / SHALL show the grouped agent directory for any positive number of agents. The frontend SHALL render configured information and usable links immediately without waiting on agent requests. Show the frontend hostname and bound port, agent names, optional descriptions, agent endpoints, health, PostgreSQL sources and environments. Use a full-width white table with fine rules. The columns SHALL appear in this order — Agent, Environment, Agent endpoint, Agent status, Metrics source, Self monitor. Each row SHALL match the column order. Agent status SHALL describe the result of the agent API check. Missing or blank group labels SHALL belong to Default. Start with all groups collapsed and sort by group and agent name. All agents SHALL remain selectable, including during checks and outages.

Groups SHALL open independently and support expand and collapse all. Each flat group header SHALL display the group name and matching agent count in parentheses, without UP or DOWN subtotals. With scripting and space for columns, one shared sortable heading SHALL align with all groups. Show the arrow only for the active sort. Keep the main controls and headings visible while scrolling where height permits. Desktop agent rows SHALL be at least 35 CSS pixels high at default text size. Place short descriptions beside the ID when space permits and wrap otherwise.

Search SHALL match every entered term without case sensitivity across agent names, descriptions, environments, groups, endpoints and sources. Users SHALL be able to combine search with group and environment, sort within groups by any of the first five columns, clear filters and distinguish empty results. Filter edits SHALL reveal matching groups. Check results SHALL respect the current controls and disclosure choices. Retain the keyboard search shortcut outside editable controls. Keyboard, pointer and narrow displays SHALL support selection and readable addresses.

The directory SHALL group the YAMA logo, Agents title, search, environment and group selectors, Web UI address, Last check and actions in a compact graphite header. On wide desktops these SHALL share one horizontal row. The expand or collapse action SHALL be an icon button immediately before the Refresh icon with a name and hint reflecting its current action. Omit the overall agent and group summary, All, UP and DOWN presets and separate status counters. At smaller sizes the controls SHALL reflow without overlap or horizontal page scrolling.

#### Scenario: One legacy deployment
- **WHEN** the only configured backend is a legacy agent
- **THEN** / shows default in the directory and a link to its dashboard

#### Scenario: A fresh directory view
- **WHEN** the directory first renders or reloads with one or more groups
- **THEN** every group starts collapsed and remains collapsed while status results arrive
- **AND** a viewer can expand a group and follow its native agent links even with scripting disabled
- **AND** clearing a search or filter restores the unfiltered disclosure choices

#### Scenario: Search a large deployment
- **WHEN** a viewer searches for a database and selects a production environment and a group
- **THEN** matching agents in previously closed groups become visible with their matching count
- **AND** clearing the filters restores all configured entries

#### Scenario: Independent disclosure and sorting
- **WHEN** a viewer sorts by status, closes a group and refreshes
- **THEN** the sort and closed group persist and the group header keeps the matching count without health totals
- **AND** the viewer can expand or collapse every matching group at once

#### Scenario: A status change removes the focused row
- **WHEN** a viewer focuses an agent found by database address and a new status result removes that address from the search results
- **THEN** focus moves to a visible directory control
- **AND** a refresh that leaves the focused link visible preserves focus on that link

#### Scenario: Narrow display
- **WHEN** a phone displays long addresses and descriptions
- **THEN** the status icon accompanies the agent name and each remaining field has an identifiable label and readable text without horizontal page scrolling

#### Scenario: A wide directory
- **WHEN** the directory opens at 1500 or 1920 CSS pixels with a typical frontend hostname and up to 100 configured agents
- **THEN** all primary controls align in one row next to the logo and identification
- **AND** Last check appears directly below Web UI
- **AND** the shared table headings follow the header directly with no totals or secondary filter bar

#### Scenario: Working with limited space
- **WHEN** an operator resizes the directory, applies filters, expands groups or encounters no results
- **THEN** the available controls and full frontend address remain readable and accessible
- **AND** clearing the search and clearing all filters remain distinct actions
- **AND** a phone user retains access to sorting when results exist

#### Scenario: Compare an agent check with its database address
- **WHEN** the operator expands a group on the Agents page
- **THEN** the fourth column is Agent status followed by Metrics source and Self monitor
- **AND** each original header sorts its corresponding values and all six headings remain aligned with their cells as check results arrive

#### Scenario: Consistent row highlighting
- **WHEN** a viewer moves the pointer over a data row in Agents, a scalar table, reading history or a chart legend
- **THEN** the entire row SHALL use the same light gray background (`#faf8f4`) as Server State while status and series colors remain unchanged
- **AND** keyboard focus within a row SHALL use the same background and retain a visible focus indicator
- **AND** the original background SHALL return when both the pointer and focus leave the row

#### Scenario: Read many groups
- **WHEN** an operator expands groups in a large directory and scrolls through the results
- **THEN** a single row of column controls remains available on a desktop with sufficient height
- **AND** the active sort direction, group disclosures and keyboard focus survive incoming results
