## ADDED Requirements

### Requirement: PostgreSQL family ranking declaration

A PostgreSQL family chart without sum_members MAY provide a rank mapping with required integer limit in 1 through 256, required by of max or mean and optional nonblank string contains. The loader SHALL reject unsupported chart kinds, nulls, incorrect types, unknown fields and duplicate options with safe graph and field context.

#### Scenario: Ranked member totals
- **WHEN** rank appears on a combined member total
- **THEN** the graph fails offline validation

#### Scenario: Invalid count
- **WHEN** the limit is zero, fractional, quoted or above 256
- **THEN** the graph fails before agent access
