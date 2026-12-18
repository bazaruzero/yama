## Why

A DBA comparing activity, waits and server role during a spike currently
needs to repeat a drag or edit several periods. Slight differences in the
endpoints can conceal a short event. A single gesture should let the DBA
inspect the same instants everywhere and return to the previous setup.
In the Agents directory, a generic status next to a database address
can also be mistaken for a database health check.

## What Changes

- A dashboard drag applies one temporary fixed window to every chart and
  table. Closed sections wait until opened. A standalone drag stays local.
- Keep original range choices, series, display preferences and cadence.
  Disable individual range changes during zoom. Offer a shared Reset in
  the header and on each chart. Allow a new dashboard period to end zoom.
- Preserve exact bounds on refresh, navigation, sharing and standalone
  links. Reuse complete verified chart samples independently per panel.
- On Agents, show **Agent status** immediately after **Agent endpoint**
  and put **Metrics source** last. Keep the existing health checks.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` changes drag scope, range precedence, controls, restoration,
  link behavior, the effective window for summaries and calendar changes,
  and the labels and order of directory columns.

## Non-goals

No cross-tab coordination, category-specific modes, new gestures, synchronized
hover, collection or storage changes, or eager history for closed sections.

## Impact

Version impact: minor

The baseline `make test` passed at 0.8.0. Target 0.9.0 for both binaries.
This compatible feature adds optional dashboard URL fields. Existing links,
HTTP routes and agent JSON, YAML, CLI flags, storage and metric semantics
stay compatible. Only the embedded dashboard, tests and guides need changes.
There are no new dependencies or additional agent version requirements.
Diagnostics stay unchanged in both programs. Use existing source-bound reads,
request timeouts, cancellation and incident policies.
