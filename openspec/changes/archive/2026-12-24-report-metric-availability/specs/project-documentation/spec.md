## ADDED Requirements

### Requirement: Availability operator guidance

The guides SHALL explain paired outputs, exact state rules, the difference between a successful empty result and absence, marker scope, retained observations, minimum versions, migration and rollback. Include checksum and partial size examples.

#### Scenario: Inspect last-known state
- **WHEN** a DBA reads the example
- **THEN** the observed state has an explicit timestamp and does not claim to explain the entire selection
