## Purpose

Defines how collected metric data points are persisted in an embedded local database so that they survive restarts and can be queried efficiently by metric name and time range, without any external database server.

## Requirements

### Requirement: Embedded local persistence
The system SHALL store all collected data points in an embedded database running in-process, using the data directory from the agent config. The system MUST NOT require SQLite or any standalone database server.

#### Scenario: Data survives restart
- **WHEN** the agent has stored data points, is stopped cleanly, and is started again with the same data directory
- **THEN** all previously stored data points are retrievable

#### Scenario: Uncreatable data directory
- **WHEN** the configured data directory cannot be created or opened (permissions, disk full)
- **THEN** the agent exits with a non-zero status and an error describing the storage failure

### Requirement: Durable write path
Every data point produced by collection SHALL be written to the store. A collection run is only considered successful after its data point has been persisted.

#### Scenario: Collected point is stored
- **WHEN** the collection engine produces a data point
- **THEN** it is durably present in the store and retrievable by subsequent queries

#### Scenario: Storage failure surfaced
- **WHEN** a write to the store fails
- **THEN** the failure is logged with the metric name under the agent repeat policy and the agent continues collecting subsequent data points

### Requirement: Time-range retrieval
The system SHALL retrieve data points for one specified source and metric name whose timestamps fall within an inclusive start/end time range. Results SHALL be ordered by ascending timestamp. Reads scoped to a known source SHALL exclude points attributed to other sources and all source-less records.

#### Scenario: Range query returns matching points
- **WHEN** data points for a source and metric exist at times both inside and outside the requested range
- **THEN** only matching points inside the range are returned in ascending timestamp order

#### Scenario: Unknown metric returns empty result
- **WHEN** the requested source has no stored points for the named metric in the range, even if other sources have points
- **THEN** the result is an empty collection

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
A successful dynamic result SHALL be stored as one complete snapshot identified by PostgreSQL source, exact family name, and collection timestamp. The snapshot SHALL retain the execution's base type and exact category membership, including empty results and explicit numeric zeros. Publication SHALL be atomic. Inclusive historical reads SHALL return ordered successful snapshots for the selected family and source. Identical retries SHALL be idempotent and conflicting contents for an existing identity SHALL fail. Dynamic family identities SHALL remain unambiguous with ordinary metric names and other families.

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
