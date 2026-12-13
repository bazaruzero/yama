## MODIFIED Requirements

### Requirement: PostgreSQL connectivity
The system SHALL connect to the monitored PostgreSQL instance using the connection fields (host, port, database, user, password, sslmode) from the agent config at startup, and SHALL verify connectivity before starting collection. The agent SHALL send its effective `application_name` when establishing every PostgreSQL session, including additional and replacement connections. Changing the name alone SHALL preserve source identity, connection limits and collection behavior.

#### Scenario: Successful connection
- **WHEN** the agent starts with a reachable PostgreSQL and valid credentials
- **THEN** the agent establishes the connection and begins scheduled collection

#### Scenario: Unreachable database
- **WHEN** PostgreSQL is unreachable or credentials are invalid at startup
- **THEN** the agent exits with a non-zero status and an error describing the connection failure

#### Scenario: All agent connections are identifiable
- **WHEN** two concurrent collections use separate sessions with the effective name `yama production`
- **THEN** both sessions show `yama production` in `pg_stat_activity.application_name` while collecting

#### Scenario: New connection after a disconnect
- **WHEN** the agent opens a replacement connection after losing a session
- **THEN** the replacement uses the same application name from connection startup

#### Scenario: Rename the agent on the same database
- **WHEN** the agent restarts with only its application name changed
- **THEN** new sessions use the new name and the same source history remains available
