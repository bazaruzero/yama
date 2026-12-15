## ADDED Requirements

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
or opening storage.

#### Scenario: Overlapping log and SQL directories

- **WHEN** sql_dir is missing and log.dir is inside it
- **THEN** the agent exits with status 1 and leaves the directory absent, even when every query is inline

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
- **THEN** the agent reports one startup_failed configuration error on stderr with the metrics path and build identity and exits with status 1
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

## MODIFIED Requirements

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
