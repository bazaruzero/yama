## Why

PostgreSQL statistics such as committed and rolled-back transactions are stored as cumulative counters. A DBA investigating load needs the activity per second to locate changes during a selected period. Two panels can show the same history as totals and rates.

## What Changes

- Add optional graph-level `rate` in `graphs.yaml`, defaulting to `false`. With `true`, treat each named series selected by the DBA as a counter.
- In `yama-web`, compute rates from consecutive readings inside the panel range. Interpret a decrease as a reset and resume from the new baseline.
- Apply rates to line and column plots, inspection, summaries, and thresholds. Use the existing graph controls and resolution rules.

## Capabilities

### Modified Capabilities

- `ui-config` defines the scope and local validation of `rate`.
- `web-dashboard` specifies counter-rate calculation, inspection, and zoom. The existing interval means requirement covers rates in dense views.

## Impact

The frontend consumes the existing source-bound read-only metric API and persisted history. The setting is opt-in and applies independently per graph. Deployment uses an updated `yama-web` binary and the usual graph file.

## Non-goals

Automatic metric type discovery, signed gauge derivatives, dynamic family rates, and automatic estimation across resets.
