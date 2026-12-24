## MODIFIED Requirements

### Requirement: Per-graph rate configuration

A chart MAY declare `rate` as a graph-level YAML Boolean, defaulting to `false`. For a named chart `true` SHALL declare counter semantics for every series including a multi child without consulting the agent for types. For a dynamic PostgreSQL family chart `true` SHALL request an independent rate for each counter key. A disabled rate SHALL preserve recorded values unless another transformation is enabled. Tables SHALL reject the field and OS graphs SHALL reject `true`.

Only a dynamic PostgreSQL family chart with `rate: true` or `delta: true` MAY specify `reset_family`. It SHALL be a nonblank YAML string naming a different family. Invalid configuration SHALL fail at startup with the file, graph and field identified. Validation SHALL require no network access.

#### Scenario: Configured counter rate
- **WHEN** the DBA sets `rate: true` on a graph referencing `db_stats.commits` and `db_stats.rollbacks`
- **THEN** both series use rates and the frontend can start while the agent is unavailable

#### Scenario: Default display
- **WHEN** a chart omits `rate` or sets it to `false` without a reset reference or another transformation
- **THEN** the chart displays the recorded readings

#### Scenario: Rates with or without a companion
- **WHEN** a family line, stacked area or stacked bar requests rates with or without a distinct `reset_family`
- **THEN** startup accepts it offline and retains the requested display and rate settings

#### Scenario: Invalid configuration
- **WHEN** `rate` is a quoted Boolean, number, null or metric entry field, or `reset_family` is null, blank, non-string, self-referential or set outside a family rate or delta chart
- **THEN** startup fails with an error identifying the file, graph and field

## ADDED Requirements

### Requirement: Counter delta configuration

A PostgreSQL chart MAY enable `delta` as a strict graph-level YAML Boolean, default false. A named metric or multi child then declares counter semantics. Dynamic counters MAY come from standalone or grouped metrics. Tables SHALL reject the field, OS charts SHALL reject enabled deltas, and enabling both `rate` and `delta` SHALL fail at startup with the offending file, graph and option. Validation SHALL work offline.

#### Scenario: Choose event counts
- **WHEN** a named column or family chart enables delta without a rate
- **THEN** the dashboard accepts it offline, including a distinct reset gauge on a family chart

#### Scenario: Incompatible settings
- **WHEN** a graph enables both transforms or quotes the delta flag
- **THEN** startup rejects the configuration
