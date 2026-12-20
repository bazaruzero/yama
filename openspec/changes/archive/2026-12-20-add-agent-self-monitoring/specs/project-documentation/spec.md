## ADDED Requirements

### Requirement: Self-monitoring operator guide
The agent and dashboard documentation SHALL explain configuration, overhead, retention, mixed versions, limits of Linux measurement, units, error handling and access to the built-in charts.

#### Scenario: Diagnose unavailable data
- **WHEN** an operator sees unavailable IOPS
- **THEN** the guide explains how to distinguish cgroup attribution, throughput and system calls without changing system privileges

#### Scenario: Configure restartable storage accounting
- **WHEN** an operator checks the agent configuration example, sandbox settings and guide
- **THEN** they find the default-on nested switch, checkpoint_interval, lifecycle, recovery cost, fresh-directory requirement and continued internal accounting while disabled
