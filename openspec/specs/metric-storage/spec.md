## Purpose

Defines how collected metric data points are persisted in an embedded local database so that they survive restarts and can be queried efficiently by metric name and time range, without any external database server.

## Requirements

### Requirement: Embedded local persistence
The system SHALL store all data points selected for persistence in an embedded database running in-process, using the data directory from the agent config. The system MUST NOT require SQLite or any standalone database server.

#### Scenario: Data survives restart
- **WHEN** the agent has stored data points, is stopped cleanly, and is started again with the same data directory
- **THEN** numeric and text histories remain separately retrievable by range, and the latest scalar read returns the newest stored reading of either kind for each series

#### Scenario: Uncreatable data directory
- **WHEN** the configured data directory cannot be created or opened (permissions, disk full)
- **THEN** the agent exits with a non-zero status and an error describing the storage failure

### Requirement: Durable write path
Every point SHALL be persisted unless `changes_only` suppresses an unchanged reading. A run SHALL succeed only after all required writes succeed or the existing durable readings match. A failed lookup SHALL fail the run without assuming that the history is empty.

#### Scenario: Collected point is stored
- **WHEN** the collection engine produces a data point selected for persistence
- **THEN** the store retains the point durably, includes numeric points in range reads and makes the newest numeric or text reading available through the latest read

#### Scenario: Storage failure surfaced
- **WHEN** a write to the store fails
- **THEN** the failure is logged with the metric name under the agent repeat policy and the agent continues collecting subsequent data points

### Requirement: Time-range retrieval
The system SHALL retrieve numeric or text data points separately for one specified source and metric name whose timestamps fall within an inclusive start/end time range. Results SHALL be ordered by ascending timestamp. Reads scoped to a known source SHALL exclude points attributed to other sources and all source-less records.

#### Scenario: Range query returns matching points
- **WHEN** numeric data points for a source and metric exist at times both inside and outside the requested range
- **THEN** only matching numeric points inside the range are returned in ascending timestamp order

#### Scenario: Unknown metric returns empty result
- **WHEN** the requested source has no stored numeric points for the named metric in the range, even if other sources have numeric points
- **THEN** the result is an empty collection

#### Scenario: Read stored text after restart
- **WHEN** a client requests the complete text history after an unchanged poll and a later transition
- **THEN** the result contains the initial string and the changed string at their original timestamps, with no numeric or synthetic samples

### Requirement: Clean storage lifecycle
The store SHALL be opened at startup and closed cleanly during graceful shutdown, flushing pending writes, so that a clean stop never corrupts stored data.

#### Scenario: Clean shutdown preserves data
- **WHEN** the agent shuts down gracefully after storing data points
- **THEN** on next startup the store opens without repair and all data points are intact

### Requirement: Durable source separation
Each source SHALL have a durable descriptor relating its ID to its effective host, port, and database. The agent SHALL register or validate the descriptor before collecting or serving scoped data. The logical identity of an attributed observation SHALL include the source, metric name, and timestamp. Existing source-less data SHALL remain preserved and unassigned through upgrade.

#### Scenario: Identical names and instants on two sources
- **WHEN** two sources store different values for the same metric name and timestamp
- **THEN** both points remain retrievable in their own histories

#### Scenario: Return to an earlier source
- **WHEN** the agent uses source A, then B, then A in separate runs against the same data directory
- **THEN** each run sees only its current source history and A reuses its original descriptor and records

#### Scenario: Upgrade preserves legacy observations
- **WHEN** an existing directory contains observations without source identity
- **THEN** the upgraded agent can collect attributed observations in the directory and preserves the old records outside scoped queries

#### Scenario: Descriptor registration fails
- **WHEN** the source descriptor cannot be durably registered or a stored descriptor conflicts with the current tuple for its ID
- **THEN** startup fails with an error identifying source registration before any metric collection or source-aware serving begins

### Requirement: Durable dynamic snapshot history
A successful dynamic result selected for persistence SHALL be stored as one complete snapshot identified by PostgreSQL source, exact family name, and collection timestamp. The snapshot SHALL retain the execution's base type and exact category membership, including empty results and explicit numeric zeros. Publication SHALL be atomic. Inclusive historical reads SHALL return ordered successful snapshots for the selected family and source. Identical retries SHALL be idempotent and conflicting contents for an existing identity SHALL fail. Dynamic family identities SHALL remain unambiguous with ordinary metric names and other families.

#### Scenario: Empty and zero survive restart
- **WHEN** a family records an empty snapshot followed by an explicit zero and the store is reopened
- **THEN** a scoped range read returns two successful snapshots with the original membership and type

#### Scenario: Source and family separation
- **WHEN** the same category and timestamp occur in different families or on different sources
- **THEN** each scoped family read returns only its own snapshot

#### Scenario: Concurrent read during publication
- **WHEN** a reader overlaps an attempted multi-row snapshot write
- **THEN** it observes either the previously committed history or the history with the complete new snapshot

#### Scenario: Snapshot replay
- **WHEN** a write repeats the same identity and content or tries to replace that identity with different content
- **THEN** the identical repeat leaves one snapshot and the conflicting repeat fails with the original snapshot still readable

#### Scenario: Changed configured base type
- **WHEN** collection for a family resumes with a different configured base type
- **THEN** the earlier snapshots still report their stored types

#### Scenario: Existing point data preserved
- **WHEN** a data directory containing existing source-bound and legacy points is used for dynamic collection
- **THEN** ordinary metric reads keep their prior source behavior and the dynamic snapshots remain independent of those points

### Requirement: Historical scalar state
A source-scoped lookup with an inclusive cutoff SHALL resolve the newest persisted reading of either scalar kind through that time for the exact name, even when the reading predates a client's selected window. It SHALL retain the stored type, value and timestamp and use commit order to resolve equal timestamps. A cutoff before every reading SHALL return absence.

#### Scenario: Sparse changes across periods
- **WHEN** a value changes between two windows that contain no samples
- **THEN** lookups at the respective ends return the values recorded before each window

#### Scenario: Historical cutoff outside the key domain
- **WHEN** the requested time falls before or after every representable storage timestamp
- **THEN** the lookup yields absence or the newest available value respectively, without time wraparound

### Requirement: Compare with the latest stored reading
The store SHALL retain scalar text and numeric changes with their original timestamps across restarts. When filtering is enabled, compare with the newest persisted reading for the same source and exact series or family, including samples stored before filtering was enabled. The first result and every changed result SHALL be saved at the current cycle timestamp. An unchanged result MUST cause no write or timestamp update. Without filtering every successful sample SHALL be saved.

A change of stored type SHALL count as a change. Compare text exactly and numeric values after conversion to `float64`. Very large integers can lose precision and compare equal. Positive and negative zero SHALL compare equal. Repeated scalar NaN values of the same type SHALL count as unchanged. Compare a dynamic snapshot by base type and complete mapping of category names to numeric values. Row order SHALL have no effect. Empty results and explicit zeros SHALL remain distinct.

#### Scenario: Restart, repetition and return
- **WHEN** an agent stores A, restarts with the same source and reads A, B, B, A with filtering enabled
- **THEN** history retains the initial A and only the transitions to B and back to A with their respective cycle timestamps

#### Scenario: Equal timestamps across record kinds
- **WHEN** numeric and text readings for one source and series share the newest UTC nanosecond
- **THEN** the latest read and change comparison use the most recently saved reading

#### Scenario: Changing source or type
- **WHEN** a value matches only a record in another source or has a different stored type
- **THEN** the current source stores a new reading

#### Scenario: Complete dynamic comparison
- **WHEN** a filtered family reorders rows, changes a value, loses a category, becomes empty twice and then returns one category at zero
- **THEN** it omits the reorder and repeated empty result and saves every other transition as a complete snapshot

#### Scenario: Missing comparison data due to error
- **WHEN** the newest stored reading cannot be decoded
- **THEN** the comparison fails without appending a replacement

### Requirement: Bounded reverse scalar history

A history page SHALL cover one exact name and source. It SHALL return the latest stored readings through each inclusive endpoint, or absence at either endpoint, and at most 25 persisted readings after the start through the end in descending timestamp order. Repeated values, original types, strings and numeric values SHALL be preserved. For equal timestamps the later write SHALL come first. Pages SHALL resume after the last emitted record, including across ties, without rescanning earlier pages, counting the range or materializing its entire contents. Failed and cancelled reads SHALL return no usable partial result.

#### Scenario: Page across a type switch
- **WHEN** a string and a number for the same metric share a timestamp across a page boundary
- **THEN** both are available exactly once, newest write first, and state at that timestamp uses the later write

#### Scenario: Unchanged value before a window
- **WHEN** only an earlier value exists for the selected source and another source has newer readings
- **THEN** the two endpoints retain the earlier reading and the page has no records

#### Scenario: No recorded opening state
- **WHEN** the first known reading occurs after the start
- **THEN** the opening state is absent and later observations appear normally

#### Scenario: Failure while reading
- **WHEN** a stored record cannot be decoded or the request is cancelled
- **THEN** the lookup fails without publishing partial readings

### Requirement: Atomic grouped observations
The store SHALL publish all retained outputs from one group together under the current source using the ordinary point and family histories. Apply changes_only independently per output, per child for multi and per complete dynamic snapshot, using the same rules as standalone observations. A write failure or cancellation before publication MUST leave all records and name registrations for that observation unpublished. Retries MUST preserve atomicity.

#### Scenario: Late failure
- **WHEN** an earlier point could be stored but a later snapshot conflicts with existing history
- **THEN** no new part of the group becomes visible and previous history remains intact

#### Scenario: Changes across a restart
- **WHEN** a filtered group repeats one child and a complete family from a previous run while a sibling changes and an unfiltered value repeats
- **THEN** only the changed child and the unfiltered value gain timestamps at the new cycle time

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
