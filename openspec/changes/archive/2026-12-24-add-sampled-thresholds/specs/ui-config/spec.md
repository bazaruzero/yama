## MODIFIED Requirements

### Requirement: Per-graph threshold configuration
Either graph form SHALL accept an optional graph-level `thresholds` sequence in `graphs.yaml`. Each entry SHALL be a mapping with exactly one source, either a finite YAML number `value` or a nonempty string `metric` naming a sampled gauge or multi child on a PostgreSQL chart. Both sources use the chart's Y-axis units. Signed, zero and fractional values SHALL be accepted. No unit conversion SHALL be performed. An entry MAY set a string `label`, a string `color_hex` consisting of a hash and six hexadecimal digits, and a string `line_style` with value `dashed` or `solid`. A missing or blank label SHALL select the numeric display. Omitted color and style SHALL select a neutral gray dashed line. Omission of the list and an empty sequence SHALL configure zero thresholds.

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

## ADDED Requirements

### Requirement: Sampled threshold validation

A sampled threshold SHALL use the same styling and validation as a literal. It SHALL be available on named and family PostgreSQL charts. Tables and OS graphs SHALL reject sampled thresholds. Startup SHALL validate the declaration offline.

#### Scenario: Gauge child
- **WHEN** a PostgreSQL family threshold names a nonempty gauge child with a label and solid style
- **THEN** the graph loads without an agent

#### Scenario: Invalid source
- **WHEN** a threshold metric is blank or numeric, or has a literal value too
- **THEN** the error identifies the affected graph and threshold
