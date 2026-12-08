## ADDED Requirements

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
