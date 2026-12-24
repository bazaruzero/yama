## ADDED Requirements

### Requirement: Family availability binding

A PostgreSQL family graph MAY declare a nonempty `status_metric` string naming a separate status history. The loader SHALL reject inappropriate graph shapes, empty, non-string or conflicting references at startup without an agent connection.

#### Scenario: Missing name
- **WHEN** a graph sets a blank status reference
- **THEN** the dashboard rejects the graph with the affected option
