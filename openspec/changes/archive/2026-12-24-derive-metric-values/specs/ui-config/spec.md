## MODIFIED Requirements

### Requirement: Per-graph rate configuration

A chart MAY declare `rate` as a graph-level YAML Boolean, defaulting to `false`. For a named chart `true` SHALL declare counter semantics for every series including a multi child without consulting the agent for types. For a dynamic PostgreSQL family chart `true` SHALL request an independent rate for each counter key. A disabled rate SHALL preserve recorded values unless another transformation is enabled. Tables SHALL reject the field and OS graphs SHALL reject `true`.

Only a dynamic PostgreSQL family chart with `rate: true`, `delta: true` or a counter ratio MAY specify `reset_family`. It SHALL be a nonblank YAML string naming a different family. Invalid configuration SHALL fail at startup with the file, graph and field identified. Validation SHALL require no network access.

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
- **WHEN** `rate` is a quoted Boolean, number, null or metric entry field, or `reset_family` is null, blank, non-string, self-referential or set outside a family rate, delta or counter ratio chart
- **THEN** startup fails with an error identifying the file, graph and field

### Requirement: Member identity and aggregation options

The dashboard SHALL accept strict opt-in Boolean settings `identity_keys` for PostgreSQL families, `sum_members` for PostgreSQL family rates, deltas or ratios and `aggregate_only` for named PostgreSQL counter rates or deltas. It SHALL reject invalid combinations and types at startup without requiring an agent.

#### Scenario: Totals from counter observations
- **WHEN** a PostgreSQL family delta uses identity keys, reset_family and sum_members
- **THEN** the graph can load offline

#### Scenario: Incompatible input
- **WHEN** a named graph requests family reduction or a raw family requests sum_members
- **THEN** graph validation rejects the option

## ADDED Requirements

### Requirement: Typed derived graph settings

The dashboard SHALL support strict opt-in PostgreSQL graph declarations for counter percentages, signed gauge changes with a positive lookback, optional nonnegative age tolerance and optional time basis, byte conversion into decimal MB or GB and presentation precision. A percentage SHALL declare matching nonempty input units and a second operand. Calculated display units SHALL agree with explicit labels. The loader SHALL reject unsupported shapes, invalid types, ambiguous transformations, incompatible units and out-of-range settings. Legacy graph defaults SHALL be preserved.

#### Scenario: Incompatible units
- **WHEN** a ratio declares transactions for one input and bytes for its denominator
- **THEN** offline validation rejects the ratio

#### Scenario: Incompatible transformations
- **WHEN** a gauge change also requests a counter rate
- **THEN** startup fails with a graph-specific error
