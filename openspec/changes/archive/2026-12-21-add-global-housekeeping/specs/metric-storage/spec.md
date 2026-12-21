## ADDED Requirements

### Requirement: Isolated segment lifetime

A store SHALL have one active segment for new observations and closed
segments for history. Rotate nonempty segments by size or age, including
when automatic deletion is disabled. Limit simultaneously open historical
segments independently of the size of the archive. Keep each source and
group's atomic write, chronological order, timestamp ties, change detection
and snapshot replay behavior across segment boundaries. Limit maintenance
work between cancellation checks. Exclude any other writer for this agent
through rotation, restart recovery and orderly close.

#### Scenario: Slow query across rotation
- **WHEN** a group started before rotation completes after a later cycle has written to the new segment
- **THEN** all selected outputs appear together at their original cycle time in chronological order
- **AND** an identical dynamic retry remains idempotent and a conflicting retry fails

#### Scenario: Restart during rotation
- **WHEN** the agent is interrupted during handoff and reopens the same store
- **THEN** one active segment is authoritative and recovered history contains no duplicate publications or missing committed segments

#### Scenario: Protect a shared parent
- **WHEN** a second writer selects the same store, an unknown nonempty child is selected, a managed directory is a link or required ownership information cannot be trusted
- **THEN** the agent refuses to open the store without deleting or adopting unrelated files
- **AND** sibling agents and flat files are untouched

#### Scenario: Bounded historical access
- **WHEN** a range crosses many closed segments while other requests read recent data
- **THEN** historical handles are shared and remain bounded, cancellation releases references and new collection can continue

### Requirement: Global history retirement

The agent SHALL check all metric histories at startup, periodically at
check_interval and after closing a segment. Include former sources, removed
metric definitions, scalar and grouped readings, complete dynamic snapshots,
launch context, self samples and usage history. Run at most one check at a
time and coalesce triggers. The enabled age and size limits SHALL each be
sufficient to retire old history. Never remove the active segment, source
identities, recovery information, other agents or unrelated files.

#### Scenario: Time expiration
- **WHEN** a segment ends strictly before the retention cutoff and another straddles it
- **THEN** only the first is eligible for age removal and earlier records in the second are immediately hidden
- **AND** a longer policy can reveal still present, previously filtered observations but cannot revive retired history

#### Scenario: Actual disk pressure
- **WHEN** a complete measurement after age cleanup reaches or exceeds retention_max_size
- **THEN** retire the closed segment with the earliest last observation, breaking ties by segment creation order
- **AND** remeasure actual allocation after each removal, stopping at or below 95 percent or when no safe progress is possible
- **AND** continue collection through a temporary overshoot

#### Scenario: Pinned or undeletable files
- **WHEN** a retirement is pending because a reader still needs the files or physical removal fails
- **THEN** new reads exclude retired history, existing readers finish safely and outstanding files still contribute to disk use
- **AND** retry the pending removal before retiring more segments for size, even after interruption, without counting a removal twice
- **AND** after a size-triggered removal under an unchanged limit, remeasure and resume toward 95 percent only while making progress

#### Scenario: Unsafe or unproductive cleanup
- **WHEN** the size measurement is incomplete, ownership cannot be verified or only active and protected data remain
- **THEN** skip unsafe removal, report the problem and continue collection without an immediate retry loop

#### Scenario: Disabled policy
- **WHEN** housekeeping is disabled or both limits are zero
- **THEN** rotation, reads and writes continue without applying an age cutoff or starting any new retirements
- **AND** enabling a limit again applies it to existing history

### Requirement: State across retirement

Retirement SHALL preserve the newest preceding value for each source and
scalar name or dynamic family as state, with its original type and timestamp.
Continue to compare against the newest known value across active, closed
and retired history. Exclude this state from raw series and snapshot counts.
The retained range SHALL begin strictly after the last instant permanently
retired, even for overlapping segments and late writes.

#### Scenario: Unchanged role and empty family
- **WHEN** the last role and an empty dynamic snapshot were in a removed segment and changes_only is enabled
- **THEN** equal results cause no write after rotation or restart and a later change is stored at the new cycle time

#### Scenario: Overlap and delayed result
- **WHEN** history through time 10 is retired, an active segment covers times 8 through 15 and a slow observation arrives for time 9
- **THEN** raw readings through 10 remain excluded, later readings remain visible and latest state follows observation time and then write order

## MODIFIED Requirements

### Requirement: Embedded local persistence
The system SHALL store all data points selected for persistence in embedded segments in the resolved per-agent directory, subject to the global retention policy. The system MUST NOT require SQLite or any standalone database server.

#### Scenario: Data survives restart
- **WHEN** the agent has stored data points, is stopped cleanly, and is started again with the same parent and agent identity
- **THEN** retained numeric and text histories remain separately retrievable by range, and the latest scalar read returns the newest stored reading of either kind for each series

#### Scenario: Uncreatable data directory
- **WHEN** the configured data directory cannot be created or opened (permissions, disk full)
- **THEN** the agent exits with a non-zero status and an error describing the storage failure

### Requirement: Clean storage lifecycle
The store SHALL be opened at startup and closed cleanly during graceful shutdown, flushing pending writes, so that a clean stop never corrupts stored data.

#### Scenario: Clean shutdown preserves data
- **WHEN** the agent shuts down gracefully after storing data points
- **THEN** on next startup the store opens without repair and all retained data points are intact

### Requirement: Durable source separation
Each source SHALL have a durable descriptor relating its ID to its effective host, port, and database. The agent SHALL register or validate the descriptor before collecting or serving scoped data. The logical identity of an attributed observation SHALL include the source, metric name, and timestamp. Existing source-less data SHALL remain preserved and unassigned through upgrade.

#### Scenario: Identical names and instants on two sources
- **WHEN** two sources store different values for the same metric name and timestamp
- **THEN** both points remain retrievable in their own histories

#### Scenario: Return to an earlier source
- **WHEN** the agent uses source A, then B, then A in separate runs against the same data directory
- **THEN** each run sees only its current source history and A reuses its original descriptor and retained records

#### Scenario: Upgrade preserves legacy observations
- **WHEN** an existing directory contains observations without source identity
- **THEN** the upgraded agent starts in its own child and leaves the old flat files untouched, outside all queries and housekeeping

#### Scenario: Descriptor registration fails
- **WHEN** the source descriptor cannot be durably registered or a stored descriptor conflicts with the current tuple for its ID
- **THEN** startup fails with an error identifying source registration before any metric collection or source-aware serving begins

### Requirement: Directory-wide self history

Agent history SHALL follow the resolved agent directory across restarts,
builds and PostgreSQL source changes. Use one snapshot per interval plus
launch context. Global housekeeping SHALL continue to apply to all history
when disabling self sampling and access.

#### Scenario: Shorter policy
- **WHEN** retention is shortened from seven days to one day and the agent restarts
- **THEN** older self snapshots and PostgreSQL samples disappear from range reads immediately

#### Scenario: Re-enable
- **WHEN** monitoring is re-enabled in the same agent directory after a source change
- **THEN** retained self history remains visible and the new launch is marked

#### Scenario: Upgrade from logical file lengths
- **WHEN** old flat history contains logical file lengths from an earlier build
- **THEN** the new child leaves those records untouched and does not present their values as allocated space or growth

#### Scenario: Outage across a rotation
- **WHEN** a PostgreSQL outage spans two segments
- **THEN** the retained outage is shown once and never spans a restart

### Requirement: Logical storage estimates by owner

The agent SHALL track the logical bytes of live keys and values for self
records and each PostgreSQL source including earlier sources. Keep legacy
points separate. Include preserved state and exclude accounting metadata.
Record the first complete measurement and subsequent minute samples under
global retention only when both sampling and breakdown are enabled.

#### Scenario: Reopen an existing directory
- **WHEN** a directory has history for two databases across several segments and monitoring starts
- **THEN** both databases and self-monitoring have distinct logical totals after recovery
- **AND** reads, failed commits, retries and suppressed writes do not inflate the totals

#### Scenario: Cleanup
- **WHEN** a segment is retired and the agent restarts during physical removal
- **THEN** its retired bytes stop contributing exactly once and preserved state is counted once

### Requirement: Low-overhead logical accounting recovery
The agent SHALL save a versioned, checksummed checkpoint in Badger before the first monitored write, periodically and on orderly shutdown. Include a timestamp, a storage revision, source totals and per-series time boundaries. Exclude recovery metadata from estimates. Ordinary appends to a known series SHALL need no extra persistent counter update, transaction or sync. Combine a checkpoint with size history when both are due.

#### Scenario: Clean or abrupt restart
- **WHEN** the agent reopens a directory with trustworthy metadata even after a configuration or source change
- **THEN** reuse a current checkpoint or read only the catalog, adjustments and surviving points beyond each recorded boundary
- **AND** never scan all metric history or publish partial results

#### Scenario: Earlier records change
- **WHEN** a registration, late insert, replacement or other change inside the writable segment affects bytes outside replay
- **THEN** persist corrections atomically with that transaction and absorb them exactly once at the next checkpoint
- **AND** a second interruption during recovery, concurrent changes and failed commits preserve the same totals as the live data

#### Scenario: Untrusted accounting
- **WHEN** the store contains data without compatible recovery metadata or validation fails
- **THEN** keep normal collection working, report the breakdown unavailable and preserve existing data without initiating a full scan

#### Scenario: Disabled sampling or breakdown
- **WHEN** either switch is off
- **THEN** keep internal accounting and checkpoints active without writing size history or serving the breakdown
- **AND** re-enabling both switches includes changes made while disabled
