## MODIFIED Requirements

### Requirement: Agent configuration file
The system SHALL load an agent configuration file in YAML format containing at minimum: the PostgreSQL connection fields for the monitored database (`host` and `user` are required; `port` defaults to 5432, `database` defaults to `postgres`, `password` is optional and MAY be supplied via the `PG_PASSWORD` environment variable, `sslmode` defaults to `prefer`, `max_db_connections` is optional and defaults to 1 and SHALL be an integer of at least 1), the global metric collection interval, the data directory for local storage, and the HTTP listen address for the API. The system SHALL apply documented defaults for every optional field. If `max_db_connections` is explicitly set to a value less than 1 (including 0), the system SHALL exit with a non-zero status and an error naming the field.

The agent SHALL accept an optional `postgres.application_name` string. At startup it SHALL choose the first nonblank name from this field, the `PGAPPNAME` environment variable and the default `yama monitoring`, in that order. Empty and whitespace-only values SHALL count as absent. The agent SHALL preserve the selected value exactly and SHALL reject a name containing a NUL byte before opening storage or connecting to PostgreSQL.

The optional top-level `sql_dir` SHALL be a nonblank string when present. An omitted `sql_dir` provides no default directory. Resolve a relative path from the agent's working directory. Whenever configured, the path SHALL identify an existing directory that the running agent can open and search. The agent SHALL report an invalid or inaccessible directory before initializing storage, PostgreSQL or collection, including when no enabled metric needs a file. The agent MUST NOT create the directory or require write access.

#### Scenario: Valid minimal config starts the agent
- **WHEN** the agent is started with a config file containing a valid host and user and all optional fields omitted
- **THEN** the agent loads the config, applies defaults, and proceeds to start collection and the API

#### Scenario: Password from environment variable
- **WHEN** the config omits the password field and `PG_PASSWORD` is set in the environment
- **THEN** the agent uses the environment variable's value as the PostgreSQL password

#### Scenario: Missing host
- **WHEN** the agent is started with a config file that lacks the PostgreSQL host field
- **THEN** the agent exits with a non-zero status and an error message naming the missing field

#### Scenario: Missing user
- **WHEN** the agent is started with a config file that lacks the PostgreSQL user field
- **THEN** the agent exits with a non-zero status and an error message naming the missing field

#### Scenario: Malformed YAML
- **WHEN** the agent config file is not valid YAML
- **THEN** the agent exits with a non-zero status and an error message identifying the file and parse problem

#### Scenario: Default max_db_connections
- **WHEN** the agent config omits `postgres.max_db_connections`
- **THEN** the agent limits itself to at most 1 concurrent PostgreSQL connection

#### Scenario: Invalid max_db_connections
- **WHEN** the agent config sets `postgres.max_db_connections` to 0 or a negative number
- **THEN** the agent exits with a non-zero status and an error message naming `postgres.max_db_connections` and the minimum value of 1

#### Scenario: SQL directory resolves from the working directory
- **WHEN** the agent's working directory contains a searchable `sql` directory and a configuration file in another directory sets `sql_dir: ./sql`
- **THEN** the agent uses the `sql` directory in its working directory

#### Scenario: Invalid directory fails even with no file queries
- **WHEN** `sql_dir` is explicitly null or blank, points to a nonexistent path or to a file, or cannot be opened and searched by the agent
- **THEN** the agent exits with non-zero status and an error naming the agent configuration, `sql_dir` and the cause

#### Scenario: File overrides the environment
- **WHEN** `postgres.application_name` is `yama production` and `PGAPPNAME` is `service`
- **THEN** the agent selects `yama production`

#### Scenario: Environment supplies the name
- **WHEN** the configuration omits the name or supplies only whitespace and `PGAPPNAME` contains a nonblank name
- **THEN** the agent selects the environment value with its spaces and punctuation intact

#### Scenario: No usable application name
- **WHEN** both the configured name and `PGAPPNAME` are missing or blank
- **THEN** the agent selects `yama monitoring`

#### Scenario: Invalid startup parameter
- **WHEN** `postgres.application_name` contains a NUL byte
- **THEN** the agent exits with a non-zero status and reports the configuration file, `postgres.application_name` and the cause before opening storage or connecting to PostgreSQL
