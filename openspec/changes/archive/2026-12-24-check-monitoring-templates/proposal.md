## Why

A mismatched graph or result alias can be discovered late in a dashboard
deployment. A DBA needs an offline check while editing and a separate
way to verify actual SQL on a designated PostgreSQL fixture without
running another collector or changing history.

## What Changes

- Add offline and explicitly requested read-only fixture checks to yama.
- Cross-check one agent's declared PostgreSQL outputs against graph inputs,
  supported units, type and shape contracts using the existing loaders.
- Report eligible execution, filtered jobs and failures with safe context.
  Document the editing, validation, deployment and rollback sequence.

## Non-Goals

No automatic connections in offline mode, SQL parsing, untrusted SQL
sandbox, implicit credential import, new service, configuration watcher,
hot reload, storage migration or automatic change to active settings.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` — add two explicit check modes and graph path selection.
- `ui-config` — match graph references to real declared agent outputs.
- `metric-collection` — verify eligible queries once inside read-only transactions.
- `agent-logging` — define safe one-shot check reports.
- `project-documentation` — provide editing, testing and rollback instructions.

## Impact

Version impact: minor

The flags are additive. Existing service invocations, YAML documents,
HTTP and JSON, on-disk formats and collection semantics stay unchanged.
These checks use existing templates and require no database or storage
migration. Use trusted queries and a separate fixture for live validation. The shared version advances from 0.30.0 to 0.31.0.
No new third-party dependency is needed.
