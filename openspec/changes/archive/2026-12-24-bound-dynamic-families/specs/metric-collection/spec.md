## ADDED Requirements

### Requirement: Atomic bounded family selection

A bounded group output SHALL fit its declared limit. Its omission gauge SHALL have an integer PostgreSQL type and a value from zero through 9007199254740991 inclusive. A positive count SHALL require a full selection. Outputs sharing a count SHALL have identical selected keys. Fail any violation before publishing measurements. Preserve aggregate outputs from the same row and all existing limits, status and atomic storage rules.

#### Scenario: Extra database
- **WHEN** SQL selects the first 256 of 257 eligible databases and returns an unfiltered total with one omission
- **THEN** the agent retains 256 observations, a count of one and the total for all 257 in one group

#### Scenario: Unexpected overflow
- **WHEN** the result exceeds its declared selection or has an invalid count
- **THEN** the entire measurement is rejected without truncating any values
