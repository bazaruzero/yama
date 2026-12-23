## MODIFIED Requirements

### Requirement: Agent configuration file
The system SHALL load an agent configuration file in YAML format containing at minimum: the PostgreSQL connection fields for the monitored database (`host` and `user` are required; `port` defaults to 5432, `database` defaults to `postgres`, `password` is optional and MAY be supplied via the `PG_PASSWORD` environment variable without a local credential, `sslmode` defaults to `prefer`, `max_db_connections` is optional and defaults to 1 and SHALL be an integer of at least 1), the global metric collection interval, the data directory for local storage, and the HTTP listen address for the API. The system SHALL apply documented defaults for every optional field. If `max_db_connections` is explicitly set to a value less than 1 (including 0), the system SHALL exit with a non-zero status and an error naming the field.

The agent SHALL accept an optional `postgres.session_params.application_name` string. At startup it SHALL choose the first nonblank name from this field, the `PGAPPNAME` environment variable and the default `yama monitoring`, in that order. Empty and whitespace-only values SHALL count as absent. The agent SHALL preserve the selected value exactly and SHALL reject a name containing a NUL byte before opening storage or connecting to PostgreSQL.

The optional top-level `sql_dir` SHALL be a nonblank string when present. An omitted `sql_dir` provides no default directory. Resolve a relative path from the agent's working directory. Whenever configured, the path SHALL identify an existing directory that the running agent can open and search. The agent SHALL report an invalid or inaccessible directory before initializing storage, PostgreSQL or collection, including when no enabled metric needs a file. The agent MUST NOT create the directory or require write access.

#### Scenario: Valid minimal config starts the agent
- **WHEN** the agent is started with a config file containing a valid host and user and all optional fields omitted
- **THEN** the agent loads the config, applies defaults, and proceeds to start collection and the API

#### Scenario: Password from environment variable
- **WHEN** the config omits the password field, no local credential files exist and `PG_PASSWORD` is set in the environment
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
- **WHEN** `postgres.session_params.application_name` is `yama production` and `PGAPPNAME` is `service`
- **THEN** the agent selects `yama production`

#### Scenario: Environment supplies the name
- **WHEN** the configuration omits the name or supplies only whitespace and `PGAPPNAME` contains a nonblank name
- **THEN** the agent selects the environment value with its spaces and punctuation intact

#### Scenario: No usable application name
- **WHEN** both the configured name and `PGAPPNAME` are missing or blank
- **THEN** the agent selects `yama monitoring`

#### Scenario: Invalid startup parameter
- **WHEN** `postgres.session_params.application_name` contains a NUL byte
- **THEN** the agent exits with a non-zero status and reports the configuration file, `postgres.session_params.application_name` and the cause before opening storage or connecting to PostgreSQL

## ADDED Requirements

### Requirement: Local PostgreSQL password import
On Linux the agent SHALL automatically import a nonempty inline
`postgres.password`. Validate configuration and enabled SQL before
import. Save, synchronize, reopen and verify the credential before
atomically removing the password entry. Add no field, comment or other
indication of credential storage to the YAML. Preserve unrelated settings
and comments. Complete migration before the first login independently of
database availability. Never create a plaintext backup. Never persist a
value from an environment variable or driver default.

#### Scenario: First start and rotation
- **WHEN** an operator supplies a nonempty password on a new or existing installation
- **THEN** the agent removes that entry after verifying the saved password even if PostgreSQL is offline
- **AND** the ordinary single-line block mapping loses only that line, with all unrelated text intact
- **AND** on restart the local value wins over the environment without another rewrite

#### Scenario: Read-only or unsafe import
- **WHEN** the agent cannot safely modify the given file and directory, the YAML is ambiguous, a concurrent edit is detected or credential verification fails
- **THEN** it exits 78 without login, preserving the input until the final atomic replacement

#### Scenario: Incomplete or incompatible local credential
- **WHEN** at least one credential file exists on Linux and the password is absent or empty
- **THEN** incomplete, unsafe or unreadable local data or an identity mismatch stops startup with 78 before login without fallback or automatic key regeneration
- **AND** a new explicit password permits recovery on safe paths

#### Scenario: Legacy authentication
- **WHEN** no credential files remain and no nonempty Linux inline password is set
- **THEN** legacy inline authentication outside Linux, environment, driver and passwordless behavior continue without writing credentials or YAML
