## Purpose

Present Linux measurements with normal dashboard interactions, visible
host ownership and consistent interpretation of measured rates and gaps.

## ADDED Requirements

### Requirement: Host-aware dashboard retrieval

The frontend SHALL load OS panels only when their placement requires it,
through the selected agent, with the current host and verified PostgreSQL
view. Keep browser requests on the dashboard origin. Preserve category,
standalone tab, history, refresh, visibility, zoom and investigation state
behavior. Include the host selector on shareable views with OS panels
when available. An OS-only identity conflict SHALL invalidate affected
values, pending responses, drawers and reusable samples. Keep unaffected
SQL panels usable. Existing PostgreSQL source changes SHALL still reset
the entire source context.

#### Scenario: Live change without a database change
- **WHEN** an unpinned live dashboard detects a new OS host on its next request
- **THEN** it identifies the change, obtains the new view and discards late data for the previous host

#### Scenario: Restore an earlier link
- **WHEN** a link pins a host that no longer matches the active agent host
- **THEN** OS panels require a deliberate Use current host action before showing another host

#### Scenario: Disabled, unsupported or unavailable
- **WHEN** a group is off, an agent lacks OS support or no identity is available
- **THEN** show the relevant local panel state without declaring a reachable agent offline
- **AND** host_info being off does not disclose the local hostname through performance panels

### Requirement: Host information and chart semantics

The dashboard SHALL present the seven host values as of the selected
period end, in configured order with observation times and an on-demand
history per field. Show boot time in the browser timezone and memory in
binary units. Escape all values. Format each size, byte rate and latency
chart in one shared display unit using the largest absolute visible
reading. Preserve data, units, directions and gaps through range changes,
selection, inspection and standalone display.

#### Scenario: Inspect server changes
- **WHEN** a user opens a host information row for a previous period
- **THEN** the drawer uses the exact selected range, labels and host and shows the boundary readings and changes
- **AND** an absent address or boot time never becomes zero or an invented value

#### Scenario: Distinguish traffic directions
- **WHEN** a device sends more bytes than it receives
- **THEN** Network Interface Traffic draws separate nonnegative IN and OUT lines on a common scale set by the larger visible rate
- **AND** Network Interface Packets uses the same convention, including its legend, statistics and tooltip
- **AND** Errors/Drops and all four IO panels retain nonnegative readings

#### Scenario: Distinguish devices
- **WHEN** a known mapper device has name vg_pg-data and kernel name dm-0
- **THEN** its legend uses vg_pg-data (dm-0) and an unknown mapping falls back to the kernel name
- **AND** no latency point appears for a direction without completed operations

#### Scenario: CPU lines in the first category
- **WHEN** a user opens either supplied dashboard with its OS panels
- **THEN** OS SHALL be the first category below any ungrouped tables
- **AND** CPU Utilization SHALL render Total and the seven individual shares as ordinary lines with independent visibility, tooltips and zoom

#### Scenario: Selection and zoom
- **WHEN** an operator hides CPU Count, selects a single interface or zooms across a missing sample
- **THEN** the scale reflects visible readings, absent readings remain gaps and measured zeros are inspectable

#### Scenario: OS storage
- **WHEN** logical storage observations include OS records
- **THEN** the existing logical storage graph includes a separate Operating System series without disclosing host identifiers
- **AND** older logical histories and all process charts remain readable

### Requirement: Dashboard OS request diagnostics

The dashboard SHALL apply its existing per-agent logging and recovery
rules to os_history, os_info and os_info_history. Use safe configured
graph, metric and family context only. Respect level filtering and
redaction, one-minute repeat suppression and complete-success recovery.

#### Scenario: Isolated OS failure
- **WHEN** two agents serve the same OS graph and one has a persistent failure
- **THEN** only that agent's incident repeats and only its later complete success clears the failure
- **AND** logs contain no raw responses, addresses, samples, selectors or request parameters

#### Scenario: Normal transitions
- **WHEN** a request is cancelled, waits locally, changes host, encounters a disabled feature or succeeds through range splitting
- **THEN** the dashboard does not open a spurious incident or clear an unrelated one
