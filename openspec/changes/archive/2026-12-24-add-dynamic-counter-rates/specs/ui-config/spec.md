## MODIFIED Requirements

### Requirement: Per-graph rate configuration

A chart MAY declare `rate` as a graph-level YAML Boolean, defaulting to `false`. For a named chart `true` SHALL declare counter semantics for every series including a multi child without consulting the agent for types. For a dynamic PostgreSQL family chart `true` SHALL request an independent rate for each counter key. Explicit `false` SHALL preserve recorded values for either chart form. Tables SHALL reject the field and OS graphs SHALL reject `true`.

Only a dynamic PostgreSQL family chart with `rate: true` MAY specify `reset_family`. It SHALL be a nonblank YAML string naming a different family. Invalid configuration SHALL fail at startup with the file, graph and field identified. Validation SHALL require no network access.

#### Scenario: Configured counter rate
- **WHEN** the DBA sets `rate: true` on a graph referencing `db_stats.commits` and `db_stats.rollbacks`
- **THEN** both series use rates and the frontend can start while the agent is unavailable

#### Scenario: Default display
- **WHEN** a chart omits `rate` or sets it to `false` without a reset reference
- **THEN** the chart displays the recorded readings

#### Scenario: Rates with or without a companion
- **WHEN** a family line, stacked area or stacked bar requests rates with or without a distinct `reset_family`
- **THEN** startup accepts it offline and retains the requested display and rate settings

#### Scenario: Invalid configuration
- **WHEN** `rate` is a quoted Boolean, number, null or metric entry field, or `reset_family` is null, blank, non-string, self-referential or set outside a family rate chart
- **THEN** startup fails with an error identifying the file, graph and field
