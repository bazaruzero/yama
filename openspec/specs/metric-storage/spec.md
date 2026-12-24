## Purpose

Defines how collected metric data points are persisted in an embedded local database so that they survive restarts and can be queried efficiently by metric name and time range, without any external database server.

## Requirements

### Requirement: Embedded local persistence
The system SHALL store all data points selected for persistence in embedded segments in the resolved per-agent directory, subject to the global retention policy. The system MUST NOT require SQLite or any standalone database server.

#### Scenario: Data survives restart
- **WHEN** the agent has stored data points, is stopped cleanly, and is started again with the same parent and agent identity
- **THEN** retained numeric and text histories remain separately retrievable by range, and the latest scalar read returns the newest stored reading of either kind for each series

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
The store SHALL publish all retained outputs from one group together under the current source using the ordinary point and family histories. Apply changes_only independently per output, per child for multi, per complete records snapshot and per complete dynamic snapshot, using the same rules as standalone observations. A write failure or cancellation before publication MUST leave all records and name registrations for that observation unpublished. Retries MUST preserve atomicity.

#### Scenario: Late failure
- **WHEN** an earlier point could be stored but a later snapshot conflicts with existing history
- **THEN** no new part of the group becomes visible and previous history remains intact

#### Scenario: Changes across a restart
- **WHEN** a filtered group repeats one child and a complete family from a previous run while a sibling changes and an unfiltered value repeats
- **THEN** only the changed child and the unfiltered value gain timestamps at the new cycle time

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

### Requirement: Host-specific OS history

OS history SHALL follow the normalized local identity in the resolved
agent directory. Each host identity SHALL have separate observation
history and comparison state. The agent SHALL commit due readings
together at their observation time, preserve real zeros, keep unavailable
measurements distinguishable and retain complete device membership for
each sample. Host records SHALL have no effect on SQL name resolution.

#### Scenario: Change PostgreSQL source
- **WHEN** the database changes or the agent restarts on the same host in the same data directory
- **THEN** previously retained host measurements remain available and SQL source histories stay separate

#### Scenario: Move and return
- **WHEN** the directory is used on a new FQDN or with a short fallback name
- **THEN** readings from the former identity cannot appear in the new view or suppress new observations
- **AND** returning to the original identity resumes its retained history

#### Scenario: Failed publication
- **WHEN** saving the due groups fails
- **THEN** no partial batch is visible and a failed information update cannot suppress its next successful write

### Requirement: Retained OS state and usage

The agent SHALL apply global age and size limits to OS observations,
including while collection is disabled. Account for OS logical bytes
separately from self-monitoring and SQL sources during collection,
recovery, rotation and retirement. Persist the first observation of each
host information field and subsequent changes only. Retain the necessary
state at the history boundary. Continue to read pre-feature history.

#### Scenario: Unchanged values across retirement
- **WHEN** an unchanged total memory value precedes a retired segment boundary
- **THEN** a retained as-of request can still return the value and original observation time
- **AND** no synthetic raw point appears inside the retained period or on the next unchanged poll

#### Scenario: Recovery and size accounting
- **WHEN** collection spans a rotation, a process interruption and a size-based retirement
- **THEN** each surviving measurement remains readable once and each retained OS contribution is counted once
- **AND** registration, checkpoint recovery and ordinary appends avoid full history scans and additional disk syncs per sample

#### Scenario: Disabled or re-enabled
- **WHEN** an operator disables a group, runs cleanup and re-enables it on the same host
- **THEN** collection resumes with the surviving history and fresh rate baselines

### Requirement: Reversible compression of sorted tables
The agent SHALL use the selected compression for newly built sorted
tables in the active segment and its successors. The method MUST map to
no block compression, Snappy, or Zstandard at the selected level. Changes
MUST preserve the format of metric values, logical accounting, rotation
and retention rules. Selection SHALL NOT trigger a history rewrite.

#### Scenario: Reopen and rotate
- **WHEN** an operator restarts with a different method and a writer later rotates
- **THEN** newly built tables in the reopened and successor segments use the new method
- **AND** existing tables remain readable with their original methods

#### Scenario: Return to the original setting
- **WHEN** history spans Snappy, Zstandard and uncompressed tables and the setting is removed
- **THEN** reads across active and closed segments return the original values, types and timestamps
- **AND** subsequent tables use Snappy and unchanged readings still obey changes_only

#### Scenario: Large values
- **WHEN** the agent writes values at or above 32 KiB
- **THEN** their payloads still go to the value log and neither the value log nor the memtable WAL gains table compression

### Requirement: Bounded reservation during history reads

History readers SHALL limit speculative reservation for copied values to
128 KiB per concurrent history stream, independent of the length of the requested
time interval. Reads SHALL preserve existing results even when a value exceeds
the reservation. This restriction applies only to advance reservation.

#### Scenario: Empty and single-record reads

- **WHEN** a history stream reads zero or one record
- **THEN** the reader reserves no additional space for future records

#### Scenario: Multiple pages of similar values

- **WHEN** a history stream contains multiple full pages of similar observations
- **THEN** the reader reuses available space between pages and returns all observations in the requested order

#### Scenario: Uneven observations

- **WHEN** a large value is mixed with smaller values or exceeds 128 KiB
- **THEN** the reader preserves the full value without reserving the same large size for every remaining observation

### Requirement: Managed local credential files
The agent SHALL isolate the hidden `.pg.k` (0400, 32 random bytes)
and `.pg.e` (0600, versioned authenticated ciphertext) in the
owner's private 0700 per-agent root beside the catalog. Require ownership
by the effective service user, regular files and one link. Bind encryption
to this installation's Linux machine identity and authenticate the exact
effective PostgreSQL host, port and user. Preserve history and exclude the
pair from segment deletion and size pressure. Retain store locking and
rejection of unrecognized objects. Bound local credential reads and
reject passwords over 16 MiB before writing either file.

#### Scenario: Restart, rotation and database change
- **WHEN** the agent reopens a store, retires history or changes only database
- **THEN** it can read the same credential and cleanup leaves both files intact

#### Scenario: Identity, corruption and links
- **WHEN** the machine, host, port or user differs, stored bytes are corrupt or a credential path has unsafe ownership, mode, type or links
- **THEN** the agent refuses reuse without trying a login or modifying unsafe objects

#### Scenario: Interrupted publication
- **WHEN** a write stops before the config replacement
- **THEN** the inline value still authorizes retry after restart and no unrelated file or history is removed
- **AND** the only reserved credential staging names are `.pg.k.tmp` and `.pg.e.tmp`

#### Scenario: Oversized credential
- **WHEN** a stored envelope exceeds the largest supported size
- **THEN** reuse fails without loading the entire file and a supported inline value can replace it on a safe path

### Requirement: Source-bound status publication

The existing atomic group write SHALL publish a successful paired family and status in one transaction, respecting configured change filtering. A rejected group SHALL publish no measurements. Independent suspension or failure metadata SHALL be confined to the configured text history for the verified source.

#### Scenario: Atomic rejection
- **WHEN** another required output is invalid
- **THEN** no successful status or measurement from that row becomes visible

### Requirement: Canonical records storage

Each records snapshot SHALL use one text point in ordinary source history with the group timestamp, complete schema and rows ordered by exact UTF-8 key. The changes_only comparison SHALL ignore input row order and retain changes to fields, display order, values or membership, including transitions to empty.

#### Scenario: Reordered result
- **WHEN** the same rows arrive in a different order with changes_only enabled
- **THEN** no additional point is required for the records output

#### Scenario: Empty boundary
- **WHEN** the last active operation disappears
- **THEN** a new complete snapshot supersedes the previous set for that source

### Requirement: Database ownership of stored names

An enabled PostgreSQL series SHALL keep one target database under its configured source. Check individual published names including multi children, status and dynamic families before collection or serving. Durable bindings SHALL survive restart and segment rollover. Treat existing unbound history as belonging to the anchor, including sealed observations and retained change state. Reject conflicting assignments before use. A directory with alternate bindings SHALL reject a writer that cannot preserve them. Default-only directories SHALL stay compatible.

#### Scenario: Restart with a conflicting target
- **WHEN** a database-local name is assigned to a different database or to the default after restart
- **THEN** the agent rejects that configuration without joining histories

#### Scenario: Independent sources
- **WHEN** the same name belongs to a different source tuple
- **THEN** the bindings do not conflict and existing points remain in their original histories
