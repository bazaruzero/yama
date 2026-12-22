## Purpose

Allow operators to confirm storage compression from existing diagnostics.

## ADDED Requirements

### Requirement: Effective compression at storage startup
The agent SHALL include the exact effective `compression_method` in the
single INFO `storage_opened` event for component `storage` alongside the
resolved `data_dir`. Preserve log filtering and redact invalid inputs.

#### Scenario: Open with default or explicit method
- **WHEN** the agent reports a successful storage open in text or JSON
- **THEN** the event contains snappy for omission or the exact selected token for an explicit choice

#### Scenario: Filtered startup
- **WHEN** the configured level excludes INFO
- **THEN** the agent emits no storage_opened event or separate method notice

#### Scenario: Configuration fails
- **WHEN** the compression setting is invalid
- **THEN** the existing ERROR startup_failed event identifies the configuration problem without exposing the rejected input or claiming a successful open
