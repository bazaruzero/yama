## ADDED Requirements

### Requirement: Diagnostic for an absent required extension

Confirmed absence SHALL use the existing throttled parent collection failure with a safe, distinct cause. A later complete poll SHALL recover the parent. Preserve available SQLSTATE for real errors. Do not include SQL, row data, credentials or driver text.

#### Scenario: Still missing
- **WHEN** several polls cannot meet a prerequisite
- **THEN** the job has one ongoing incident and no source outage
