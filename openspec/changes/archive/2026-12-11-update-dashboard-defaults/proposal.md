## Why

DBAs opening the dashboard to check recent PostgreSQL activity currently have to shorten the displayed history and increase the refresh cadence manually. The first view should already show recent activity and update frequently.

## What Changes

- Select the existing **Last 15m** preset when the dashboard has no valid range selection.
- Use **5s** as the automatic refresh cadence when neither the URL nor the frontend config specifies a valid cadence.
- Align the bundled example and sandbox frontend configs with the new default.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` uses a rolling 15-minute fallback and honors explicit URL selections.
- `ui-config` uses a five-second fallback when `refresh.interval` is omitted.

## Impact

Affects `yama-web` startup and panel requests, the bundled frontend configs, and the operator documentation. Existing YAML fields and valid URLs remain compatible.

## Non-goals

Agent collection, agent API defaults, storage, and additions to the range or cadence menus are outside this change.
