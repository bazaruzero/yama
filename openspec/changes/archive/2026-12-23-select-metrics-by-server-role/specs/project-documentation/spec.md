## Purpose

Help a DBA deploy one metrics file on both hosts.

## ADDED Requirements

### Requirement: Role-aware SQL operator guide

The operator guides and example SHALL describe the minimum agent version,
exact selector values and default, parent scope, startup file checks,
detection cadence, switchover limits, version bounds, diagnostic events
and preserved history.
The example and main sandbox graphs SHALL pair the role and version
examples with panels that respect their stored types and units.

#### Scenario: Configure and diagnose a role restriction
- **WHEN** a DBA follows the sample and investigates missing readings after a switchover
- **THEN** the guide explains how to restrict a query, how to recognize an exclusion or failed check, and when collection resumes
- **AND** it distinguishes live selection from optional stored role history

#### Scenario: Load the example and sandbox
- **WHEN** a DBA loads the example pair or the main sandbox pair
- **THEN** each metrics file demonstrates parent roles and working version ranges with explicit minima and the associated agent file explicitly selects `zstd-1` compression
- **AND** storage settings appear only in agent configuration files

#### Scenario: Inspect the role and version examples
- **WHEN** a DBA enables the matching optional queries and panels or opens the main sandbox dashboard
- **THEN** the dashboard offers a table for `current_wal_lsn`, a gauge chart for `wal_replay_pause_requested` and one rate chart in ms/s for `checkpoint_write_time_ms` across versions
- **AND** the descriptions distinguish the last stored master LSN from a current role indication and explain the replica flag
- **AND** the unmodified template leaves all three optional panels disabled
