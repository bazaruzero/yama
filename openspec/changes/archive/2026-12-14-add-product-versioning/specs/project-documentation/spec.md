## ADDED Requirements

### Requirement: Operator and contributor version guidance

The operating guides SHALL explain how to inspect both binaries, interpret
review builds and determine upgrade needs. The contributor handoff and
OpenSpec instructions SHALL require a version decision, an update where
applicable and a repeatable check before review and archival.

#### Scenario: Upgrade one dashboard

- **WHEN** a DBA plans to upgrade a dashboard that serves several agents
- **THEN** the guides explain the difference between product and API versions and how required capabilities affect independent upgrades

#### Scenario: Classify a change

- **WHEN** a contributor plans a feature, fix, incompatible change or work without a behavior change
- **THEN** the guidance covers impact, rationale, version arithmetic and the HTTP and JSON, YAML, CLI, storage and metric semantics compatibility boundaries
- **AND** incompatible changes require a warning and migration instructions

#### Scenario: Review and finalize

- **WHEN** an assistant applies a change or addresses feedback
- **THEN** the instructions keep one target through review, include it in the single approved commit and reserve the first stable release, tags and publication for explicit permission
