## Purpose

Let operators restrict an SQL job by PostgreSQL role and choose its SQL by major version.

## MODIFIED Requirements

### Requirement: Metrics configuration file
The system SHALL load a separate metrics YAML file. Each definition SHALL include a unique name, exactly one of `query` or `pg_version`, and a type of `counter`, `gauge`, `text`, `multi`, `dynamic`, or `group`. A definition MAY set `enabled` (default enabled), a per-metric collection interval, and a per-metric query timeout as a duration string or integer seconds. Every standalone metric and every group output MAY set `changes_only` to a YAML boolean (default false). All definitions, even disabled ones, SHALL reject explicit null or non-boolean values with a startup error naming the file, metric and field. Unknown fields SHALL be rejected.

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

### Requirement: Group output declarations
A top-level `group` SHALL have exactly one of `query` and `pg_version`, optionally role, enabled, interval and query_timeout, and a nonempty `outputs` sequence. It SHALL reject changes_only and all fields specific to other types. Only groups SHALL accept outputs. Validate disabled groups and the effective timeout and SQL file policy as for other jobs.

Each output MUST have a nonblank name, a type of gauge, counter, text, multi or dynamic and MAY set changes_only. Only multi outputs MUST declare a nonempty map of columns to gauge or counter. Only dynamic outputs MUST declare value_type of gauge or counter. Reject any other field including query, enabled, timing, key_column, value_column or outputs, explicit nulls, invalid shapes and duplicate keys. Group names, output names, standalone names and all multi child names MUST share one collision-free namespace. Startup errors SHALL identify the metrics file and offending definition and field or collision.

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
