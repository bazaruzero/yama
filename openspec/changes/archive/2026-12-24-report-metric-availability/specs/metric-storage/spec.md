## ADDED Requirements

### Requirement: Source-bound status publication

The existing atomic group write SHALL publish a successful paired family and status in one transaction, respecting configured change filtering. A rejected group SHALL publish no measurements. Independent suspension or failure metadata SHALL be confined to the configured text history for the verified source.

#### Scenario: Atomic rejection
- **WHEN** another required output is invalid
- **THEN** no successful status or measurement from that row becomes visible
