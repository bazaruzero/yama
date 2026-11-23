# Review chart zoom

1. Open a panel with at least an hour of readings. Drag horizontally over a fifteen-minute interval inside its plot. Confirm only that panel redraws, Panel range says Fixed period, Reset appears and the URL contains its from/to values.
2. Hover over the zoomed chart and compare local timestamps with its UTC data attributes. Wait for a poll or press Refresh now. The bounds should remain fixed.
3. Zoom again. Reset should return to the range before the first zoom. Try this with a panel-specific preset, then with an inherited dashboard range. Reload the zoomed URL and try Reset again.
4. Use browser Back and Forward and copy the URL into another tab. Check that each view reproduces its selected period. Choose a preset to resume a sliding range.
5. Try a click, a drag of fewer than eight pixels, a release outside the plot and Escape during selection. None should change the URL. Drag while auto-refresh is due and check that the selection surface stays in place until release.
6. If second-resolution data is available, start at 24 hours and select approximately five minutes. The selected plot should contain about 300 inspectable readings and use the selected period's vertical scale.

Zoom uses desktop mouse gestures. Touch/pinch input is outside this feature.

## Automated verification

Lint, Go tests, build and OpenSpec validation passed. Chrome checked actual forward/reverse mouse drags, tiny and outside releases, nested zoom, Reset after reload, browser history, fixed polling and local-time labels. A day view with 1,000 rendered samples drilled to a five-minute window containing all 300 second-resolution readings. The 390-pixel layout retained themed controls without overflow.
