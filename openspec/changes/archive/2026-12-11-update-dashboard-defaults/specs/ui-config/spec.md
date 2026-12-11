## Purpose

Define the automatic refresh interval when the frontend config omits it.

## MODIFIED Requirements

### Requirement: Frontend system configuration file
The system SHALL load a frontend system configuration file in YAML format containing: the agent backend address (`agent.host` defaults to `localhost`, `agent.port` defaults to `8080`), the HTTP timeout for calls to the agent (`agent.timeout`, a positive duration defaulting to `5s`), the dashboard listen address (`ui.listen`, defaulting to `:8081`), and the polling interval for automatic refresh (`refresh.interval`, a positive duration defaulting to `5s`). The system SHALL apply documented defaults for every optional field. Any duration field set to zero or a negative value, and any field that cannot be parsed, SHALL cause exit with a non-zero status and an error naming the file and field. Unknown fields SHALL be rejected.

#### Scenario: Minimal config applies defaults
- **WHEN** the frontend is started with a system config containing only the agent address fields
- **THEN** the frontend listens on `:8081`, polls every 5 seconds, and bounds agent calls at 5 seconds

#### Scenario: Fully specified config honored
- **WHEN** the system config sets the agent host/port to a remote agent, `ui.listen` to a custom address, and a 30-second polling interval
- **THEN** the frontend connects to that remote agent and serves the dashboard on the custom address with 30-second refresh

#### Scenario: Non-positive duration rejected
- **WHEN** the system config sets `refresh.interval` to `0s` or a negative duration
- **THEN** the frontend exits with a non-zero status and an error naming `refresh.interval` and its file

#### Scenario: Unknown field rejected
- **WHEN** the system config contains a field other than the documented agent, ui, and refresh fields
- **THEN** the frontend exits with a non-zero status and a parse error identifying the unknown field

#### Scenario: Malformed YAML
- **WHEN** the system config file is not valid YAML
- **THEN** the frontend exits with a non-zero status and an error message identifying the file and parse problem
