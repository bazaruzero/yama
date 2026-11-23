# Review series visibility

1. Open a panel containing several metrics. Click one legend chip. Only that line should remain, with its original color, a fitted vertical scale and min/max/current summary. Other names should stay visible as dimmed chips.
2. Ctrl+click another chip (Cmd+click on macOS) to add it. Modifier-click the first to remove it. Click the sole visible chip to restore all. Repeat with the All control.
3. Copy the filtered URL into a new tab and reload. Wait for an automatic refresh, then choose Off and Refresh now. Each should retain the selection and correct local timestamps.
4. Zoom the filtered chart and use Reset. The series selection should persist while the time range changes. Use Back and Forward and verify each view.
5. Try an unknown name in the panel's series URL fields. The panel should show all metrics and remain usable. Single-series panels should have no visibility controls.
6. Resize a panel containing many metrics to a narrow viewport. All and the chips should wrap without page overflow and hidden names should remain readable.

The URL uses one repeated `p.<panel>.series` value per selected metric. Removing the last metric restores all.

## Automated verification

Lint, Go tests, OpenSpec validation and the web build passed. Live Chrome checks covered isolate, both modifiers, both restore controls, sharing/history, only-visible upstream requests, color and scale stability, filtered zoom, paused/manual and automatic refresh, Moscow labels, error recovery, rapid clicks and focus retention. Chips wrapped at 390 pixels.
