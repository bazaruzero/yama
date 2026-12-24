## ADDED Requirements

### Requirement: Historical settings guidance

The operator guide SHALL show an XID freeze reference, an optional effective failsafe and a separate theoretical wraparound level. It SHALL explain gauge units, sparse history, limits, minimum versions, migration and rollback.

#### Scenario: Migrate the age chart
- **WHEN** a DBA follows the documented configuration
- **THEN** the settings are separate from the database family and earlier history is not backfilled
