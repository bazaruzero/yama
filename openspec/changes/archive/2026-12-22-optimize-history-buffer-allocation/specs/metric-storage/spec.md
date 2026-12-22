## Purpose

Keep temporary memory use proportionate to history reads while preserving complete records.

## ADDED Requirements

### Requirement: Bounded reservation during history reads

History readers SHALL limit speculative reservation for copied values to
128 KiB per concurrent history stream, independent of the length of the requested
time interval. Reads SHALL preserve existing results even when a value exceeds
the reservation. This restriction applies only to advance reservation.

#### Scenario: Empty and single-record reads

- **WHEN** a history stream reads zero or one record
- **THEN** the reader reserves no additional space for future records

#### Scenario: Multiple pages of similar values

- **WHEN** a history stream contains multiple full pages of similar observations
- **THEN** the reader reuses available space between pages and returns all observations in the requested order

#### Scenario: Uneven observations

- **WHEN** a large value is mixed with smaller values or exceeds 128 KiB
- **THEN** the reader preserves the full value without reserving the same large size for every remaining observation
