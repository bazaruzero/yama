## Why

DBAs running multiple agents on a database host need predictable HTTP
ports that avoid common database and monitoring defaults. Today the
second sandbox agent uses the same port as the dashboard default. A
single convention also makes the examples usable with minimal configs.

## What Changes

- **BREAKING** Change the agent API and the dashboard's default agent
  destination from 8080 to 19260. Change the dashboard listener from
  8081 to 19269. Explicit valid addresses and ports keep their meaning.
- Recommend 19261–19268 for additional agents. Use 19260 and 19261 for
  the sandbox agents and move its dashboard from 8089 to 19269.
- Align templates, Quick Start, operating guides and log examples.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` adds the API listen default and override behavior.
- `ui-config` updates the listener, legacy and named agent defaults and
  displayed endpoint.
- `project-documentation` adds guidance on port selection and migration.

## Impact

Version impact: breaking

The baseline is 0.7.0. A YAML file with omitted settings can select
different endpoints after upgrade, so the 0.x policy gives 0.8.0 for
both programs. YAML keys, HTTP v1 routes and JSON, CLI flags, storage
and metric semantics stay unchanged. No dependency or data migration
is required. An unnamed dashboard's log identity follows its listen port.

**Upgrade warning.** Old clients can lose access. Before upgrading, pin
the current `api.listen`, `agent.port` or each `agents.<id>.port`, and
`ui.listen` to keep existing endpoints. To switch, update each listener
and its clients together, including proxies and firewall rules. Verify
the API and dashboard. Restore prior endpoints and client settings for
rollback.

## Non-goals

No automatic port selection, port restrictions, additional listeners,
changes to bind interfaces, PostgreSQL settings or sandbox launcher.
