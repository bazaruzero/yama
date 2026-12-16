## MODIFIED Requirements

### Requirement: Log destination isolation at startup

Before setting up file logging, the agent SHALL check that a configured
sql_dir already exists as a directory. It SHALL reject a generated log path that
identifies an agent or metrics configuration file or an enabled query's
SQL file. It SHALL NOT create a missing SQL input as a log, a support
file or a directory. These failures SHALL report the relevant field
and build identity on stderr and stop startup before creating the log
or opening storage. When the configured SQL directory or metric definitions
fail validation before log setup, the agent SHALL exit with status 78.
Failure to open a safe log destination SHALL result in status 1.

#### Scenario: Overlapping log and SQL directories

- **WHEN** sql_dir is missing and log.dir is inside it
- **THEN** the agent exits with status 78 and leaves the directory absent, even when every query is inline

#### Scenario: A missing query on the path to the log directory

- **WHEN** the enabled query file `sample.sql` resolves to a missing path that log.dir would create as a directory, even through a symbolic link
- **THEN** startup fails before creating the query path, including when its parent is missing
- **AND** the same protection applies when a missing directory followed by `..` precedes the query directory in log.dir

#### Scenario: Different case on a shared volume

- **WHEN** a generated log and a missing enabled query differ only by letter case on a case-insensitive volume
- **THEN** the agent exits before creating the input, even if the host operating system normally distinguishes case

#### Scenario: An input file selected as output

- **WHEN** file or both output selects the agent or metrics YAML, directly or through a link
- **THEN** the agent exits with status 1 and leaves both inputs intact

#### Scenario: A query file selected as output

- **WHEN** the generated log identifies an enabled metric's query.file directly or through a hard or symbolic link
- **THEN** the agent reports logging_failed on stderr and exits with status 1 before writing a record, starting archive work or opening storage
- **AND** an existing query stays byte-for-byte intact and a missing query stays absent

#### Scenario: Incomplete list of SQL inputs

- **WHEN** sql_dir is configured, output includes a file and the metrics definitions cannot be read, parsed or validated at load time
- **THEN** the agent reports one startup_failed configuration error on stderr with the metrics path and build identity and exits with status 78
- **AND** it leaves the log, companion files, query files and storage untouched

## ADDED Requirements

### Requirement: PostgreSQL connection and retry settings

The agent SHALL accept optional `postgres.connect_timeout` (5s) and
`postgres.reconnect` with optional `initial_delay` (2s), `max_delay`
(30s) and boolean `jitter` (true). Durations SHALL accept positive
duration strings or positive integer seconds. The maximum SHALL be at
least the initial delay. Connection timing MAY exceed a metric interval.
Invalid values or unknown keys SHALL fail startup with the file and
offending field and no credential disclosure.

#### Scenario: Existing configuration

- **WHEN** an agent configuration omits all new options
- **THEN** each attempt has a five-second limit and delays grow from two to thirty seconds with jitter

#### Scenario: Explicit timing

- **WHEN** connect_timeout is 5, initial_delay is 250ms, max_delay is 2s and jitter is false
- **THEN** the settings are accepted even with a one-second metric interval and delays have no random variation

#### Scenario: Invalid timing

- **WHEN** a duration is non-positive, malformed or overflowing, the maximum is below the initial delay or jitter is not a boolean
- **THEN** configuration fails with the file and field before any connection
