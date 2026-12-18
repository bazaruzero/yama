## Purpose

Align the dashboard listener, agent destinations and displayed endpoints.

## MODIFIED Requirements

### Requirement: Frontend system configuration file
The system SHALL load a frontend system configuration file in YAML format containing the legacy agent backend address (`agent.host` defaults to `localhost`, `agent.port` defaults to `19260`), the HTTP timeout for calls to the agent (`agent.timeout`, a positive duration defaulting to `5s`), the dashboard listen address (`ui.listen`, defaulting to `:19269`), and the polling interval for automatic refresh (`refresh.interval`, a positive duration defaulting to `5s`). The system SHALL apply documented defaults for every optional field. Any duration field set to zero or a negative value, and any field that cannot be parsed, SHALL cause exit with a non-zero status and an error naming the file and field. Unknown and duplicate fields SHALL be rejected. The frontend SHALL accept either the legacy `agent` section or a nonempty `agents` map, rejecting simultaneous sections. With legacy settings or no section, the sole ID SHALL be `default`. The independent positive duration `refresh.agent_healthcheck_interval` SHALL default to 30s. These durations SHALL accept duration strings and integer seconds.

#### Scenario: Minimal config applies defaults
- **WHEN** the frontend is started with a system config containing only the agent address fields
- **THEN** the frontend listens on `:19269`, polls every 5 seconds, and bounds agent calls at 5 seconds

#### Scenario: Fully specified config honored
- **WHEN** the system config sets the agent host/port to a remote agent, `ui.listen` to a custom address, and a 30-second polling interval
- **THEN** the frontend uses that remote agent on selection and serves the dashboard on the custom address with 30-second refresh

#### Scenario: Non-positive duration rejected
- **WHEN** the system config sets `refresh.interval` to `0s` or a negative duration
- **THEN** the frontend exits with a non-zero status and an error naming `refresh.interval` and its file

#### Scenario: Unknown field rejected
- **WHEN** the system config contains a field other than the documented system fields
- **THEN** the frontend exits with a non-zero status and a parse error identifying the unknown field

#### Scenario: Malformed YAML
- **WHEN** the system config file is not valid YAML
- **THEN** the frontend exits with a non-zero status and an error message identifying the file and parse problem

#### Scenario: Old and new settings mixed
- **WHEN** a file contains both agent and agents or explicitly defines an empty agents map
- **THEN** startup fails with the file and offending settings identified

#### Scenario: Legacy configuration and independent directory interval
- **WHEN** a legacy deployment sets a 15-second chart refresh and no health interval
- **THEN** it has one agent named default and the directory checks every 30 seconds
- **AND** an explicit positive health interval in integer seconds changes only directory checks

#### Scenario: Preserve listener and agent port during an upgrade
- **WHEN** the operator sets `agent.port` to 8080 and `ui.listen` to `127.0.0.1:8081`
- **THEN** the dashboard connects to port 8080 and listens only on `127.0.0.1:8081`

#### Scenario: Dashboard address unavailable
- **WHEN** the selected dashboard address is already in use
- **THEN** startup fails without trying a neighboring port

### Requirement: Configured agent endpoint for display
The frontend SHALL use each agent's effective host and port as the displayed agent endpoint. These fields identify the API destination. The frontend SHALL obtain the monitored PostgreSQL source via that API without requiring access to the agent's configuration file.

#### Scenario: Agent on a different machine
- **WHEN** `webui.yaml` selects a remote agent endpoint
- **THEN** the displayed agent endpoint uses that host and port, and source discovery is performed against that endpoint

#### Scenario: Default agent endpoint
- **WHEN** neither an `agent` nor an `agents` section is provided
- **THEN** the frontend displays `localhost:19260` as the agent endpoint

### Requirement: Named agent registry

Each named agent SHALL have a unique case-sensitive ID made of ASCII letters, digits, hyphens, underscores and dots excluding empty, dot and double dot. The frontend SHALL require a nonblank host, accept ports 1 through 65535 with 19260 as the omitted value, and apply a positive timeout defaulting to 5s. It SHALL accept optional string fields `description`, `environment`, `group` and `graphs`. The frontend SHALL reject malformed entries, invalid values and unknown fields at startup with the configuration file and offending setting identified. Configuration validation SHALL require no network access.

#### Scenario: Several endpoints
- **WHEN** the operator defines two named hosts and overrides port and timeout for only the second
- **THEN** the first uses port 19260 and a five-second timeout and the second uses its overrides
- **AND** either endpoint can be unavailable when the frontend starts

#### Scenario: Invalid settings
- **WHEN** an entry repeats an ID, has an unsafe path segment, omits its host, uses an invalid port or timeout, or supplies an unknown field
- **THEN** the frontend rejects the configuration before listening

#### Scenario: Agents upgraded separately
- **WHEN** a dashboard lists one host with no port and a second host with port 8080
- **THEN** it connects to the first host on 19260 and the second on 8080
