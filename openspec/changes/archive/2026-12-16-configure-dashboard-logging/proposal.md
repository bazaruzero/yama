## Why

Operators run several YAMA agents and a shared dashboard. They need predictable
limits on disk use, a single writer per log and a way to diagnose missing
graphs without recording every refresh. The dashboard currently sends a few
messages to stderr and has no switch for its existing debug records.

## What Changes

- Add an optional dashboard identity and strict logging settings. Reuse
  the agent's synchronous output, file protection, rotation and retention.
- Scope safe diagnostics to the dashboard and configured agent. Group
  repeated failures and report observed recovery without new traffic.
- Send startup identity through the selected destination and level. Keep
  offline version output and startup failure context.
- Document the quiet defaults and switch the sandbox to managed files.

## Capabilities

### New Capabilities

None. Existing dashboard and product contracts cover this feature.

### Modified Capabilities

- `ui-config` adds optional identity, destination, mask and rotation settings.
- `web-dashboard` adds file ownership, lifecycle and request diagnostics.
- `product-versioning` changes the dashboard startup identity policy.
- `project-documentation` adds dashboard operations and contributor guidance.

## Impact

Version impact: minor

The committed 0.2.0 becomes 0.3.0 for an opt-in feature. Existing YAML
remains valid. Existing log consumers should update filters for structured
events. HTTP routes and JSON, CLI flags, Badger storage, metric semantics
and agent diagnostics stay compatible. No agent upgrade, new dependency or
external service is required. Changes cover the dashboard command, settings,
server, common logging helpers, documentation and sandbox.

## Non-goals

No SQL options, statistics, access log, browser changes, background probes,
new monitoring service or changes to agent logging behavior.
