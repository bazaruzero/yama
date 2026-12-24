## MODIFIED Requirements

### Requirement: Group output declarations
A top-level `group` SHALL have exactly one of `query` and `pg_version`, optionally role, enabled, interval and query_timeout, and a nonempty `outputs` sequence. It SHALL reject changes_only and all fields specific to other types. Only groups SHALL accept outputs. Validate disabled groups and the effective timeout and SQL file policy as for other jobs.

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

## ADDED Requirements

### Requirement: Typed records configuration

Only a records group output SHALL accept fields and record_key. Require one through 32 unique nonblank UTF-8 names of at most 256 bytes mapped to text or number. The key SHALL identify a declared text field. Reject malformed declarations even on disabled groups.

#### Scenario: Invalid key
- **WHEN** an operation group declares a numeric row key or an unknown field
- **THEN** validation fails before any connection
