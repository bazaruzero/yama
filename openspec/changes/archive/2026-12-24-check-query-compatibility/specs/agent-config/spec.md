## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: PostgreSQL job extension requirements

A job MAY declare `extensions` as a nonempty sequence of up to 32 unique exact nonblank UTF-8 strings, each NUL-free and at most 63 bytes. Validate every definition, including disabled jobs. A group and all its PostgreSQL major variants SHALL share the parent list and output declarations. Reject null, wrong types and nested selectors with a safe metrics file and field diagnostic.

#### Scenario: Two variants
- **WHEN** a job declares two queries for disjoint major ranges and one list of extensions
- **THEN** the list governs whichever query is selected

#### Scenario: Invalid selector
- **WHEN** a disabled parent repeats an extension or a group output declares a requirement
- **THEN** validation fails before the agent connects
