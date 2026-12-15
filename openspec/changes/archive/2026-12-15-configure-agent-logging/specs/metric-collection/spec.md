## MODIFIED Requirements

### Requirement: Data point production
Diagnostics in these requirements SHALL follow the agent logging policy for repeated failures, source outages and normal shutdown cancellations.

Each successful scalar or multi query execution SHALL produce data point(s) containing: the metric name, the metric type, the numeric value(s) returned by the query, and the collection timestamp in UTC.

A metric of type `counter` or `gauge` MUST return exactly one row with one numeric column to produce a data point, producing a single data point carrying the metric's name and type.

A metric of type `multi` MUST return exactly one row with one or more numeric columns. Each column SHALL produce one data point named `<metric-name>.<column-name>` carrying the column's declared type (from the metric's `columns` map), the column's value, and the collection timestamp in UTC. All data points produced by one multi-metric execution SHALL carry the same collection timestamp. The set of column names returned by the query MUST exactly match the set of column names declared in the metric's `columns` map: a query returning a column that is not declared, or omitting a declared column, SHALL be treated as a failed collection for that metric — logged with the metric name and the mismatch, no data points produced for that run, and future scheduled executions unaffected. A multi-metric execution is one scheduled collection job: one query per due cycle, bounded by the metric's effective query timeout, occupying one connection slot.

#### Scenario: Successful collection
- **WHEN** a metric query executes successfully and returns one numeric value
- **THEN** a data point with the metric name, type, value, and current UTC timestamp is passed to storage

#### Scenario: Query failure does not stop collection
- **WHEN** a metric query fails (SQL error, timeout, or lost connection)
- **THEN** the failure is reported with a reason and metric name or as part of a confirmed source outage, no data point is produced for that run, and future scheduled executions of that and other metrics continue

#### Scenario: Unexpected result shape
- **WHEN** a scalar metric query returns zero rows, multiple rows, or a non-numeric value
- **THEN** the run is treated as a query failure for that metric

#### Scenario: Successful multi-metric collection
- **WHEN** a multi metric's query returns one row with columns exactly matching its declared `columns` map
- **THEN** one data point per column is passed to storage, each named `<metric-name>.<column-name>`, typed per the column's declaration, and all carrying the identical collection timestamp

#### Scenario: Multi-metric with extra returned column fails the run
- **WHEN** a multi metric's query returns a column not present in the declared `columns` map
- **THEN** the run is treated as a failed collection: the mismatch is logged with the metric name and both column sets, no data points are produced for that run, and later runs of that and other metrics continue

#### Scenario: Multi-metric with missing declared column fails the run
- **WHEN** a multi metric's query omits a column declared in its `columns` map
- **THEN** the run is treated as a failed collection: the mismatch is logged with the metric name and both column sets, no data points are produced for that run, and later runs of that and other metrics continue

#### Scenario: Multi-metric with multiple rows fails the run
- **WHEN** a multi metric's query returns more than one row
- **THEN** the run is treated as a failed collection for that metric

#### Scenario: Multi-metric is one scheduled job
- **WHEN** a multi metric declaring three columns is due in a cycle
- **THEN** exactly one query is executed for it in that cycle, and the resulting three data points carry the cycle's shared UTC timestamp

### Requirement: Per-metric query execution timeout
Each metric query execution SHALL be bounded by that metric's effective query timeout: the metric's own `query_timeout` when configured, otherwise the global `collector.query_timeout`. A query still running when its effective timeout elapses SHALL be cancelled and treated as a failed collection for that metric — logged with the metric name under the agent incident policy, no data point produced, future scheduled executions unaffected. Per-metric timeouts take effect in both directions: a metric MAY run longer or shorter than the global timeout. The startup connectivity check SHALL remain bounded by the global `collector.query_timeout`, independent of any per-metric value.

#### Scenario: Slow metric with raised per-metric timeout collects successfully
- **WHEN** a metric's query takes 5 seconds, the global `collector.query_timeout` is 3 seconds, and the metric sets `query_timeout: 10s`
- **THEN** its query completes and a data point is stored

#### Scenario: Heavy metric with tightened per-metric timeout is cut off
- **WHEN** a metric's query takes 5 seconds, the global `collector.query_timeout` is 3 seconds, and the metric sets `query_timeout: 1s`
- **THEN** its query is cancelled after 1 second, the failure is logged with the metric name, no data point is produced, and later runs of that and other metrics continue

#### Scenario: Per-metric timeout does not affect other metrics
- **WHEN** one metric sets `query_timeout: 30s` and other metrics omit it with the global timeout at 3 seconds
- **THEN** only the overriding metric is bounded by 30 seconds; the others remain bounded by 3 seconds

#### Scenario: Startup connectivity check uses the global timeout
- **WHEN** the agent starts with metrics that override `query_timeout` and verifies PostgreSQL connectivity
- **THEN** the connectivity check is bounded by the global `collector.query_timeout`, not by any per-metric value

### Requirement: Dynamic snapshot collection
One scheduled execution of a dynamic family SHALL use one query, one existing connection slot, its effective interval and timeout, and the shared UTC cycle timestamp. Its result SHALL have exactly the two distinct configured aliases in either column order. Category types SHALL be `text`, `varchar`, `char(n)`, or `name`. Value types SHALL be `smallint`, `integer`, `bigint`, `real`, `double precision`, or `numeric`. Each accepted row SHALL carry one exact, nonblank, valid UTF-8 category key of at most 256 bytes and a finite numeric value. Keys SHALL be NUL-free and unique within a snapshot. The query MAY return up to 256 rows including a valid empty result.

All rows SHALL validate before publication. The snapshot SHALL record the execution's base type and only returned observations. A query, validation, cancellation before publication, or storage failure SHALL follow the agent logging policy for the family or verified source outage, excluding normal shutdown cancellations, and SHALL allow subsequent scheduled collections to continue.

#### Scenario: Variable membership and row order
- **WHEN** consecutive successful queries change the set or order of returned categories
- **THEN** the snapshots preserve the exact membership and values of each execution with stable family/category identity

#### Scenario: Empty result and explicit zero
- **WHEN** a valid query returns no rows and a later query returns a category with value zero
- **THEN** one successful empty snapshot and one snapshot containing a numeric zero are passed for storage

#### Scenario: Invalid shape rejected before publication
- **WHEN** a result has a missing, duplicate or extra alias, or incompatible result types including on an empty result
- **THEN** the entire run fails without publishing a snapshot

#### Scenario: Invalid observation rejects the snapshot
- **WHEN** any returned row has a null value, an invalid or repeated category key, an invalid numeric value, or violates the row or key-size limits
- **THEN** none of that execution's rows are published and the reason is reported

#### Scenario: Dynamic and scalar jobs share the cycle
- **WHEN** the cycle runs a dynamic job and a scalar job
- **THEN** both use the existing connection budget and timeout rules and persist the same UTC cycle timestamp

#### Scenario: Final cursor or storage failure
- **WHEN** the cursor reports failure after yielding rows or the complete snapshot fails to store
- **THEN** the run reports failure rather than a successful empty or partial result, and future runs continue
