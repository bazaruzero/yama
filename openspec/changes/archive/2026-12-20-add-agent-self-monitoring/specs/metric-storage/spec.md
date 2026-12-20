## ADDED Requirements

### Requirement: Directory-wide self history
Agent history SHALL follow the data directory across restarts, builds, configuration and source changes. Use one snapshot per interval plus launch context. Apply retention to all self history immediately on reads and perform bounded background cleanup on startup and every retention_check_interval. Disabled monitoring SHALL stop sampling, access and cleanup.

#### Scenario: Shorter policy
- **WHEN** a seven-day policy is shortened to one day and the agent restarts
- **THEN** older snapshots disappear from reads immediately and are subsequently deleted without affecting PostgreSQL records

#### Scenario: Re-enable
- **WHEN** monitoring is re-enabled on the same directory after a source change
- **THEN** retained self history is visible, expired data is cleaned up and the new launch is marked

#### Scenario: Upgrade from logical file lengths
- **WHEN** retained samples contain logical Badger file lengths from an earlier build
- **THEN** those values do not appear as allocated space or its growth and other readings remain available

### Requirement: Logical storage estimates by owner
The agent SHALL track the logical bytes of live keys and values for self records and each PostgreSQL source including earlier sources from the first write to a new directory. Keep legacy points separate. Record the first completed measurement and subsequent minute samples under self retention only when both switches are enabled.

#### Scenario: Reopen an existing directory
- **WHEN** a directory has history for two databases and monitoring starts
- **THEN** both databases and self-monitoring have distinct logical totals after recovery
- **AND** reads, failed commits, retries and suppressed writes do not inflate the totals

#### Scenario: Cleanup
- **WHEN** older self records are deleted
- **THEN** their logical bytes stop contributing without erasing PostgreSQL history

### Requirement: Low-overhead logical accounting recovery
The agent SHALL save a versioned, checksummed checkpoint in Badger before the first monitored write, periodically and on orderly shutdown. Include a timestamp, a storage revision, source totals and per-series time boundaries. Exclude recovery metadata from estimates. Ordinary appends to a known series SHALL need no extra persistent counter update, transaction or sync. Combine a checkpoint with size history when both are due.

#### Scenario: Clean or abrupt restart
- **WHEN** the agent reopens a directory with trustworthy metadata even after a configuration or source change
- **THEN** reuse a current checkpoint or read only the catalog, adjustments and surviving points beyond each recorded boundary
- **AND** never scan all metric history or publish partial results

#### Scenario: Earlier records change
- **WHEN** a registration, late insert, replacement or retention batch affects bytes outside replay
- **THEN** persist corrections atomically with that transaction and absorb them exactly once at the next checkpoint
- **AND** a second interruption during recovery, concurrent changes and failed commits preserve the same totals as the live data

#### Scenario: Untrusted accounting
- **WHEN** the store contains data without compatible recovery metadata or validation fails
- **THEN** keep normal collection working, report the breakdown unavailable and preserve existing data without initiating a full scan

#### Scenario: Disabled sampling or breakdown
- **WHEN** either switch is off
- **THEN** keep internal accounting and checkpoints active without writing size history or serving the breakdown
- **AND** re-enabling both switches includes changes made while disabled
