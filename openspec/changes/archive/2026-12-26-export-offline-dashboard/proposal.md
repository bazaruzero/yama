## Why

A DBA needs to share an incident with a colleague who cannot reach the
installation. A live dashboard link depends on access and retained data.
The screen alone loses hidden series, table history and short spikes.

## What Changes

- Open a separate Custom-style range editor from the first icon in the
  agent dashboard action group, a download arrow.
  Initialize it with the applied period. Its Export button downloads one
  interactive HTML report named for the agent and edited range with
  no confirmation or warning.
- Capture all configured panels, table histories and original chart detail
  over one fixed interval, regardless of disclosure or series visibility.
- Embed the reader, Go chart calculations, assets and data in the file.
  Show the verified PostgreSQL endpoint and database next to the agent.
  Group export time and both periods below the report header. Support
  inspection, synchronized subranges, Reset and history from disk.

## Non-goals

Exclude self-monitoring, other agents, live polling inside reports, PDF,
scheduled generation, persistent report storage and separate panel exports.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` adds an explicit export operation and offline investigation.
- `project-documentation` adds operating, building and checking reports.

## Impact

Version impact: minor

From 0.36.0 to 0.37.0 for both programs. Add a dashboard-only download
route. Existing HTTP routes and JSON, agent API, YAML, flags, storage and
metric semantics stay compatible. Use existing capabilities of the selected
agent, including history for tables. No agent upgrade for supported panels.
Build the embedded browser module using the existing Go toolchain. No
new Go modules, services or installed reader. Keep existing request
diagnostics and data exclusions for both programs.
