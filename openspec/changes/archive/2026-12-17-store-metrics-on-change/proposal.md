## Why

DBAs need to retain infrequent changes such as a PostgreSQL promotion or
version upgrade. Repeated measurements currently consume space and obscure
when the value first appeared. The most recent change can also predate a
dashboard's entire time window.

## What Changes

- Accept scalar `text` and an optional per-definition `changes_only` boolean
  that defaults to false. Keep the polling schedule unchanged.
- When enabled, save only transitions for each scalar or multi child and
  each complete dynamic snapshot. Use the last durable reading for this
  source across restarts. Preserve its timestamp on equality.
- Add `GET /api/v1/metrics/{name}/latest` for typed scalar and multi-child
  readings with an optional inclusive `to` cutoff for historical state.
- Expose stored text samples via `/data?type=text` using the existing time
  bounds. Keep numeric ranges intact by default.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` extends metric definitions and validation.
- `metric-collection` adds text results and clarifies successful unchanged polls.
- `metric-storage` extends source-scoped persistence, equality and latest reads.
- `metric-api` adds historical state and opt-in text ranges.
- `project-documentation` adds operating examples and upgrade guidance.

## Impact

Version impact: minor

The clean baseline on `main` passes `make test`. Advance both programs
from 0.5.1 to 0.6.0. Agent 0.6.0 adds optional YAML settings, a read-only
v1 route, an optional text view and a separate text record kind. Existing
clients can keep their requests and response formats. Command flags,
stored numeric and snapshot encodings, and default measurement semantics
remain compatible. No new dependencies. Existing agent event, recovery,
statistics and dashboard logging contracts remain in effect.

## Non-goals

No dashboard table, mixed-type multi rows, dynamic latest route, inferred
samples, new retention policy or synthetic heartbeat.
