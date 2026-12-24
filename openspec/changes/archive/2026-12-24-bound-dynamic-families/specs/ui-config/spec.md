## ADDED Requirements

### Requirement: Coverage gauge on family graphs

A PostgreSQL family chart MAY reference an omission gauge via omitted_metric. The loader SHALL reject invalid shapes, empty strings and conflicts with other graph inputs.

#### Scenario: Ambiguous evidence
- **WHEN** one name is used for both a status and omission count
- **THEN** the graph is rejected offline
