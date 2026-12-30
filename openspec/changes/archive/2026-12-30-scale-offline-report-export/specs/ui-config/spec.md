## Purpose

Configure resource limits for the dashboard's offline export.

## ADDED Requirements

### Requirement: Dashboard export settings

The dashboard SHALL accept an optional strict `export` mapping in the
system YAML for all agents. `max_size` SHALL default to `1GB` of final HTML
and accept positive whole decimal sizes in B, KB, MB or GB. `timeout`
SHALL default to `30m` of preparation and accept a positive duration or
integer seconds. Reject invalid types, nulls, duplicates, unknown keys,
non-positive values and overflow at startup with the file and field.
The same byte setting SHALL separately bound the compressed provisional
inputs for any one chart before filtering. These temporary bytes SHALL
NOT reduce the remaining allowance for the finished attachment.

#### Scenario: Upgrade
- **WHEN** an existing configuration omits export settings
- **THEN** both defaults apply without changing agent timeouts

#### Scenario: Set capacity
- **WHEN** the operator sets `export.max_size: 750MB` and `export.timeout: 900`
- **THEN** every configured agent has a 750000000 byte attachment limit and a 15-minute preparation deadline

#### Scenario: Invalid export settings
- **WHEN** the operator supplies a zero, overflowing or malformed limit
- **THEN** startup fails with the configuration path and offending field
