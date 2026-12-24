## ADDED Requirements

### Requirement: Member identity and aggregation options

The dashboard SHALL accept strict opt-in Boolean settings `identity_keys` for PostgreSQL families, `sum_members` for PostgreSQL family rates or deltas and `aggregate_only` for named PostgreSQL counter rates or deltas. It SHALL reject invalid combinations and types at startup without requiring an agent.

#### Scenario: Totals from counter observations
- **WHEN** a PostgreSQL family delta uses identity keys, reset_family and sum_members
- **THEN** the graph can load offline

#### Scenario: Incompatible input
- **WHEN** a named graph requests family reduction or a raw family requests sum_members
- **THEN** graph validation rejects the option
