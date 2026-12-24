## ADDED Requirements

### Requirement: Per-database monitoring guide

The operator guide SHALL show how to reuse a SQL file for distinct database jobs. Explain the minimum version, source identity and history protection, least privileges, shared limit and switch cost, recovery, upgrade and rollback.

#### Scenario: A new local view
- **WHEN** the DBA needs a second database using the same view
- **THEN** the example shows distinct names and one shared connection budget
