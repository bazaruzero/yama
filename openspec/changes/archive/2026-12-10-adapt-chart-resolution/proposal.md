## Why

A DBA can lose a chart simply by selecting a longer period of valid history. Wait Event Types can exhaust the stack's drawing budget even at three hours when values frequently cross zero. Every time-series panel needs to show the selected window at a usable resolution and recover the original measurements when the operator zooms in.

## What Changes

- Apply automatic detail selection to named lines, single and adjacent columns, named stacked columns, and dynamic stacked areas and columns on the dashboard and in a standalone chart.
- Triple the drawing limits from 1,000 time positions and 16,000 values to 3,000 and 48,000. Count distinct positions and actual visible readings across the panel. At or below both limits draw raw samples. Crossing either limit switches the existing chart to equal-duration intervals with one arithmetic mean per observed series or category.
- Show interval bounds and the mean in the existing inspection UI. Preserve gaps, measured zeros, series identities and the original-data range legend. Re-evaluate the limits on every range or selection change and use exact source measurements for raw zoom.
- Calculate means in `yama-web`. Use the existing raw agent endpoints, including smaller source-verified dynamic requests when the agent refuses the full response for size.

## Non-Goals

Extrema overlays, counter rates, permanent rollups and per-graph opt-ins are outside this change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` defines chart resolution, interval inspection, source-bound retrieval and zoom across graph types.

## Impact

The change affects the web renderer, browser inspection and local zoom. The existing agent API, storage format and graph configuration support this behavior. Deploy the updated `yama-web` binary to enable it for existing panels. Raw history transfer and rendering cost at the threefold limits are part of implementation verification.
