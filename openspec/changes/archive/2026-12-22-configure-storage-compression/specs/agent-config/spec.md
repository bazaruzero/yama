## Purpose

Let the operator choose one storage compression method per agent.

## ADDED Requirements

### Requirement: Storage compression selection
The agent SHALL accept the optional YAML string `storage.compression_method`.
It MUST match exactly one of `none`, `snappy`, `zstd-1`, `zstd-3`, `zstd-6`
and `zstd-10`. Omission SHALL select `snappy`. The existing strict storage
mapping rules SHALL still apply.

#### Scenario: Existing configuration
- **WHEN** the storage section or compression field is absent
- **THEN** the agent selects Snappy and keeps its ordinary directory rules

#### Scenario: Select an explicit preset
- **WHEN** the operator sets any of the six exact strings and restarts
- **THEN** the agent selects that method independently of housekeeping and self-monitoring

#### Scenario: Invalid method
- **WHEN** the field is empty, null, non-string, padded, differently cased or unsupported
- **THEN** startup exits with status 78 before opening storage or contacting PostgreSQL
- **AND** the diagnostic names the file, full field and all six choices without echoing the supplied value

#### Scenario: Repeated setting
- **WHEN** the mapping contains the compression key twice
- **THEN** startup rejects the duplicate and identifies the field and file
