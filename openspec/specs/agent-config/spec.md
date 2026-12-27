## Purpose

Defines how the agent loads and validates its two YAML configuration files (agent config and metrics config) so that misconfiguration fails fast at startup with a clear error instead of causing runtime surprises.

## Requirements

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

### Requirement: Metrics configuration file
The system SHALL load a separate metrics YAML file. Each definition SHALL include a unique name, exactly one of `query` or `pg_version`, and a type of `counter`, `gauge`, `text`, `multi`, `dynamic`, or `group`. A definition MAY set `enabled` (default enabled), a database, a list of required extensions, a per-metric collection interval, and a per-metric query timeout as a duration string or integer seconds. Every standalone metric and every group output MAY set `changes_only` to a YAML boolean (default false). All definitions, even disabled ones, SHALL reject explicit null or non-boolean values with a startup error naming the file, metric and field. Unknown fields SHALL be rejected.

A `query` SHALL be either an inline SQL string or a mapping with exactly one `file` key and a nonblank string value. A string SHALL always be treated as inline SQL, including block scalars and strings ending in `.sql`. A file reference SHALL name a single entry ending in `.sql` inside the configured directory. Absolute paths, volume-qualified names, path separators, colons and parent traversal SHALL be rejected on all platforms. The structure and filename SHALL be validated for all metrics, including those with `enabled: false`.

A `multi` definition SHALL declare a non-empty `columns` map from column name to `counter` or `gauge`. Other types SHALL reject `columns` mappings. A `text` definition SHALL reject any `columns` field, including null. Existing `gauge` and `counter` definitions continue to treat null `columns` as omitted. A standalone `dynamic` definition SHALL declare one `value_type` of `counter` or `gauge` and distinct nonblank `key_column` and `value_column` aliases. The aliases SHALL match returned names exactly and the base type SHALL apply to every category in that execution. The three dynamic fields SHALL be valid only for `dynamic`.

The system SHALL reject duplicate definition names and collisions between a declared name and a multi child name of the form `<parent>.<column>`.

#### Scenario: Metric with all fields
- **WHEN** the metrics config defines a metric with name, query, type `gauge`, a custom interval, and a custom query timeout
- **THEN** that metric is registered for collection at its custom interval with its custom query timeout

#### Scenario: Unknown metric type rejected
- **WHEN** a metric definition uses a type other than `counter`, `gauge`, `text`, `multi`, `dynamic`, or `group`
- **THEN** the agent exits with a non-zero status and an error naming the offending metric

#### Scenario: Duplicate metric names rejected
- **WHEN** two metric definitions share the same name
- **THEN** the agent exits with a non-zero status and an error naming the duplicate

#### Scenario: Unknown metric field rejected
- **WHEN** a metric definition contains a field outside the supported metric configuration fields
- **THEN** the agent exits with a non-zero status and a parse error identifying the unknown field

#### Scenario: Valid multi metric accepted
- **WHEN** the metrics config defines a metric with type `multi`, a query, and a `columns` map declaring at least one column with type `counter` or `gauge`
- **THEN** the metric is registered for collection with its declared columns

#### Scenario: Multi metric without columns rejected
- **WHEN** a metric with type `multi` omits the `columns` field or declares an empty `columns` map
- **THEN** the agent exits with a non-zero status and an error naming the metric and the missing `columns` field

#### Scenario: Columns on non-multi metric rejected
- **WHEN** a metric with type `counter` or `gauge` declares a `columns` mapping
- **THEN** the agent exits with a non-zero status and an error naming the metric and stating that `columns` is only valid for type `multi`

#### Scenario: Unknown column type rejected
- **WHEN** a multi metric's `columns` map declares a column type other than `counter` or `gauge`
- **THEN** the agent exits with a non-zero status and an error naming the metric and the offending column

#### Scenario: Sub-series name collision rejected
- **WHEN** a multi metric named `db_stats` declares a column `commits` and another metric (of any type) is named `db_stats.commits`
- **THEN** the agent exits with a non-zero status and an error naming the colliding names

#### Scenario: Dynamic family accepted
- **WHEN** a definition declares `type: dynamic`, `value_type: gauge` or `value_type: counter`, and two distinct nonblank result aliases
- **THEN** the agent registers one dynamic family with its declared base type and column mapping

#### Scenario: Invalid dynamic declaration rejected
- **WHEN** a dynamic definition has an omitted or unsupported base type, an omitted or blank column alias, matching aliases, or a `columns` map
- **THEN** the agent exits before starting collection with an error naming the metrics file, family, and offending field

#### Scenario: Dynamic fields on other types rejected
- **WHEN** a scalar or multi definition supplies a field reserved for dynamic metrics
- **THEN** the configuration is rejected with an error naming that field

#### Scenario: Inline and file forms coexist
- **WHEN** one metric uses inline SQL and another uses `query: {file: we.sql}` or the equivalent block mapping
- **THEN** the agent reads `we.sql` for the file form only, including when an inline string has the value `we.sql`

#### Scenario: Invalid file declaration in a disabled definition
- **WHEN** a disabled metric declares a missing `query` without `pg_version`, a null `query`, an empty mapping, a duplicate or unknown key, a non-string file value or an invalid filename
- **THEN** the agent exits with non-zero status and an error identifying the metrics configuration and the offending query field

#### Scenario: Text with optional change filtering
- **WHEN** a text metric uses inline SQL or a SQL file and sets `changes_only: true`
- **THEN** startup accepts the scalar definition and enables filtering

#### Scenario: Invalid flag on a disabled definition
- **WHEN** a disabled metric sets `changes_only` to null, a string, a number or a collection
- **THEN** startup fails with the file, metric and field identified

#### Scenario: Text cannot be a numeric subtype
- **WHEN** a multi column or dynamic value type is declared as text
- **THEN** the agent rejects the definition at startup

#### Scenario: Default configuration
- **WHEN** a definition omits the option or explicitly sets it to false
- **THEN** the agent retains every successful sample

### Requirement: Per-metric interval override
The effective collection interval of a metric SHALL be its own configured interval when present, and the global collection interval from the agent config otherwise.

#### Scenario: Metric without explicit interval
- **WHEN** a metric definition omits the interval field and the global interval is 10 seconds
- **THEN** the metric is scheduled for collection every 10 seconds

#### Scenario: Metric with explicit interval
- **WHEN** a metric definition sets an interval of 30 seconds and the global interval is 10 seconds
- **THEN** the metric is scheduled for collection every 30 seconds

### Requirement: Per-metric query timeout override
The effective query timeout of a metric SHALL be its own configured `query_timeout` when present (a positive duration), and the global `collector.query_timeout` from the agent config otherwise. A metric that omits `query_timeout` SHALL behave exactly as before this override existed.

#### Scenario: Metric without explicit query timeout
- **WHEN** a metric definition omits `query_timeout` and the global `collector.query_timeout` is 3 seconds
- **THEN** the metric's query executions are bounded by 3 seconds

#### Scenario: Metric with longer explicit query timeout
- **WHEN** a metric definition sets `query_timeout: 30s` and the global `collector.query_timeout` is 3 seconds
- **THEN** the metric's query executions are bounded by 30 seconds

#### Scenario: Metric with shorter explicit query timeout
- **WHEN** a metric definition sets `query_timeout: 500ms` and the global `collector.query_timeout` is 3 seconds
- **THEN** the metric's query executions are bounded by 500 milliseconds

### Requirement: Effective query timeout must not exceed effective interval
At config load, after both configuration files are parsed and defaults applied, the system SHALL exit with a non-zero status and a clear, actionable error whenever an effective query timeout strictly exceeds its corresponding effective collection interval. This SHALL be enforced for the global pair (`collector.query_timeout` vs `collector.interval`) and for every metric (its effective query timeout vs its effective interval, combining per-metric overrides with global values). The error SHALL identify the offending metric (when the violation is metric-specific) and both conflicting values with their sources (metric override or global setting). Equality — an effective query timeout exactly equal to the effective interval — SHALL be accepted.

#### Scenario: Explicit per-metric violation rejected
- **WHEN** a metric sets `query_timeout: 15s` with effective interval 10 seconds (from its own or the global interval)
- **THEN** the agent exits with a non-zero status and an error naming the metric and both conflicting values

#### Scenario: Global timeout with custom metric interval rejected
- **WHEN** the global `collector.query_timeout` is 5 seconds and a metric overrides only its `interval` to 2 seconds
- **THEN** the agent exits with a non-zero status and an error naming the metric, the effective timeout, and the effective interval

#### Scenario: Global pair violation rejected
- **WHEN** the agent config sets `collector.query_timeout: 15s` and `collector.interval: 10s`
- **THEN** the agent exits with a non-zero status and an error naming both global settings and their values

#### Scenario: Timeout equal to interval accepted
- **WHEN** a metric's effective query timeout equals its effective interval (from overrides, globals, or both)
- **THEN** the configuration loads and the agent starts

#### Scenario: Default configuration accepted
- **WHEN** both duration fields are omitted (defaults: query timeout 3s, interval 10s)
- **THEN** the configuration loads and the agent starts, with all metrics bounded by the 3-second global timeout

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

### Requirement: External SQL query files at startup
For each enabled metric that uses `query.file`, the agent SHALL require `sql_dir` and a readable regular file under that directory. A symbolic link is permitted when all resolution steps stay within the directory and the target is a regular file, including in a subdirectory. Paths leaving the directory, broken or cyclic links, directories and special files SHALL fail. The running agent SHALL need read access to the file. The agent MUST NOT inspect or open a file referenced exclusively by disabled metrics, require the directory to be configured for such a reference, or inspect unrelated entries.

Each required file SHALL be valid UTF-8 and no larger than 1,048,576 bytes, counting all bytes including any initial BOM and line endings. The agent SHALL accept LF and CRLF, strip one leading UTF-8 BOM, and reject an empty or whitespace-only result. Files over the limit SHALL fail without truncation.

After validating both configurations, including effective timeouts, the agent SHALL read each distinct required filename once at startup and keep the query text in memory until restart. This process SHALL complete before storage or PostgreSQL is opened. The same SQL execution, scheduling, result validation and history rules SHALL apply to each metric regardless of query source. File contents SHALL be submitted under the existing single metric query contract. SQL errors and result mismatches SHALL follow the existing collection error policy.

File-loading failures SHALL exit with non-zero status and report the metrics configuration path, metric name, `query.file`, the relevant file path and the cause. At INFO or DEBUG, successful validation with configured `sql_dir` SHALL emit one structured INFO summary with the directory, count of distinct filenames read and count of enabled metrics using files. Setting the environment variable `YAMA_LOG_LEVEL=debug` SHALL enable DEBUG records including each enabled referencing metric name, filename and original byte size. The default log level SHALL remain INFO. Loading diagnostics SHALL omit SQL contents. Inline-only startup without `sql_dir` SHALL emit no file-loading diagnostics.

#### Scenario: Disabled file dependency is optional
- **WHEN** a well-formed `query.file` is referenced only by a disabled metric and the file or `sql_dir` is absent
- **THEN** the agent starts collection for other metrics without resolving or opening that file, provided the global configuration is valid

#### Scenario: Enabling a metric makes its file required
- **WHEN** a metric references a file and is enabled, including by omission of `enabled`, and `sql_dir` is omitted or the file is absent or unreadable
- **THEN** startup fails before opening storage or connecting to PostgreSQL, with the failing reference and cause in the error

#### Scenario: Only links confined to the directory are accepted
- **WHEN** `we.sql` links to a readable regular file in `sql_dir` or a subdirectory
- **THEN** the agent loads its SQL, while a chain escaping the directory, broken or cyclic link or non-regular target fails for an enabled reference

#### Scenario: File at the size limit is accepted
- **WHEN** a file is exactly 1,048,576 bytes of valid UTF-8 with SQL, including an optional BOM and either standard line ending
- **THEN** the agent accepts it and strips the BOM before collection

#### Scenario: Invalid payload fails startup
- **WHEN** a file is larger than 1,048,576 bytes, is invalid UTF-8, or is empty or whitespace-only after BOM removal
- **THEN** the agent fails before collection and reports the file error

#### Scenario: Shared file becomes independent metric queries
- **WHEN** two enabled metrics use one filename with different intervals at INFO
- **THEN** the agent reads it once at startup and both metrics execute independently with their own schedule and timeout
- **AND** the INFO summary reports one file and two metrics

#### Scenario: Operator enables file detail logs
- **WHEN** the agent starts with `YAMA_LOG_LEVEL=debug` and two enabled metrics share a file
- **THEN** DEBUG records identify both references and the file size without emitting SQL text

#### Scenario: SQL file edits take effect across restart
- **WHEN** a file is changed or removed while the agent runs
- **THEN** scheduled runs use the already-loaded query, and the next startup loads the current file or reports that it is missing

#### Scenario: File query errors belong to collection
- **WHEN** a required file is readable and valid as a file but has invalid SQL or returns the wrong result shape
- **THEN** the agent starts, logs the affected collection error and keeps scheduling other collections

### Requirement: Strict optional identity and logging settings

The agent SHALL accept optional agent.name and log sections at startup.
An absent or blank name SHALL use the local hostname and PostgreSQL port.
The name SHALL leave application_name and the history source unchanged.
The level SHALL resolve from nonempty YAMA_LOG_LEVEL, log.level, then info.
Valid levels are error, info and debug. Output defaults to stderr and accepts
stderr, file or both. Format defaults to text and accepts text or json.
File and both SHALL require a nonblank log.dir. The example SHALL explicitly
choose file with ./logs. log.include_sql defaults to false.
log.slow_query_threshold_pct SHALL be an integer from 0 to 100, default 80.

#### Scenario: Existing installation

- **WHEN** both sections are omitted
- **THEN** the agent needs no log directory and uses text on stderr at info by default

#### Scenario: Override

- **WHEN** log.level is error and YAMA_LOG_LEVEL is debug
- **THEN** debug is effective until the agent restarts with different settings

### Requirement: Agent log filename template

The optional log.file_mask SHALL default to `yama-{agent.name}-{date}-{seq}.log`.
Each of the three placeholders SHALL occur exactly once. The rendered
value SHALL be a single visible, portable filename. Unsafe paths, invalid
placeholders, ambiguous sequences, reserved gzip suffixes and the obsolete
log.file key SHALL fail startup with a field-specific error. A blank
agent.name SHALL yield a filename based on the local hostname and PostgreSQL
port separated by a hyphen. The instance field SHALL retain its original value.

#### Scenario: Shared settings

- **WHEN** sandbox and agent-uat use the same log.dir with file output and no mask on 2026-12-15 UTC
- **THEN** their first files are yama-sandbox-2026-12-15-1.log and yama-agent-uat-2026-12-15-1.log

#### Scenario: Custom ordering

- **WHEN** log.file_mask is `{date}_{agent.name}_{seq}.log` and the instance name is primary
- **THEN** the third file on 2026-12-15 UTC is 2026-12-15_primary_3.log

#### Scenario: Invalid mask or identity

- **WHEN** the mask omits a placeholder, repeats one, contains a directory separator or expands an unsafe agent name
- **THEN** the agent rejects it before opening the destination or storage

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

### Requirement: Reporting and rotation settings

log.stats.enabled and log.rotation.enabled SHALL default to true.
stats.report_interval defaults to 1m. Rotation defaults are interval 24h,
max_size 100MB, retention 7d, max_total_size 1GB and compress true.
Time settings SHALL accept positive duration strings or integer seconds.
Retention SHALL also support whole days of 24h. Size settings SHALL
support positive whole decimal byte amounts with B, KB, MB or GB.
Unknown keys, invalid types, overflow, invalid ranges and empty required
values SHALL fail startup with the file and field or environment name.

#### Scenario: Disable independently

- **WHEN** stats.enabled, rotation.enabled and rotation.compress are false and slow_query_threshold_pct is zero
- **THEN** all four explicit choices survive loading

#### Scenario: Invalid rotation

- **WHEN** log.rotation.interval is zero or the retention or byte limit overflows
- **THEN** startup fails before opening storage or a PostgreSQL connection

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

### Requirement: PostgreSQL session parameter mapping

The agent SHALL accept an optional `postgres.session_params` mapping of
case-insensitively unique PostgreSQL parameter names to string, boolean
or numeric scalars, preserving their text. Names SHALL consist of nonempty
identifier parts separated by dots. Each part SHALL start with an ASCII
letter or underscore and continue with ASCII letters, digits or underscores.
The application name SHALL use the
existing string and blank fallback rules. All other absent settings
SHALL inherit their normal session values. A malformed mapping, NUL,
duplicate name, invalid name, null, collection value or legacy
`postgres.application_name` SHALL fail before storage or login with
exit 78, the file and safe field, excluding values.

#### Scenario: Migrate a legacy file
- **WHEN** the old application_name appears directly under postgres, even alongside session_params
- **THEN** startup fails identifying the removed setting

#### Scenario: Session overrides
- **WHEN** the mapping contains `max_parallel_workers_per_gather: 0`, `default_transaction_read_only: on`, `work_mem: 16MB` and `random_page_cost: 1.2`
- **THEN** all four values reach session initialization intact

#### Scenario: Inherited settings
- **WHEN** the mapping is empty, absent or sets only application_name
- **THEN** neither parallelism nor transaction access mode is overridden

#### Scenario: Malformed session settings
- **WHEN** the mapping is null, contains a sequence value or repeats a key with different case
- **THEN** the agent rejects the file before contacting PostgreSQL without exposing the value

### Requirement: Agent API listen default

The agent SHALL use `:19260` when `api.listen` is omitted or an empty
string. It SHALL honor explicit valid listen addresses, including ports
outside 19260–19269. It SHALL bind only the selected address and fail
startup if it cannot bind.

#### Scenario: Minimal configuration
- **WHEN** an operator omits the API address and PostgreSQL port
- **THEN** the agent uses `:19260` for the API and 5432 for PostgreSQL

#### Scenario: Explicit previous port
- **WHEN** the operator sets `api.listen` to `127.0.0.1:8080`
- **THEN** the API uses only that loopback address and port

#### Scenario: Conflicting listener
- **WHEN** the selected API port is already in use on the selected address
- **THEN** startup fails without trying a neighboring port

### Requirement: Group output declarations
A top-level `group` SHALL have exactly one of `query` and `pg_version`, optionally database, extensions, role, enabled, interval and query_timeout, and a nonempty `outputs` sequence. It SHALL reject changes_only and all fields specific to other types. Only groups SHALL accept outputs. Validate disabled groups and the effective timeout and SQL file policy as for other jobs.

Each output MUST have a nonblank name, a type of gauge, counter, text, multi, dynamic or records and MAY set changes_only. Only multi outputs MUST declare a nonempty map of columns to gauge or counter. Only dynamic outputs MUST declare value_type of gauge or counter. A dynamic group output MAY set `status_metric` to a nonblank name of a distinct, uniquely assigned sibling text output. A dynamic group output MAY pair `member_limit` and `omitted_metric` to declare a bounded selection. A records output MUST include fields and record_key. Reject any other field including query, enabled, timing, key_column, value_column or outputs, explicit nulls, invalid shapes and duplicate keys. Group names, output names, standalone names and all multi child names MUST share one collision-free namespace. Startup errors SHALL identify the metrics file and offending definition and field or collision.

#### Scenario: Shared query
- **WHEN** a group references one SQL file and declares a gauge, a multi and a dynamic output
- **THEN** the agent resolves the query once for the enabled group and registers a single scheduled job

#### Scenario: Invalid child of a disabled group
- **WHEN** a disabled group contains an output with a private interval, a nested group or a null changes_only
- **THEN** startup fails before opening the database with the configuration error

#### Scenario: Ambiguous registration
- **WHEN** an output multi child shares a name with a metric or another output even in a different group
- **THEN** startup rejects either declaration order

#### Scenario: Group name exposes inline SQL
- **WHEN** a YAML alias reuses anchored inline SQL as the group name
- **THEN** startup SHALL reject the group without printing the SQL as an identifier

### Requirement: Self-monitoring settings

Strict agent YAML SHALL accept an optional self_monitoring mapping.
Defaults are enabled true, interval 5s and cgroup_io auto. Accept durations
and integer seconds. Require interval of at least 1s and auto, enabled or
disabled for cgroup_io. The only history retention settings SHALL be in
housekeeping.

#### Scenario: Upgrade
- **WHEN** the agent encounters self_monitoring.retention or self_monitoring.retention_check_interval
- **THEN** startup names the file and old field and directs the operator to housekeeping.retention or housekeeping.check_interval respectively

#### Scenario: Invalid setting
- **WHEN** an unknown key, invalid mode, overflow or subsecond sampling period is supplied
- **THEN** startup fails before opening storage with the file and offending field identified

#### Scenario: Optional storage breakdown
- **WHEN** self_monitoring.storage_by_source is omitted or an empty mapping
- **THEN** enabled defaults to true and the parent switch still takes precedence
- **AND** checkpoint_interval defaults to 60s and works independently of both switches

#### Scenario: Strict checkpoint timing
- **WHEN** the nested mapping contains a duplicate or unknown field, an invalid boolean enabled or a checkpoint_interval below 10s, null or outside the supported duration range
- **THEN** reject it even when disabled and name the file and full field
- **AND** accept duration strings and integer seconds from 10 seconds inclusive

### Requirement: Global housekeeping settings

Strict agent YAML SHALL accept an optional `housekeeping` mapping. Defaults
are `enabled: true`, `retention: 30d`, `retention_max_size: 1GB` and
`check_interval: 5m`. Accept a boolean switch, positive duration strings
or integer seconds for both times, whole 24-hour days for retention, and
positive whole sizes with decimal B, KB, MB or GB suffixes. Integer zero
SHALL disable the corresponding retention limit. Validate every field
even when disabled. Keep log retention independent.

#### Scenario: Omitted or empty policy
- **WHEN** the agent loads a configuration without housekeeping or with an empty mapping
- **THEN** it enables both limits for all history with 30 days, 1,000,000,000 allocated bytes and a five-minute interval

#### Scenario: Independent limits
- **WHEN** retention is 0 and retention_max_size is 2GB, or retention is 7d and retention_max_size is 0
- **THEN** only the size or only the age limit applies respectively
- **AND** disabling the switch or setting both limits to 0 suspends both

#### Scenario: Invalid policy
- **WHEN** a field is unknown, duplicated, null, negative, of the wrong type or out of range, a size has a fractional or invalid unit, or check_interval is zero
- **THEN** startup rejects the configuration before storage or PostgreSQL, naming the file and offending field even with enabled false

### Requirement: Agent storage directory identity

The agent SHALL treat `storage.data_dir` as a writable parent, defaulting
to `./data` relative to the working directory. Its child SHALL be
`yama-{agent.name}` using a portable single component. A missing or blank
name SHALL use the local hostname, a hyphen and the effective PostgreSQL
port. Directory identity SHALL be independent of logging mode, mask,
database name and API listener.

#### Scenario: Shared parent
- **WHEN** sandbox and agent-uat use the same parent
- **THEN** they use yama-sandbox and yama-agent-uat respectively
- **AND** restarting with the same identity reuses the same child

#### Scenario: Default identity
- **WHEN** the name is blank on host db01 using port 5432 with stderr logging
- **THEN** the agent uses yama-db01-5432 inside the configured parent

#### Scenario: Unsafe storage identity
- **WHEN** the name could traverse a directory, form an unsafe or overlong component or the managed path conflicts with a configuration file, enabled SQL file or generated log
- **THEN** startup identifies the conflicting setting before creating or changing the affected paths

### Requirement: OS metric group settings

The agent SHALL accept an optional top-level `os_metrics` mapping. The
`host_info`, `cpu`, `memory`, `network` and `io` switches SHALL be strict
booleans defaulting to false. The optional `interval` SHALL take a
duration or integer seconds of at least one second. Performance groups
SHALL inherit the resolved `collector.interval` when it is absent. Host
information SHALL keep its one-minute schedule. Validate the schema on
every platform before opening storage or contacting PostgreSQL.

#### Scenario: Older installation or empty mapping
- **WHEN** the mapping is absent, empty or all switches are false
- **THEN** OS collection stays off, regardless of the self-monitoring switch
- **AND** a valid subsecond SQL-only schedule remains usable

#### Scenario: Partial configuration and inheritance
- **WHEN** only memory is enabled with a seven-second collector interval
- **THEN** memory and swap are sampled every seven seconds
- **AND** host information, CPU, network and IO collection remain off

#### Scenario: Independent override
- **WHEN** the collector uses ten seconds and the OS interval is 2 or 2s
- **THEN** enabled performance groups use two seconds independently of query timeouts and self sampling

#### Scenario: Invalid settings
- **WHEN** a section or field is null, unknown, repeated or mistyped, or an explicit interval is invalid, even for disabled groups
- **THEN** startup fails naming the configuration file and offending field

#### Scenario: Inherited period below the minimum
- **WHEN** a performance group would inherit a collector interval below one second
- **THEN** startup fails identifying both settings and the required minimum
- **AND** a valid OS override or enabling only host information avoids this conflict

### Requirement: Explicit device selection

The optional `os_metrics.network_interfaces` and `os_metrics.io_devices`
SHALL accept nonempty lists of unique case-sensitive literal names.
A supplied list replaces automatic exclusions for its group. A list
alone SHALL NOT turn collection on.

#### Scenario: Device is absent at startup
- **WHEN** a valid list includes an interface or block device that is currently absent
- **THEN** startup succeeds and selection applies when the device appears

#### Scenario: Invalid selection
- **WHEN** a list is empty, has duplicate or non-string items, or contains blank, padded, control-bearing or path-like names
- **THEN** startup fails naming the file, list and offending index when applicable

### Requirement: Storage compression selection
The agent SHALL accept the optional YAML string `storage.compression_method`.
It MUST match exactly one of `none`, `snappy`, `zstd-1`, `zstd-3`, `zstd-6`
and `zstd-10`. Omission SHALL select `snappy`. The existing strict storage
mapping rules SHALL still apply.

#### Scenario: Existing configuration
- **WHEN** the storage section or compression field is absent
- **THEN** the agent selects Snappy and keeps its ordinary directory rules

#### Scenario: Select an explicit preset
- **WHEN** the operator sets any of the six exact strings and restarts
- **THEN** the agent selects that method independently of housekeeping and self-monitoring

#### Scenario: Invalid method
- **WHEN** the field is empty, null, non-string, padded, differently cased or unsupported
- **THEN** startup exits with status 78 before opening storage or contacting PostgreSQL
- **AND** the diagnostic names the file, full field and all six choices without echoing the supplied value

#### Scenario: Repeated setting
- **WHEN** the mapping contains the compression key twice
- **THEN** startup rejects the duplicate and identifies the field and file

### Requirement: Top-level metric role selector

Each top-level SQL definition SHALL accept an optional `role` with the exact
string `master`, `replica` or `any`. Omission SHALL mean `any`. The restriction
SHALL cover the complete query and all its outputs. Invalid, duplicate and
misplaced selectors SHALL fail startup with the file, parent and field,
including on disabled definitions. Existing timeout, query and file checks
SHALL apply independently of eligibility.

#### Scenario: Scalar, multi, dynamic and grouped SQL
- **WHEN** the operator sets a valid role on a top-level job
- **THEN** all values from that job follow one selection and schedule
- **AND** omission and explicit `any` allow either server role

#### Scenario: Invalid selector
- **WHEN** a job sets `primary`, `Master`, a blank or padded value, null, a non-string, a duplicate role or a selector inside a query or group output
- **THEN** startup rejects the definition, identifying its file, parent and field even if disabled

#### Scenario: A job initially excluded can become eligible
- **WHEN** an enabled restricted job references a missing SQL file
- **THEN** startup fails before opening storage or PostgreSQL even on a host where the role would exclude it
- **AND** a file referenced exclusively by disabled jobs remains unopened

#### Scenario: A selector job exposes SQL through a YAML alias
- **WHEN** a job with `role` or `pg_version` uses a YAML alias to share inline SQL with a job name, result identifier or enabled SQL file reference, even across jobs
- **THEN** startup rejects the definition without disclosing the SQL

### Requirement: Version-specific SQL variants

A top-level job SHALL accept a nonempty `pg_version` sequence instead of
`query`. Each item SHALL have one `query`, with the same inline and file
rules, and MAY have `min` and `max` as positive integer major versions.
Bounds SHALL be inclusive and open when absent. Gaps SHALL be valid.
Invalid ranges, overlap in any order, duplicate fields, unknown fields,
nulls, invalid types and job attributes inside a variant SHALL fail
startup, including on disabled jobs. Identify the metrics file, parent
and offending field without disclosing SQL. Apply existing startup file
loading, logging and path isolation rules to every enabled variant.

#### Scenario: Adjacent ranges with different query sources
- **WHEN** one variant covers 12 through 16 and the next starts at 17
- **THEN** the job accepts one SQL file and one inline variant with shared output definitions, role, timing and history

#### Scenario: Ambiguous or malformed version definition
- **WHEN** a job sets both query forms, gives an empty list, intersects at one endpoint, reverses bounds, quotes a number, omits a variant query or sets a nested role
- **THEN** startup fails with the parent and field even if the job is disabled

#### Scenario: Future SQL files
- **WHEN** an enabled variant for a different major version references a missing, inaccessible or conflicting SQL file
- **THEN** startup fails before the source or storage opens
- **AND** shared files are read once and disabled-only references are never opened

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

### Requirement: Explicit optional family status

The agent SHALL validate status bindings offline, including disabled groups. A missing, shared or non-text companion, invalid selector or standalone binding SHALL fail startup. Existing namespace and strict field checks SHALL apply.

#### Scenario: Invalid binding
- **WHEN** a dynamic output refers to a text metric outside its own group
- **THEN** configuration validation rejects the binding

### Requirement: Bounded family selection declarations

The loader SHALL require both fields or neither, an integer limit in 1 through 256 and a nonblank name of a sibling gauge with changes_only enabled. Shared references SHALL have the same limit. Reject these fields elsewhere, including on disabled jobs.

#### Scenario: Unpaired bound
- **WHEN** a disabled group specifies a limit without an omission count
- **THEN** configuration loading fails before any database connection

#### Scenario: Shared limit
- **WHEN** two aligned outputs name the same omission gauge at different limits
- **THEN** the conflicting declarations are rejected

### Requirement: Typed records configuration

Only a records group output SHALL accept fields and record_key. Require one through 32 unique nonblank UTF-8 names of at most 256 bytes mapped to text or number. The key SHALL identify a declared text field. Reject malformed declarations even on disabled groups.

#### Scenario: Invalid key
- **WHEN** an operation group declares a numeric row key or an unknown field
- **THEN** validation fails before any connection

### Requirement: Database target on a job

A standalone metric or group MAY select a database by exact name with `database`. Omission SHALL use `postgres.database`. Accept only a nonblank NUL-free UTF-8 string through 63 bytes, including on disabled jobs. Reject the field in variants and outputs. A name SHALL select only a database, leaving host, authentication and source identity unchanged.

#### Scenario: Reuse a SQL file
- **WHEN** two jobs have distinct output names, the same file and different databases
- **THEN** each uses its declared database for every selected variant and output

#### Scenario: Invalid selector
- **WHEN** a disabled job declares a null or oversized database
- **THEN** validation rejects it with safe file and field context

### Requirement: PostgreSQL job extension requirements

A job MAY declare `extensions` as a nonempty sequence of up to 32 unique exact nonblank UTF-8 strings, each NUL-free and at most 63 bytes. Validate every definition, including disabled jobs. A group and all its PostgreSQL major variants SHALL share the parent list and output declarations. Reject null, wrong types and nested selectors with a safe metrics file and field diagnostic.

#### Scenario: Two variants
- **WHEN** a job declares two queries for disjoint major ranges and one list of extensions
- **THEN** the list governs whichever query is selected

#### Scenario: Invalid selector
- **WHEN** a disabled parent repeats an extension or a group output declares a requirement
- **THEN** validation fails before the agent connects

### Requirement: One-shot monitoring template checks

The agent SHALL support mutually exclusive `--check-template` and `--check-fixture` modes using the existing agent and metrics paths and a check-only `--graphs` path defaulting to graphs.yaml. Reject invalid mode combinations without launching a service. Load the agent, metrics, enabled SQL files including version variants, and graph definitions with normal strict field, path and timeout rules before any connection. An offline check SHALL use no network. Neither mode SHALL listen, schedule, open agent storage, modify configuration, import passwords or write service logs.

#### Scenario: Valid local files
- **WHEN** the agent cannot reach the configured PostgreSQL server but the template is valid
- **THEN** the offline check succeeds without contacting the server or generating service files

#### Scenario: Unselected file missing
- **WHEN** a version variant of an enabled job references a missing SQL file
- **THEN** either check fails before attempting to connect
