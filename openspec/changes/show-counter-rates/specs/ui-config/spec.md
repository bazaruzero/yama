## Purpose

Configure optional rates on graphs for named PostgreSQL counter series.

## ADDED Requirements

### Requirement: Per-graph rate configuration

A graph MAY declare `rate` as a graph-level YAML Boolean. The default SHALL be `false`. The value `true` SHALL require a `metric` graph and SHALL declare counter semantics for every configured series, including a single named series and children of a multi metric. The frontend SHALL rely on this declaration without consulting the agent for series types. Explicit `false` SHALL be valid for both graph forms. Validation SHALL occur at startup and identify the file, graph, and field on error.

#### Scenario: Configured counter rate

- **WHEN** the DBA sets `rate: true` on a graph referencing `db_stats.commits` and `db_stats.rollbacks`
- **THEN** the graph uses counter rates for both series and the frontend can start while the agent is unavailable

#### Scenario: Default display

- **WHEN** a graph omits `rate` or sets it to `false`
- **THEN** the graph displays the recorded readings

#### Scenario: Invalid configuration

- **WHEN** `rate` is a quoted Boolean, number, null, or a field inside a metric list entry, or a `family` graph sets `rate: true`
- **THEN** startup fails with an error identifying the file, graph, and field
