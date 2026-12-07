## ADDED Requirements

### Requirement: Configured PostgreSQL source identity
The agent SHALL derive a stable source ID from the effective `postgres.host`, `postgres.port`, and `postgres.database` values used for collection. Host and database strings SHALL retain their exact identity. Both the descriptor and its ID SHALL remain fixed for the running agent. Configuration defaults SHALL be applied before deriving the ID. Credentials and other runtime configuration SHALL be excluded from the identity.

#### Scenario: Equivalent defaulted configuration
- **WHEN** one agent config omits the port and database and another explicitly specifies defaults `5432` and `postgres` with the same host
- **THEN** the two configurations yield the same descriptor and source ID

#### Scenario: Meaningful source difference
- **WHEN** either effective host text, port, or database name differs, including two aliases for the same IP address
- **THEN** the agents have different source IDs

#### Scenario: Restart and credential change
- **WHEN** the agent restarts with the same source tuple and different credentials, API port, or collection settings
- **THEN** it retains its source ID
