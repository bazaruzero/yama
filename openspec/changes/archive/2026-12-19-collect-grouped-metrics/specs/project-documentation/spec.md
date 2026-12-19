## ADDED Requirements

### Requirement: Grouped collection examples
The guides and configuration templates SHALL explain how to configure a group and provide a runnable example. Include a commented example in config.yaml.example showing the separate metrics file, compatible examples in metrics.yaml.example, result shapes, PostgreSQL version needs for the shared CTE, limits, filtering, failure and scheduling semantics, diagnostic scope, upgrade and rollback. Both sandbox dashboards MUST use the descriptive names in the shared definitions including the wait color prefix. Document the old name mapping and impact on history.

#### Scenario: Follow the sandbox example
- **WHEN** a DBA follows the documented sandbox configuration
- **THEN** one activity query reads pg_stat_activity once for utilization, state, user, wait type, event and autovacuum counts, and each panel references a configured output or independent series

#### Scenario: Preserve historical access
- **WHEN** a DBA wants to keep the old series
- **THEN** the guide explains how to retain old output names, aliases and panel references without rewriting storage
