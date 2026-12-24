## MODIFIED Requirements

### Requirement: Group output declarations
A top-level `group` SHALL have exactly one of `query` and `pg_version`, optionally role, enabled, interval and query_timeout, and a nonempty `outputs` sequence. It SHALL reject changes_only and all fields specific to other types. Only groups SHALL accept outputs. Validate disabled groups and the effective timeout and SQL file policy as for other jobs.

Each output MUST have a nonblank name, a type of gauge, counter, text, multi or dynamic and MAY set changes_only. Only multi outputs MUST declare a nonempty map of columns to gauge or counter. Only dynamic outputs MUST declare value_type of gauge or counter. A dynamic group output MAY set `status_metric` to a nonblank name of a distinct, uniquely assigned sibling text output. Reject any other field including query, enabled, timing, key_column, value_column or outputs, explicit nulls, invalid shapes and duplicate keys. Group names, output names, standalone names and all multi child names MUST share one collision-free namespace. Startup errors SHALL identify the metrics file and offending definition and field or collision.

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

### Requirement: Explicit optional family status

The agent SHALL validate status bindings offline, including disabled groups. A missing, shared or non-text companion, invalid selector or standalone binding SHALL fail startup. Existing namespace and strict field checks SHALL apply.

#### Scenario: Invalid binding
- **WHEN** a dynamic output refers to a text metric outside its own group
- **THEN** configuration validation rejects the binding
