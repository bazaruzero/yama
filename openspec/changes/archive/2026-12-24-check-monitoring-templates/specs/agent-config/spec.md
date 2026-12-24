## ADDED Requirements

### Requirement: One-shot monitoring template checks

The agent SHALL support mutually exclusive `--check-template` and `--check-fixture` modes using the existing agent and metrics paths and a check-only `--graphs` path defaulting to graphs.yaml. Reject invalid mode combinations without launching a service. Load the agent, metrics, enabled SQL files including version variants, and graph definitions with normal strict field, path and timeout rules before any connection. An offline check SHALL use no network. Neither mode SHALL listen, schedule, open agent storage, modify configuration, import passwords or write service logs.

#### Scenario: Valid local files
- **WHEN** the agent cannot reach the configured PostgreSQL server but the template is valid
- **THEN** the offline check succeeds without contacting the server or generating service files

#### Scenario: Unselected file missing
- **WHEN** a version variant of an enabled job references a missing SQL file
- **THEN** either check fails before attempting to connect
