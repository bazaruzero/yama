## Why

The directory dedicates two extra rows to controls and a redundant total. An operator browsing many agents can see more groups if the controls share the header with the logo.

## What Changes

- Place the search, selectors, counted status buttons, expansion action and Refresh in a single compact toolbar at wide desktop sizes. Keep conditional reset controls and responsive sorting available.
- Put Last check immediately below the Web UI address. Remove the next-check text, progress ring and overall agent and group count above the sections.
- Keep the browser's automatic health checks, completion time, manual refresh, per-group totals and availability feedback.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` updates the grouped agent directory and the presentation of agent availability checks.

## Impact

The directory template, its embedded CSS and JavaScript, browser regression tests and README change. No changes to the agent API, YAML format, CLI, storage or dependencies.

## Non-Goals

Leave the metrics dashboard, standalone chart, table columns, source discovery, backend limits and group disclosure rules unchanged.
