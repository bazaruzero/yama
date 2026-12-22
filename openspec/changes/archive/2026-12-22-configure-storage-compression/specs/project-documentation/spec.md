## Purpose

Explain selection, rollback and workload-dependent costs of storage compression.

## ADDED Requirements

### Requirement: Compression operator guidance
The agent guide and configuration example SHALL describe the optional
setting, six choices, default and restart requirement. The guide SHALL
cover version compatibility, limits, diagnostics and reproducible
comparative measurements with their scope.

#### Scenario: Choose a compression method
- **WHEN** a DBA compares all six settings
- **THEN** the guide links to measured physical sizes, write and read costs, CPU and memory for the same workload and identifies its limitations
- **AND** it explains which files are affected and how to check actual allocation

#### Scenario: Restart or downgrade
- **WHEN** the operator changes or removes the setting
- **THEN** the guide explains how to check the selected method, read old history and prepare the configuration for an older agent
