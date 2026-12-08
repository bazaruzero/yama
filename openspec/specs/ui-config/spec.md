## Purpose

Defines how the frontend loads and validates its two YAML configuration files (system config and graphs config) so that misconfiguration fails fast at startup with a clear error instead of causing runtime surprises.

## Requirements

### Requirement: Frontend system configuration file
The system SHALL load a frontend system configuration file in YAML format containing: the agent backend address (`agent.host` defaults to `localhost`, `agent.port` defaults to `8080`), the HTTP timeout for calls to the agent (`agent.timeout`, a positive duration defaulting to `5s`), the dashboard listen address (`ui.listen`, defaulting to `:8081`), and the polling interval for automatic refresh (`refresh.interval`, a positive duration defaulting to `10s`). The system SHALL apply documented defaults for every optional field. Any duration field set to zero or a negative value, and any field that cannot be parsed, SHALL cause exit with a non-zero status and an error naming the file and field. Unknown fields SHALL be rejected.

#### Scenario: Minimal config applies defaults
- **WHEN** the frontend is started with a system config containing only the agent address fields
- **THEN** the frontend listens on `:8081`, polls every 10 seconds, and bounds agent calls at 5 seconds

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

### Requirement: Graphs configuration file
The system SHALL load a separate graphs YAML file defining dashboard panels. Each graph SHALL declare a unique nonempty display `name` and MAY declare a `description` (default empty). A graph SHALL use either `metric` or `family`. The `metric` field accepts one series name or a non-empty list of distinct nonempty series names, mixing scalar series and multi children as needed. A family graph SHALL declare one nonempty dynamic family name. Either graph form MAY set the Boolean field `column_chart`, which defaults to `false`. The earlier family `chart` setting SHALL be accepted for compatibility with preview configurations. When `column_chart` is omitted, `chart: stacked_bar` selects columns and `chart: stacked_area` selects areas. An explicit `column_chart` value takes precedence over a valid preview setting. The system SHALL reject malformed references, mixed definitions, invalid Boolean values, duplicate graph names, and unknown fields at startup with an error naming the file and offending graph or field.

The frontend SHALL validate local graph definitions without validating metric names or family names against the agent at startup.

#### Scenario: Graph with all fields
- **WHEN** the graphs config defines a graph with name, metric, and description
- **THEN** the dashboard renders one panel titled with that name, showing that metric with the description beneath

#### Scenario: Duplicate graph names rejected
- **WHEN** two graph definitions share the same name
- **THEN** the frontend exits with a non-zero status and an error naming the duplicate

#### Scenario: Missing metric rejected
- **WHEN** a graph definition omits both the metric and family references
- **THEN** the frontend exits with a non-zero status and an error naming the graph and the missing field

#### Scenario: Unknown graph field rejected
- **WHEN** a graph definition contains a field outside the supported graph configuration fields
- **THEN** the frontend exits with a non-zero status and a parse error identifying the unknown field

#### Scenario: Empty graphs list accepted
- **WHEN** the graphs config defines an empty list of graphs
- **THEN** the frontend starts and serves a dashboard with no panels

#### Scenario: Metric list accepted
- **WHEN** a graph definition sets `metric` to a list of two or more series names
- **THEN** the frontend starts and the graph is registered with those series, rendered as one panel

#### Scenario: Metric list with one entry accepted
- **WHEN** a graph definition sets `metric` to a list containing exactly one series name
- **THEN** the frontend starts and the graph behaves identically to the scalar form for that series

#### Scenario: Empty metric list rejected
- **WHEN** a graph definition sets `metric` to an empty list
- **THEN** the frontend exits with a non-zero status and an error naming the graph and the empty metric field

#### Scenario: Duplicate metric names in one graph rejected
- **WHEN** a graph definition's `metric` list contains the same series name twice
- **THEN** the frontend exits with a non-zero status and an error naming the graph and the duplicate series name

#### Scenario: Non-scalar non-list metric rejected
- **WHEN** a graph definition sets `metric` to a YAML mapping
- **THEN** the frontend exits with a non-zero status and an error naming the graph and the invalid metric field

#### Scenario: Mixed series in one graph accepted
- **WHEN** a graph definition's `metric` list mixes a multi-metric sub-series name with an unrelated plain metric name
- **THEN** the frontend starts and the graph is registered with all listed series

#### Scenario: Dynamic family graph accepted
- **WHEN** a graph names one `family` and omits both display settings
- **THEN** the frontend registers a stacked area panel without requiring category declarations or an agent startup request

#### Scenario: Columns are selected per graph
- **WHEN** one graph sets `column_chart: true` and another sets `column_chart: false` or omits the setting
- **THEN** the frontend uses columns for the first graph and the standard display for the other graph

#### Scenario: Preview graph setting compatibility
- **WHEN** a family graph sets `chart: stacked_bar` and also sets `column_chart: false`
- **THEN** the frontend uses stacked areas

#### Scenario: Malformed column chart option rejected
- **WHEN** a graph supplies `column_chart` as a string, number, collection, or explicit null
- **THEN** the frontend reports the invalid graph and field before serving

#### Scenario: Conflicting graph forms rejected
- **WHEN** a graph mixes `metric` and `family` or supplies an unsupported or inapplicable chart mode
- **THEN** the frontend reports the invalid graph and configuration field before serving

### Requirement: Configured agent endpoint for display
The frontend SHALL use its effective `agent.host` and `agent.port` as the displayed agent endpoint. These fields identify the API destination. The frontend SHALL obtain the monitored PostgreSQL source via that API without requiring access to the agent's configuration file.

#### Scenario: Agent on a different machine
- **WHEN** `webui.yaml` selects a remote agent endpoint
- **THEN** the displayed agent endpoint uses that host and port, and source discovery is performed against that endpoint

#### Scenario: Default agent endpoint
- **WHEN** both agent address fields are omitted
- **THEN** the frontend displays `localhost:8080` as the agent endpoint
