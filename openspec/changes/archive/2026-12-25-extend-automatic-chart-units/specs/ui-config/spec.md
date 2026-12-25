## Purpose

Define valid automatic unit settings on PostgreSQL charts.

## MODIFIED Requirements

### Requirement: Typed derived graph settings

The dashboard SHALL support strict opt-in PostgreSQL graph declarations for counter percentages, signed gauge changes with a positive lookback, optional nonnegative age tolerance and optional time basis, byte conversion into fixed decimal MB or GB or automatic byte units, automatic duration conversion and presentation precision. A percentage SHALL declare matching nonempty input units and a second operand. Calculated display units SHALL agree with explicit labels. The loader SHALL reject unsupported shapes, invalid types, ambiguous transformations, incompatible units and out-of-range settings. Legacy graph defaults SHALL be preserved.

PostgreSQL numeric charts with one or more named series or a family SHALL accept `convert.from: bytes` and `convert.to` set to `auto_iec` or `auto_si` for levels, rates, deltas and signed gauge changes. The same charts and calculations SHALL accept `convert.to: auto_duration` with `convert.from` set to `nanoseconds`, `microseconds`, `milliseconds` or `seconds`. Automatic targets SHALL reject any explicit `unit`, ratios, unsupported inputs and chart shapes, and invalid precision. One source unit SHALL apply to every series. These targets SHALL work with the existing selection rules for lines, adjacent columns, stacked columns and stacked areas. Other typed settings without an automatic conversion SHALL retain their existing chart restrictions. Dashboard startup and template validation SHALL identify invalid settings offline.

#### Scenario: Incompatible units
- **WHEN** a ratio declares transactions for one input and bytes for its denominator
- **THEN** offline validation rejects the ratio

#### Scenario: Incompatible transformations
- **WHEN** a gauge change also requests a counter rate
- **THEN** startup fails with a graph-specific error

#### Scenario: Automatic presentation
- **WHEN** a byte gauge line uses `auto_iec` or a counter line family uses `auto_si` with a rate and a member total
- **THEN** both load without a fixed unit

#### Scenario: Ambiguous presentation
- **WHEN** an automatic line specifies a unit even if blank, an unsupported target, a different input unit or a ratio
- **THEN** the loader rejects the configuration with file, graph and field context

#### Scenario: Duration sources
- **WHEN** a line declares a millisecond counter with a rate and automatic duration conversion
- **THEN** the graph loads with an implicit time basis of one second
- **AND** using bytes as its input unit or supplying an explicit unit fails offline and at startup

#### Scenario: One unit across several series
- **WHEN** a list of named metrics uses automatic duration units on lines, columns or an area
- **THEN** it loads with the existing column grouping, color and ordering rules
- **AND** an explicit unit, a ratio or a nonnumeric panel is rejected

#### Scenario: Automatic bytes on a family stack
- **WHEN** a numeric PostgreSQL family chooses automatic bytes on a default area or stacked columns
- **THEN** the graph loads with the normal stack and selection rules
- **AND** fixed MB conversion or precision alone on that stack still fails validation
