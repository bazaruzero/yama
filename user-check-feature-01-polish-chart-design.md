# Review feature 01 in the dashboard

Run yama-web with a graph containing one metric collected every ten seconds and another graph containing multiple metrics. Allow an hour of history for the dense-chart check. Open the dashboard at the configured listen address with the refresh interval set to ten seconds.

1. Inspect the dense chart. Look for a continuous curve with a translucent fill, faint horizontal grid lines and rounded value ticks. Compare a peak and a trough with the values in the hover tooltip.
2. Move the pointer between samples, then hold it still for two refresh intervals. The nearest reading should show a UTC timestamp and value. The crosshair and tooltip should remain visible through refresh. Move outside the plot and check that they clear.
3. Inspect a multi-series graph. Each line should remain visible where fills overlap. Compare the colors with the chips, including a graph whose first configured metric has no readings. The other metrics should retain their configured colors.
4. Resize from a wide desktop window to a narrow phone viewport. Check the panel layout, legend wrapping and tooltip placement near the plot edges. Single-series chips should show minimum, maximum and current values.
5. Open the browser's Network panel and reload. Chart updates and static assets should come from yama-web. Inspect a reading in the accessibility tree.

## Scope

For a newly started collector, inspect a graph with readings only in the last few minutes. The full hour should remain visible, with an indication that earlier samples are unavailable. Check that the latest session count stands out in the legend, whole counts have no decimal suffix, and the legend sits close to the time axis.

Timestamps use UTC. Range selection, refresh controls, zoom and interactive legend selection belong to later features.

## Automated verification

- `make lint`, `make test` and `openspec validate --all --json` passed. OpenSpec validated six capabilities and the active change.
- Chrome exercised the real dashboard with a local fixture serving 360 samples per series. Both the single-series and two-series panels rendered their expected curves and gradients. All requests stayed on the dashboard origin.
- During a ten-second poll, the SVG changed and the stationary pointer's reading advanced by ten seconds. The panel persisted, and the chart and tooltip stayed visible in every sampled animation frame.
- Chrome showed two columns at 1440 pixels and one at 390 pixels without page overflow.
- The deterministic 360-sample rendering test measured 106,134 uncompressed bytes, compared with 87,234 before the change.
