## Purpose

Identify host collection problems and recovery without publishing system
inventory in agent logs.

## ADDED Requirements

### Requirement: Safe local observation diagnostics

The agent SHALL use component `os_metrics`. Emit INFO
`os_metrics_identity` for the initial kind and changes between host
identities, reporting only the kind fqdn or short as identity context.
Report operational failures at ERROR as `os_metrics_failed` with a safe
operation and cause. Report each changed cause immediately, limit
identical repeats per operation to once per minute and emit one INFO
`os_metrics_recovered` on complete later success. Preserve existing level
filtering, UTC timestamps, statistics independence and redaction for
both text and JSON.

#### Scenario: Short-name fallback
- **WHEN** no qualified name can be resolved locally
- **THEN** an INFO record identifies short-name mode without printing a hostname, address or hosts file contents
- **AND** unchanged fallback does not produce a notice on every sample

#### Scenario: Persistent read failure
- **WHEN** a network read fails repeatedly while CPU sampling succeeds and the network later recovers
- **THEN** only the affected operation reports its first failure, rate-limited repeats and a single recovery
- **AND** the logs exclude raw errors, sample data, interface and device names, IP addresses, credentials and SQL

#### Scenario: Expected missing readings
- **WHEN** an operation has no baseline, an idle disk has no latency, a device disappears, a counter resets or collection is cancelled
- **THEN** those states do not create recurring failure events or alter SQL statistics
