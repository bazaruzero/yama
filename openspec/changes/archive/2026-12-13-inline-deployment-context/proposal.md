## Why

Operators need the database and agent identity in view as they work. On a desktop, the dashboard leaves most of the top row empty while the deployment panel pushes every chart down.

## What Changes

- Place the existing deployment panel between the linked logo and the two rows of actions when space permits.
- Place Last updated beneath the PostgreSQL address inside Metrics source on both pages. Remove the separate timestamp row above the charts.
- Keep the divider at the center of the panel. In the inline layout the panel occupies the available space between the outer elements.
- Keep a full-width fallback when space is limited. Preserve the compact phone layout, source errors and custom controls.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` changes the shared heading and the placement of deployment information.

## Impact

The affected files are the shared dashboard stylesheet, its template, header tests and README. The agent API, YAML, CLI flags, storage and runtime dependencies remain unchanged.

## Non-Goals

No changes to the agent directory, the information displayed, chart contents, connection handling or refresh behavior.
