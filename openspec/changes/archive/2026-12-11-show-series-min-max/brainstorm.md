# Comparing named series over the selected period

The operator opened Transaction Rate and Wait Event Types. Both graphs showed current values and means for several series, but every Min and Max cell was empty. Requiring isolation makes comparing the ranges of several series impractical.

## Why do the cells have no readings?

The existing server legend and the local zoom renderer both restrict extrema to a single visible named series. The five-column legend exposes that older rule with dashes. Neither the counter samples nor the wait counts are missing. Dynamic families already report extrema per category.

## What should the columns measure?

Use each visible series' observations within the effective selection. A stacked column's height describes a total and a display interval can smooth a spike. Neither is a substitute for a series' own minimum and maximum. Transaction rates use valid per-second values, so resets do not create negative minima. A real zero counts even if the segment has no height.

Keep the existing hidden and empty row behavior. Extend the same calculation used for a single visible series to every visible series with values, both on the server and during browser-local zoom. No extra data request or configuration option is needed.

## How should Mean behave?

Check all three statistics together. Mean already uses the arithmetic average of the series' available readings or valid rates, including measured zeros. Preserve that definition and verify it for the same time window as Min and Max in both renderers.
