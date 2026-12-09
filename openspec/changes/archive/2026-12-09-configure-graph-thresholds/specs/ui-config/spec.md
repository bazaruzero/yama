## Purpose

Define how operators configure chart thresholds in the graphs file.

## ADDED Requirements

### Requirement: Per-graph threshold configuration
Either graph form SHALL accept an optional graph-level `thresholds` sequence in `graphs.yaml`. Each entry SHALL be a mapping with a required finite YAML number `value` in the chart's Y-axis units. Signed, zero and fractional values SHALL be accepted. No unit conversion SHALL be performed. An entry MAY set a string `label`, a string `color_hex` consisting of a hash and six hexadecimal digits, and a string `line_style` with value `dashed` or `solid`. A missing or blank label SHALL select the numeric display. Omitted color and style SHALL select a neutral gray dashed line. Omission of the list and an empty sequence SHALL configure zero thresholds.

Malformed values, null fields, missing values, and unknown or duplicate entry fields SHALL cause startup to fail. An invalid list SHALL identify the config file, graph and `thresholds` field. An invalid entry SHALL also identify its position and the affected field where applicable. Thresholds SHALL be scoped to the graph and its common Y axis.

#### Scenario: Multiple configured levels
- **WHEN** one graph defines `value: 80` with a label, color and dashed style and `value: 95` with a different color and solid style
- **THEN** it uses the two configured lines and another graph for the same series can have its own threshold list

#### Scenario: Minimal threshold on a fraction
- **WHEN** a graph of fractional values sets only `value: 0.8`
- **THEN** the configuration selects a gray dashed line at 0.8 with a numeric display

#### Scenario: Strict validation
- **WHEN** a graph contains `thresholds: null`, an entry without `value`, a quoted number, a non-finite value, an invalid color, `line_style: dotted`, or an unexpected entry field
- **THEN** startup fails and identifies the invalid location
