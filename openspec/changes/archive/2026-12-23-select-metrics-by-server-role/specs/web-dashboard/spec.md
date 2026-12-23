## Purpose

Make role-related pauses understandable in Self Monitoring.

## ADDED Requirements

### Requirement: Metric Health explains role suspension

Metric Health help SHALL describe the existing Suspended series as including
source outages, unavailable SQL for a server version, excluded roles and
restricted jobs whose role is unknown.
The dashboard SHALL preserve existing series and diagnostics.

#### Scenario: An operator inspects paused jobs
- **WHEN** the operator opens Metric Health help on a connected agent
- **THEN** the text explains why a role restriction can suspend a job even with connectivity
- **AND** no independent database check or extra request is needed
