## Why

A successful collection currently writes one INFO record per metric plus a
cycle record. DBAs need to see outages and scheduler pressure in a quiet
log, select query diagnostics deliberately and bound local log storage.

## What Changes

- Add optional agent identity, log levels, text and JSON outputs, rotation,
  incident grouping, slow-query and independent periodic collection reports.
- Distinguish failures of the active file from archive housekeeping failures.
- Prevent a second agent from starting with an occupied log destination,
  including during rotation and in append-only mode.
- Keep lock and age files beside their log with dot-prefixed names.
- Generate filenames from the agent identity, UTC date and daily sequence.
  Use the same log settings for both sandbox agents. Keep dashboard redirection.
- Document the policy for operators and require future changes to account for it.

## Capabilities

### New Capabilities

- `agent-logging` defines one policy across startup, collection, storage,
  HTTP and log maintenance. Existing domain specs do not cover this lifecycle.

### Modified Capabilities

- `agent-config` adds strict logging and identity settings and level-aware query diagnostics.
- `metric-collection` applies grouped failure and cancellation rules.
- `metric-storage` applies the same repeat policy to failed writes.
- `product-versioning` respects the agent threshold and includes build identity on startup failure.
- `project-documentation` supplies operator and contributor guidance.

## Impact

Version impact: minor

The baseline tests pass on 0.1.0. Optional settings and diagnostics are a
compatible feature targeting 0.2.0 for both binaries. Existing agent YAML
keeps stderr and needs no edit. CLI flags, HTTP routes and JSON, Badger
format, source IDs, schedules and measured values stay compatible. Operators
parsing the old free-form output need to switch to event fields. Use 0.2.0
or newer with the new keys. Give each agent in a shared directory a
distinct name. Replace the unreleased log.file key with log.dir and
optionally log.file_mask. Remove the new keys before rolling back.
No new dependencies or additional services are needed.

## Non-goals

No dashboard logging, live reload, retry/backoff changes, async log queue,
dashboard changes, new metric types or retention changes to metric history.
