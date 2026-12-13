## Context

Both views render the same heading in `internal/web/server/templates/dashboard.tmpl`. A standalone chart must leave room for its legend and time controls.

## Goals and non-goals

Use the single approved YAMA logo in both views. Keep the accessible heading, source icon, tab titles and chart controls. No external file installation or new runtime dependency.

## Decisions

- Match the ridge and name to the dashboard text color `#493B30` and the sun to the accent `#C56D3A`. The SVG carries both fills so standalone use and all PNG exports retain the same palette.

- Use `logo/yama.svg` as both the reusable master and the only embedded logo. Serve it at `/static/yama.svg`. Version the asset references to avoid stale browser caches.
- Crop the SVG viewport to the approved artwork bounds (94, 71) through (1346, 585). This leaves the paths unchanged and makes the visible bottom edge coincide with the image box. The name spans the full width of the ridge. Supply transparent PNGs including the standard 68 px and double-density 136 px heights.
- Two 30 px control rows and an 8 px gap match a 68 px standard logo. Use equal widths within the selector and button columns. Keep the lower row aligned with the lettering and leave 8 px above the deployment information on desktop.
- Put Dashboard range and the optional Show All or Hide All action in the first row, Auto-refresh and Refresh in the second. Use the same order for keyboard navigation. Allow a separate interval editor and feedback when needed. Keep the controls below the logo on narrow phones. Preserve the standalone view without a category button.
- In standalone charts, use 48 px on screens up to 640 px wide and tall, or on desktops at least 901 px wide and under 750 px tall with ten or more legend rows, including the column header when present. Use the compact layout for long legends at desktop heights below 900 px to leave space for the time picker. Below 750 px in that desktop layout, reduce vertical padding, the gap between control rows and the minimum plot allocation so the legend fits with the picker open.

## Risks and trade-offs

The small size sacrifices text legibility. Keep the accessible name even if the image cannot load. A missing SVG should fail the build. An unavailable agent should still leave the logo visible.

## Migration

Rebuild and restart `yama-web`, then reload the page. Reverting the binary restores the old heading.
