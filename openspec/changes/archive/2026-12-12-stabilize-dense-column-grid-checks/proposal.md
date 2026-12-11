## Why

A dense column test can report a missing grid when a layout shift changes the sampled antialiasing row. Its open-space check can also pass on the edge of the filled band with every grid line hidden. Both results make it harder to catch real chart paint regressions.

## What Changes

- Measure grid paint across its physical pixel footprint at fixed coordinates.
- Sample an exposed grid line above the columns and exercise a hidden-grid control.
- Check omitted, half, zero and full opacity at device pixel ratios 1 and 2.

## Capabilities

The existing **Chart presentation and inspection** requirement in `web-dashboard` supplies the rendering contract.

## Non-Goals

- Chart renderer, layout and configuration changes.

## Impact

The dense column Playwright test uses the existing dashboard binary and browser fixture.
