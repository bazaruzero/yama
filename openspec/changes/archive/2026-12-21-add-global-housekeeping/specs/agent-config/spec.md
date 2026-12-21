## ADDED Requirements

### Requirement: Global housekeeping settings

Strict agent YAML SHALL accept an optional `housekeeping` mapping. Defaults
are `enabled: true`, `retention: 30d`, `retention_max_size: 1GB` and
`check_interval: 5m`. Accept a boolean switch, positive duration strings
or integer seconds for both times, whole 24-hour days for retention, and
positive whole sizes with decimal B, KB, MB or GB suffixes. Integer zero
SHALL disable the corresponding retention limit. Validate every field
even when disabled. Keep log retention independent.

#### Scenario: Omitted or empty policy
- **WHEN** the agent loads a configuration without housekeeping or with an empty mapping
- **THEN** it enables both limits for all history with 30 days, 1,000,000,000 allocated bytes and a five-minute interval

#### Scenario: Independent limits
- **WHEN** retention is 0 and retention_max_size is 2GB, or retention is 7d and retention_max_size is 0
- **THEN** only the size or only the age limit applies respectively
- **AND** disabling the switch or setting both limits to 0 suspends both

#### Scenario: Invalid policy
- **WHEN** a field is unknown, duplicated, null, negative, of the wrong type or out of range, a size has a fractional or invalid unit, or check_interval is zero
- **THEN** startup rejects the configuration before storage or PostgreSQL, naming the file and offending field even with enabled false

### Requirement: Agent storage directory identity

The agent SHALL treat `storage.data_dir` as a writable parent, defaulting
to `./data` relative to the working directory. Its child SHALL be
`yama-{agent.name}` using a portable single component. A missing or blank
name SHALL use the local hostname, a hyphen and the effective PostgreSQL
port. Directory identity SHALL be independent of logging mode, mask,
database name and API listener.

#### Scenario: Shared parent
- **WHEN** sandbox and agent-uat use the same parent
- **THEN** they use yama-sandbox and yama-agent-uat respectively
- **AND** restarting with the same identity reuses the same child

#### Scenario: Default identity
- **WHEN** the name is blank on host db01 using port 5432 with stderr logging
- **THEN** the agent uses yama-db01-5432 inside the configured parent

#### Scenario: Unsafe storage identity
- **WHEN** the name could traverse a directory, form an unsafe or overlong component or the managed path conflicts with a configuration file, enabled SQL file or generated log
- **THEN** startup identifies the conflicting setting before creating or changing the affected paths

## MODIFIED Requirements

### Requirement: Self-monitoring settings

Strict agent YAML SHALL accept an optional self_monitoring mapping.
Defaults are enabled true, interval 5s and cgroup_io auto. Accept durations
and integer seconds. Require interval of at least 1s and auto, enabled or
disabled for cgroup_io. The only history retention settings SHALL be in
housekeeping.

#### Scenario: Upgrade
- **WHEN** the agent encounters self_monitoring.retention or self_monitoring.retention_check_interval
- **THEN** startup names the file and old field and directs the operator to housekeeping.retention or housekeeping.check_interval respectively

#### Scenario: Invalid setting
- **WHEN** an unknown key, invalid mode, overflow or subsecond sampling period is supplied
- **THEN** startup fails before opening storage with the file and offending field identified

#### Scenario: Optional storage breakdown
- **WHEN** self_monitoring.storage_by_source is omitted or an empty mapping
- **THEN** enabled defaults to true and the parent switch still takes precedence
- **AND** checkpoint_interval defaults to 60s and works independently of both switches

#### Scenario: Strict checkpoint timing
- **WHEN** the nested mapping contains a duplicate or unknown field, an invalid boolean enabled or a checkpoint_interval below 10s, null or outside the supported duration range
- **THEN** reject it even when disabled and name the file and full field
- **AND** accept duration strings and integer seconds from 10 seconds inclusive
