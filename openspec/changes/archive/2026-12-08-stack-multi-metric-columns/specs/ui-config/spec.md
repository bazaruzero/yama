## Purpose

Define the named multi group convention for stacking columns.

## ADDED Requirements

### Requirement: Named multi group in column charts
A named graph with `column_chart: true` and at least two series SHALL select stacked columns when each series name has nonempty parent and child parts separated by the last dot, and all parents are identical. The frontend SHALL check the full configured list, including hidden and empty series, without contacting the agent. This convention applies to both string and object metric entries. The list's configured order SHALL define the bottom-to-top order. Other named column graphs SHALL use adjacent columns.

#### Scenario: Dotted parent names
- **WHEN** a column graph lists `database.stats.commits` and `database.stats.rollbacks`
- **THEN** it stacks those series as the `database.stats` group

#### Scenario: Mixed or unrelated series
- **WHEN** the graph also includes an undotted series or a child of another parent
- **THEN** the graph keeps adjacent columns
