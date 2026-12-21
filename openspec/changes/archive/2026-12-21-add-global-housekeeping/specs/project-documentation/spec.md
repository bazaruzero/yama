## ADDED Requirements

### Requirement: Operating segmented agent storage

The operator guides and configuration examples SHALL describe the shared
parent, safe agent names, default identity, independent housekeeping and
self monitoring, sizing, disk accounting, diagnostics and version boundary.
Explain how to compare on-disk usage with reported values and why a large
range can still hit an existing API limit. Warn about irreversible deletion,
fresh history, transient overshoot and extra space used by old directories.

#### Scenario: Upgrade or roll back a flat installation
- **WHEN** an operator upgrades from 0.14.0
- **THEN** the guide identifies the two obsolete fields and their replacements, explains how to start a fresh agent directory and how to return to the old binary, YAML and untouched flat database

#### Scenario: Two agents on one host
- **WHEN** the operator compares the two sandbox configurations and example
- **THEN** both sandbox agents use one parent and distinct identities with independent budgets and the guide explains how to find the effective directories

#### Scenario: Adjust a policy
- **WHEN** an operator wants to disable one or both limits or change the retention window
- **THEN** the guide explains the switch, integer zero, default values, measurement availability, state lookups, effective history and the delay between filtering and physical reclamation
- **AND** it explains the consequences of disabling self-monitoring separately
