## Purpose

Define valid automatic unit settings on PostgreSQL charts.

## MODIFIED Requirements

### Requirement: Per-graph threshold configuration
Either graph form SHALL accept an optional graph-level `thresholds` sequence in `graphs.yaml`. Each entry SHALL be a mapping with exactly one source, either a finite YAML number `value` or a nonempty string `metric` naming a sampled gauge or multi child on a PostgreSQL chart. Both sources SHALL use bytes or bytes per result period for automatic byte conversions, the declared duration input unit per result period for automatic durations and the configured Y-axis units otherwise. The dashboard SHALL scale both threshold sources alongside automatic byte and duration readings and leave other configured PostgreSQL levels unchanged. Signed, zero and fractional values SHALL be accepted. An entry MAY set a string `label`, a string `color_hex` consisting of a hash and six hexadecimal digits, and a string `line_style` with value `dashed` or `solid`. A missing or blank label SHALL select the numeric display. Omitted color and style SHALL select a neutral gray dashed line. Omission of the list and an empty sequence SHALL configure zero thresholds.

Malformed values, null fields, missing values, and unknown or duplicate entry fields SHALL cause startup to fail. An invalid list SHALL identify the config file, graph and `thresholds` field. An invalid entry SHALL also identify its position and the affected field where applicable. Thresholds SHALL be scoped to the graph and its common Y axis.

#### Scenario: Multiple configured levels
- **WHEN** one graph defines `value: 80` with a label, color and dashed style and `value: 95` with a different color and solid style
- **THEN** it uses the two configured lines and another graph for the same series can have its own threshold list

#### Scenario: Minimal threshold on a fraction
- **WHEN** a graph of fractional values sets only `value: 0.8`
- **THEN** the configuration selects a gray dashed line at 0.8 with a numeric display

#### Scenario: Strict validation
- **WHEN** a graph contains `thresholds: null`, an entry without a source or with both sources, a quoted number, a non-finite value, an invalid color, `line_style: dotted`, or an unexpected entry field
- **THEN** startup fails and identifies the invalid location

#### Scenario: A fixed physical limit
- **WHEN** an automatic throughput graph specifies a threshold of 1048576
- **THEN** the threshold represents 1048576 B/s throughout all selections

### Requirement: Typed derived graph settings

The dashboard SHALL support strict opt-in PostgreSQL graph declarations for counter percentages, signed gauge changes with a positive lookback, optional nonnegative age tolerance and optional time basis, byte conversion into fixed decimal MB or GB or automatic byte units, automatic duration conversion and presentation precision. A percentage SHALL declare matching nonempty input units and a second operand. Calculated display units SHALL agree with explicit labels. The loader SHALL reject unsupported shapes, invalid types, ambiguous transformations, incompatible units and out-of-range settings. Legacy graph defaults SHALL be preserved.

A single named PostgreSQL numeric line or family with `chart: line` SHALL accept `convert.from: bytes` and `convert.to` set to `auto_iec` or `auto_si` for levels, rates, deltas and signed gauge changes. The same lines and calculations SHALL accept `convert.to: auto_duration` with `convert.from` set to `nanoseconds`, `microseconds`, `milliseconds` or `seconds`. Automatic targets SHALL reject any explicit `unit`, ratios, unsupported inputs and chart shapes, and invalid precision. Dashboard startup and template validation SHALL identify invalid settings offline.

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
