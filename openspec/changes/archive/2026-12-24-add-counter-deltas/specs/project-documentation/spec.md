## ADDED Requirements

### Requirement: Event count operator guidance

The dashboard guide and example SHALL show a Deadlocks column chart and explain observed intervals, zero, gaps, dense sums, partial coverage, minimum support and rollback.

#### Scenario: Observe one event
- **WHEN** the stored counter increases by one in five seconds
- **THEN** the example explains a single event regardless of the polling cadence
