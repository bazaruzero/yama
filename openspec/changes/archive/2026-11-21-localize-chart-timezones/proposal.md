## Why
Operators correlating database metrics with local logs need the same wall clock on their charts.

## What changes
Show browser-local hour and minute on the axis and local date, time and timezone on inspection. Reapply formatting to every refreshed panel.

## Impact and non-goals
Add a web-dashboard requirement. No API, configuration, storage, or Go module changes. Range controls and the refresh indicator are later features.
