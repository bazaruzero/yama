## Why

DBAs need to move among dozens of PostgreSQL servers from one yama-web instance. Separate frontends duplicate administration. A shared list should expose agent outages and let an operator open a specific dashboard without mixing readings across servers.

## What Changes

- Serve the approved grouped agent table at the bare root, including in single-agent deployments. Show configured addresses immediately, update health and verified source asynchronously, and retain the last successful discovery through outages.
- Support a named agents map, optional metadata, per-agent deadlines and graph files, and independent directory timing. Keep legacy configuration and parameterized links usable.
- Give dashboards, chart tabs and fragments explicit agent paths. Link the YAMA logo to the directory everywhere, highlight it on hover and keyboard focus, and use a compact Y tab icon.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ui-config` extends strict system configuration and resolves named agent endpoints and graph files.
- `web-dashboard` changes the entry route and shared heading, adds directory interactions and health checks, and scopes dashboards and links.

## Non-goals

No PostgreSQL health query, agent discovery outside configuration, metric aggregation, new authentication layer, historical source browser, agent API, collection or storage change.

## Impact

The bare root intentionally changes from a dashboard to a directory. Existing parameterized bookmarks can select a target. New YAML settings require the updated frontend. Existing command-line flags, graph syntax and agent protocol remain unchanged. Changes cover cmd/yama-web, internal/web, tests, example configuration and README. No dependencies are added.
