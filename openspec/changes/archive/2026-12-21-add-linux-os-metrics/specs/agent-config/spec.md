## Purpose

Define the independent opt-in settings for local Linux observations.

## ADDED Requirements

### Requirement: OS metric group settings

The agent SHALL accept an optional top-level `os_metrics` mapping. The
`host_info`, `cpu`, `memory`, `network` and `io` switches SHALL be strict
booleans defaulting to false. The optional `interval` SHALL take a
duration or integer seconds of at least one second. Performance groups
SHALL inherit the resolved `collector.interval` when it is absent. Host
information SHALL keep its one-minute schedule. Validate the schema on
every platform before opening storage or contacting PostgreSQL.

#### Scenario: Older installation or empty mapping
- **WHEN** the mapping is absent, empty or all switches are false
- **THEN** OS collection stays off, regardless of the self-monitoring switch
- **AND** a valid subsecond SQL-only schedule remains usable

#### Scenario: Partial configuration and inheritance
- **WHEN** only memory is enabled with a seven-second collector interval
- **THEN** memory and swap are sampled every seven seconds
- **AND** host information, CPU, network and IO collection remain off

#### Scenario: Independent override
- **WHEN** the collector uses ten seconds and the OS interval is 2 or 2s
- **THEN** enabled performance groups use two seconds independently of query timeouts and self sampling

#### Scenario: Invalid settings
- **WHEN** a section or field is null, unknown, repeated or mistyped, or an explicit interval is invalid, even for disabled groups
- **THEN** startup fails naming the configuration file and offending field

#### Scenario: Inherited period below the minimum
- **WHEN** a performance group would inherit a collector interval below one second
- **THEN** startup fails identifying both settings and the required minimum
- **AND** a valid OS override or enabling only host information avoids this conflict

### Requirement: Explicit device selection

The optional `os_metrics.network_interfaces` and `os_metrics.io_devices`
SHALL accept nonempty lists of unique case-sensitive literal names.
A supplied list replaces automatic exclusions for its group. A list
alone SHALL NOT turn collection on.

#### Scenario: Device is absent at startup
- **WHEN** a valid list includes an interface or block device that is currently absent
- **THEN** startup succeeds and selection applies when the device appears

#### Scenario: Invalid selection
- **WHEN** a list is empty, has duplicate or non-string items, or contains blank, padded, control-bearing or path-like names
- **THEN** startup fails naming the file, list and offending index when applicable
