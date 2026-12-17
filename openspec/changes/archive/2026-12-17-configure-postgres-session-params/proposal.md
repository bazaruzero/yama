## Why

DBAs need to control the cost and transaction defaults of monitoring
queries independently of other clients. A misspelled or forbidden
setting must be visible before the first metric runs, including when
PostgreSQL only becomes reachable after startup.

## What Changes

- **BREAKING** Move `postgres.application_name` to
  `postgres.session_params.application_name` without an alias.
- Support arbitrary session settings on every physical connection. Keep
  the application name fallback and inherit other omitted parameters.
- Stop on a confirmed invalid setting with the configuration file and
  field. Preserve temporary outage handling, login protection and privacy.
- Show three active settings in the example and both sandboxes, plus
  five commented examples in the template.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` modifies the agent file and adds session parameter rules.
- `metric-collection` adds session initialization and refusal handling.
- `agent-logging` adds safe session initialization diagnostics.
- `project-documentation` adds operator guidance and shipped settings.

## Impact

Version impact: breaking

The YAML migration takes both binaries from 0.4.0 to 0.5.0 under the
0.x policy. Move any old name under session_params before upgrading,
restart the agent and check the startup log. To downgrade, remove the
mapping and restore the former field if needed. HTTP routes and JSON,
CLI flags, disk format, source identity and metric contracts stay the
same. Session choices can affect query execution. No new dependencies
or dashboard diagnostics are needed.

## Non-goals

No per-metric settings, hot reload, server configuration edits, extra
connection pool, arbitrary initialization SQL or changes to scheduling.
