## Purpose

Help DBAs enable Linux host observations, judge their cost and read
each graph without leaving the dashboard.

## ADDED Requirements

### Requirement: Complete OS panels with contextual help

Both `configs/graphs.yaml.example` and `sandbox/graphs.yaml` SHALL
provide OS as the first category after any ungrouped tables. Put Host Information
first, then 14 charts. Every panel SHALL have concise English help
describing the measurement, relevant units or calculation and a
practical interpretation or limitation. Keep existing dashboards and
the separate sandbox UAT override usable.

#### Scenario: Read host information
- **WHEN** the operator expands OS
- **THEN** the first panel is a table with FQDN, IP Addresses, Operating System, Kernel Version, System Boot Time, CPU and Memory in that order
- **AND** the help identifies the machine running YAMA and the meaning of the observation times

#### Scenario: Review CPU and memory
- **WHEN** a DBA inspects CPU Utilization and Load Average
- **THEN** CPU Utilization shows separate lines for Total and all seven non-idle modes and load shows 1, 5 and 15 minutes plus CPU Count
- **AND** Memory Utilization, Memory Usage, Memory Writeback, Swap Usage and Swap Activity explain available memory, overlapping values, pending writes and the difference between allocation and activity

#### Scenario: Review network and disk contention
- **WHEN** a DBA opens Network Interface Traffic, Network Interface Packets and Network Interface Errors/Drops
- **THEN** the help explains IN and OUT on a common scale and distinguishes interface traffic, packet counts, errors and drops
- **AND** IO Latency, IOPS, IO Traffic and IO Utilization explain per-device units, idle gaps, layered devices and the limits of busy time on parallel storage

### Requirement: OS setup and operations guide

The agent and dashboard examples and guides SHALL cover activation,
defaults, literal filters, platform and namespace limits, identity and
fallback, sampling cost, retention, access to host details, diagnostics,
mixed versions, API usage, upgrade and rollback. Include a working
primary sandbox setup without changing its existing SQL panels.

#### Scenario: First use
- **WHEN** an operator follows the agent example and enables a single OS group
- **THEN** the guide explains its effective interval, where to find its panels and why unrelated groups stay disabled

#### Scenario: Change hosts or downgrade
- **WHEN** an operator changes the PostgreSQL port, copies the store or rolls back
- **THEN** the guide explains stable agent naming, host isolation, short-name collisions, the shared storage budget and safe recovery from a pre-enable copy
