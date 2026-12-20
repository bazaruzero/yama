## ADDED Requirements

### Requirement: Self-monitoring settings
Strict agent YAML SHALL accept an optional self_monitoring mapping. Defaults are enabled true, interval 5s, retention 7d, retention_check_interval 1h and cgroup_io auto. Accept durations and integer seconds and whole days for retention. Require interval of at least 1s, positive retention and check interval, and auto, enabled or disabled for cgroup_io.

#### Scenario: Upgrade
- **WHEN** an existing valid agent configuration omits the section
- **THEN** independent five-second sampling and seven-day retention are enabled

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
