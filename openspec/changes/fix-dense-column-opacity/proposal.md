## Why

On wide time selections, a dense band of columns can look translucent even at `transparency: 100`. The horizontal grid shows through and familiar series colors look washed out. A DBA should see the configured color at the widest useful range and still be able to investigate the original readings.

## What changes

Apply full opacity to the painted pixels of dense columns at `transparency: 100`. Keep the natural spacing on zoomed-in columns. A visible gap in observations continues to expose the background or lower stack segments. Apply the same rule to both dashboard and standalone views for original readings and interval means.

## Capabilities

- Modified `web-dashboard`, **Chart presentation and inspection**.

## Impact

The change affects the column layer in browser rendering, the corresponding server and browser SVG markup, user documentation and browser regression checks. The current graph setting initiates it.

## Non-goals

Data collection, API, storage, interval selection and arithmetic, graph configuration format, and line or area styling.
