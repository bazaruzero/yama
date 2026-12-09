## Why

Wait categories can appear and disappear while an operator investigates a range. Repeated missing-reading labels occupy space in the legend and make the category names and useful statistics harder to scan.

## What Changes

- Display a current dynamic category value only when the latest successful snapshot includes that category.
- Keep each category's name, color, control, and range summaries available throughout the selected range.
- Apply the same behavior to areas and columns on the dashboard, in focused charts, and after server or local redraws.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` specifies how dynamic legends display absent latest readings.

## Non-goals

Data collection, API changes, and graph configuration are outside this change.

## Impact

The dynamic legend in the frontend's Go and embedded browser renderers gains conditional current-value display. Regression fixtures and the README describe that behavior.
