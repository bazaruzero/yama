## Why

A legend can take almost as much vertical space as the plot. Seven Wait Events categories already occupy four rows. Operators need room to scan the dashboard and an aligned view of statistics when investigating one chart.

## What Changes

- Start each nonempty dashboard legend collapsed, including single metrics. Use a thin divider with a single centered chevron, with no visible label or count.
- Expand a compact table under the plot. Keep it visible on a standalone chart without a divider.
- Preserve independent panel choices through polling, redraws and range changes within a page. Keep the existing series controls and recovery actions available.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` gains per-panel legend disclosure and a shared layout for comparing series.

## Impact

The change affects embedded WebUI assets, dashboard browser tests and the README. Existing chart data, summary arithmetic, agent requests, URL conventions and YAML settings remain compatible. No new dependency or data migration is needed.
