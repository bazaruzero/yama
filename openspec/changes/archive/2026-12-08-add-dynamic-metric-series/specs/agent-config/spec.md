## MODIFIED Requirements

### Requirement: Metrics configuration file
The system SHALL load a separate metrics YAML file. Each definition SHALL include a unique name, SQL query, and a type of `counter`, `gauge`, `multi`, or `dynamic`. A definition MAY set `enabled` (default enabled), a per-metric collection interval, and a per-metric query timeout as a duration string or integer seconds. Unknown fields SHALL be rejected.

A `multi` definition SHALL declare a non-empty `columns` map from column name to `counter` or `gauge`. Other types SHALL reject `columns`. A `dynamic` definition SHALL declare one `value_type` of `counter` or `gauge` and distinct nonblank `key_column` and `value_column` aliases. The aliases SHALL match returned names exactly and the base type SHALL apply to every category in that execution. The three dynamic fields SHALL be valid only for `dynamic`.

The system SHALL reject duplicate definition names and collisions between a declared name and a multi child name of the form `<parent>.<column>`.

#### Scenario: Metric with all fields
- **WHEN** the metrics config defines a metric with name, query, type `gauge`, a custom interval, and a custom query timeout
- **THEN** that metric is registered for collection at its custom interval with its custom query timeout

#### Scenario: Unknown metric type rejected
- **WHEN** a metric definition uses a type other than `counter`, `gauge`, `multi`, or `dynamic`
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
- **WHEN** a metric with type `counter` or `gauge` declares a `columns` field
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
