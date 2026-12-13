## Purpose

Define the set of agents reachable through one web frontend and resolve their dashboard definitions.

## MODIFIED Requirements

### Requirement: Frontend system configuration file
The system SHALL load a frontend system configuration file in YAML format containing the legacy agent backend address (`agent.host` defaults to `localhost`, `agent.port` defaults to `8080`), the HTTP timeout for calls to the agent (`agent.timeout`, a positive duration defaulting to `5s`), the dashboard listen address (`ui.listen`, defaulting to `:8081`), and the polling interval for automatic refresh (`refresh.interval`, a positive duration defaulting to `5s`). The system SHALL apply documented defaults for every optional field. Any duration field set to zero or a negative value, and any field that cannot be parsed, SHALL cause exit with a non-zero status and an error naming the file and field. Unknown and duplicate fields SHALL be rejected. The frontend SHALL accept either the legacy `agent` section or a nonempty `agents` map, rejecting simultaneous sections. With legacy settings or no section, the sole ID SHALL be `default`. The independent positive duration `refresh.agent_healthcheck_interval` SHALL default to 30s. These durations SHALL accept duration strings and integer seconds.

#### Scenario: Minimal config applies defaults
- **WHEN** the frontend is started with a system config containing only the agent address fields
- **THEN** the frontend listens on `:8081`, polls every 5 seconds, and bounds agent calls at 5 seconds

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

### Requirement: Configured agent endpoint for display
The frontend SHALL use each agent's effective host and port as the displayed agent endpoint. These fields identify the API destination. The frontend SHALL obtain the monitored PostgreSQL source via that API without requiring access to the agent's configuration file.

#### Scenario: Agent on a different machine
- **WHEN** `webui.yaml` selects a remote agent endpoint
- **THEN** the displayed agent endpoint uses that host and port, and source discovery is performed against that endpoint

#### Scenario: Default agent endpoint
- **WHEN** both legacy agent address fields are omitted
- **THEN** the frontend displays `localhost:8080` as the agent endpoint

## ADDED Requirements

### Requirement: Named agent registry

Each named agent SHALL have a unique case-sensitive ID made of ASCII letters, digits, hyphens, underscores and dots excluding empty, dot and double dot. The frontend SHALL require a nonblank host, accept ports 1 through 65535 with 8080 as the omitted value, and apply a positive timeout defaulting to 5s. It SHALL accept optional string fields `description`, `environment`, `group` and `graphs`. The frontend SHALL reject malformed entries, invalid values and unknown fields at startup with the configuration file and offending setting identified. Configuration validation SHALL require no network access.

#### Scenario: Several endpoints
- **WHEN** the operator defines two named hosts and overrides port and timeout for only the second
- **THEN** the first uses port 8080 and a five-second timeout and the second uses its overrides
- **AND** either endpoint can be unavailable when the frontend starts

#### Scenario: Invalid settings
- **WHEN** an entry repeats an ID, has an unsafe path segment, omits its host, uses an invalid port or timeout, or supplies an unknown field
- **THEN** the frontend rejects the configuration before listening

### Requirement: Graph files per agent

The frontend SHALL use the common `--graphs` file for every agent without an override and the specified `graphs` file alone for an agent with an override. It SHALL resolve a relative override from the web configuration directory and preserve absolute paths. It SHALL validate each referenced file using the existing graph rules before serving. Graph names SHALL be unique within each file independently.

#### Scenario: Shared and custom files
- **WHEN** two agents inherit the same file and another selects a relative file containing a graph of the same name with different metrics
- **THEN** each dashboard uses only the definitions from its effective file even when the working directory differs from the configuration directory

#### Scenario: Broken override
- **WHEN** one agent references a missing or invalid graph file
- **THEN** startup fails with the file and affected agent or setting identified
