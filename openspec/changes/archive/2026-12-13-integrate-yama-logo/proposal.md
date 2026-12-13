## Why

A DBA opening a graph in a separate tab should recognize YAMA and be able to read its full name. Aligning the header controls with the visible bottom of the logo avoids a gap above the deployment information.

## What Changes

- Show the approved coffee-brown mountain and single-line name with a copper sun above the metrics and standalone charts.
- Reduce the logo height to 68 px and arrange two rows of controls beside it. Pair Dashboard range with Show All and Auto-refresh with Refresh.
- Keep one SVG master and transparent PNGs of the same design in `logo/`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` gains a shared visual identity requirement and updates the category button placement.

## Impact

The web binary embeds the SVG. No new dependencies, agent API changes, YAML keys, CLI flags or storage changes.

## Non-goals

Keep tab titles, navigation, favicon and graph behavior unchanged.
