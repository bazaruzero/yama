## ADDED Requirements

### Requirement: Configured agent endpoint for display
The frontend SHALL use its effective `agent.host` and `agent.port` as the displayed agent endpoint. These fields identify the API destination. The frontend SHALL obtain the monitored PostgreSQL source via that API without requiring access to the agent's configuration file.

#### Scenario: Agent on a different machine
- **WHEN** `webui.yaml` selects a remote agent endpoint
- **THEN** the displayed agent endpoint uses that host and port, and source discovery is performed against that endpoint

#### Scenario: Default agent endpoint
- **WHEN** both agent address fields are omitted
- **THEN** the frontend displays `localhost:8080` as the agent endpoint
