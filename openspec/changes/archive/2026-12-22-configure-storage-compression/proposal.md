## Why

A DBA sharing a host with PostgreSQL needs control over how much CPU and
memory the agent spends to fit history on disk. The agent always uses
Snappy today. The value of stronger compression depends on the workload
and on how much space sorted tables occupy.

## What Changes

- Add optional `storage.compression_method` with exact values `none`,
  `snappy` (default), `zstd-1`, `zstd-3`, `zstd-6` and `zstd-10`.
- Apply the selection to newly built tables after restart, keeping existing
  tables readable across changes and rotations.
- Show the effective method at storage startup. Publish reproducible
  measurements for all six methods on mixed agent data.

## Non-Goals

Leave compression of large values, WAL and log archives, background
rewrites, live reconfiguration, retention rules and the dashboard outside
this change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` gains strict selection and default rules.
- `metric-storage` gains selectable compression and mixed-history guarantees.
- `agent-logging` gains the effective method in the storage lifecycle event.
- `project-documentation` gains configuration and measurement guidance.

## Impact

Version impact: minor

The optional YAML field is a compatible feature for agent 0.17.0.
The shared version advances from 0.16.0. Remove the field before using an
older strict parser. The existing Badger table formats, YAMA record
encodings, HTTP routes and JSON, CLI flags and metric semantics remain
compatible. The change touches agent configuration, startup, segmented
storage, tests and operator guidance. It introduces no new dependency,
dashboard behavior or service.
