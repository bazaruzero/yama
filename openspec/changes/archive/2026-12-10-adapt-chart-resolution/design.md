## Context

The Go web server fetches named series through `SourcePoints` and dynamic families through `DynamicHistory`. It produces the SVG, inspection metadata and optional original-sample coverage. Browser scripts can redraw from verified coverage. The current `decimate` and `reduceStack` choose original points with different rules. Frequent changes in a stack can exhaust its required points and replace the plot with a message. The installed API already supplies the values needed for UI-side means.

## Goals / Non-Goals

Display every valid time series in its configured shape at a resolution suited to the selected data. Keep raw detail through the raised budgets and calculate means when either is exceeded. Support the same interaction on dashboard and standalone panels. Extrema features, rate conversion, new YAML fields and agent-side rollups or endpoints are outside this design.

## Decisions

### 1. One decision per visible panel

Use inclusive maxima of **3,000 time positions** and **48,000 observed values** across the panel. Clip to the exact source-proven bounds and apply visibility before counting. For named series count the union of recorded timestamps. For a dynamic family count the verified snapshot instants, including snapshots needed to represent gaps, and the observations of selected categories. Count a measured zero once. An empty or fully filtered panel uses its established state.

Draw all originals when both counts fit. Otherwise choose interval mode for the entire panel. Each chart uses this rule regardless of history duration, render type, gauge or counter level. A selection containing more than 48,000 distinct visible series with observations cannot fit one value each even in a single interval. For that mathematical limit, retain the selection controls and ask the operator to select fewer series. Never drop identities to manufacture a fit.

### 2. Equal time intervals with bounded drawing work

Anchor a shared grid at the requested start in UTC. Pick the smallest width from `1, 2, 5 × 10^k` seconds (down to one nanosecond) that covers the duration in at most 3,000 intervals. Each interval includes its start and excludes its end, except the final interval includes the exact requested end. Clip its right edge. Use integer time arithmetic. The same fixed selection always recreates the same grid.

Accumulate by interval and exact series identity. If the count of occupied (interval, identity) pairs would exceed 48,000, double the width, merging adjacent intervals, until it fits. Use actual occupancy so sparse or hidden series do not force needless compression. Grids remain nested when the width doubles. Budgeting positions includes empty intervals even though gaps add no observations. A six-hour window with 4,320 five-second timestamps and three readings per timestamp gives a ten-second width, 2,160 positions and 6,480 plotted means.

Use a mergeable, overflow-resistant mean accumulator with an observation count for each series and interval. Count explicit zeros. Skip missing values. Merge using observation counts and unrounded numeric values. A counter uses its recorded numeric level and unit. Accumulate range means independently from original samples. Use binary scaling and compensated summation for both calculations and in the browser's raw redraw so the same readings give the same legend mean. Raw stack validation still examines individual visible readings, shared-time totals and dynamic base types. A stack of valid interval means also needs a finite drawn total. In a stack each layer represents the mean of that category's observed samples, which can have different counts.

### 3. Draw and inspect the selected representation

Keep the named order, dynamic ranking with its existing tie-breaker, colors, thresholds, transparency and chart type. Use the original value at its timestamp in raw mode. In interval mode place line vertices at the midpoint of each clipped interval, draw columns within the interval span, and let stacked areas cover that span. Anchor bar inspection to the actual start and end even at narrow widths. Break line or area runs at empty intervals for the series. A recorded zero still participates in inspection. Fit the scale to the visible marks or stack totals with the established baseline, headroom and thresholds. The legend uses raw range statistics in both modes.

Label interval inspection as an average and give its actual bounds in the viewer's time zone (UTC fallback). Expose the same interval meaning through accessible chart text. Never encode an interval midpoint as a raw measurement. When showing raw data use the existing timestamp and value inspection behavior. An empty interval owns its span and cannot display a neighboring mean.

### 4. Use the web layer and verified samples for zoom

The Go frontend makes the raw/mean decision before rendering and before encoding optional browser coverage. Include raw coverage only when the encoded originals also fit the two panel-wide budgets. Only original readings for the correct source, panel, visible selection and inclusive bounds can establish completeness. A raw visible dynamic selection may have more hidden observations than fit in the all-category cache. Draw the raw selection and allow the zoom to fetch. Interval inspection data is ineligible as local source coverage.

On drag, reuse a complete verified cache for the selected subwindow, otherwise request exactly that subwindow through the existing web fragment. Recount and render the selected window at its own resolution. Reset, Back, polling Off, freshness, source transitions and stale-response suppression continue through their established paths. Use the same budget semantics in the Go encoders and the JS validators, including named stacks whose series are sampled at different times. The browser receives bounded plotted data. The existing JS raw renderer only needs to draw a complete selection within budget. Fall back to the frontend if local coverage or budget metadata cannot support it.

### 5. Read valid dynamic history within the existing transport limits

Use one ordinary source-bound read per selected named series. For a dynamic family, first request its full window. Only a source-verified `422 dynamic_range_too_large` triggers splitting. Divide inclusive `[a,b]` at a nanosecond midpoint into `[a,m]` and `[m+1ns,b]`. Visit children sequentially, oldest first. Group all results against the original requested grid. One original reading belongs to one chunk and one interval, including at exact boundaries.

Hold one existing frontend history admission slot and one original request deadline across discovery of child ranges, retrieval, validation and rendering. Verify each successful chunk's source, family, order, bounds and snapshot limits before consuming it. Carry the observed base type, category identities and last successful snapshot across chunks. Apply the installed per-response bounds of 100,000 snapshots, 500,000 observations, 512 distinct identities and 32 MiB of JSON to each response. An assembled range may include more across disjoint chunks. Keep their original identities in the legend. If an all-category browser cache exceeds its supported identity or sample bounds, omit that cache and fetch on zoom. Release each chunk after folding it into the raw buffer or accumulators. Discard staged results on an unsplittable refusal, timeout, cancellation, busy/invalid response or source change. Preserve the existing panel-local failure and global source-conflict behavior. Chunking trades more requests for the ability to render wide histories using the installed agent.

## Risks / Trade-offs

- Up to three times as many original marks and inspection targets can reach a browser. Measure SVG and coverage bytes, DOM elements, render time and allocations at the exact limits during Apply. Exercise inspection and zoom in a real browser on a dense panel.
- Web averaging reduces browser payload for dense histories. Reading source data still costs agent I/O, network and frontend CPU/memory. Use one accumulator per occupied cell, coarsen as needed, and bound per-request work by the existing deadlines. Account for distinct legend entries separately from plotted marks when measuring memory use. Never display a successful prefix as a complete chart.
- Short-lived changes can blend into the interval mean. Exact zoom and labeled intervals give the operator access to source values. A rolling range moves the grid with its start. A fixed URL or Reset to fixed bounds reproduces the grouping for the same history.

## Migration Plan

Deploy the web binary with its matching embedded assets. Existing collection, historical data, API and graph definitions can serve it directly. Roll back by restoring the previous web binary.

## Open Questions

Implementation verification will measure rendering and inspection costs at 3,000 positions and 48,000 values, including a seven-day read. The acceptance budgets and raw-to-mean transitions are fixed by this change.
