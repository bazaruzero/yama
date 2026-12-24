## ADDED Requirements

### Requirement: Versioned records in scalar history

Latest and history reads SHALL carry one records snapshot as a string in an ordinary text point. The JSON envelope SHALL include format yama.records.v1, the key field, ordered typed field declarations and rows with cells in the same field order. Keep the same source verification, cutoff, cursor, limits and read-only policy.

#### Scenario: Historical schema
- **WHEN** a newer snapshot has a different field order
- **THEN** each point remains readable under its own recorded schema
