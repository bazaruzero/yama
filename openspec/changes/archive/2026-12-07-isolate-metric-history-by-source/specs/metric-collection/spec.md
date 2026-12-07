## ADDED Requirements

### Requirement: Source attribution at collection time
Every new observation SHALL be bound to the source of the collecting agent's PostgreSQL connection. This applies to scalar gauges, counters, and each multi-metric child. Collection SHALL preserve existing names, values, types, cycle timestamps, schedules, timeouts, and connection limits. A failed source-bound write SHALL count as a collection failure and SHALL follow existing failure reporting and subsequent scheduling behavior.

#### Scenario: Multi and scalar measurements share a source
- **WHEN** an agent collects a scalar metric and a multi metric in one cycle
- **THEN** the scalar point and every child have the collecting source and the original shared UTC cycle timestamp

#### Scenario: Agent target changes on restart
- **WHEN** the agent is restarted with a different source tuple and the same data directory
- **THEN** subsequent observations are bound to the new source and prior observations retain their stored attribution
