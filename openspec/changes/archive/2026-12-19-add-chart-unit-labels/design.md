## Context

Both chart renderers share the panel presentation. A server response
can replace the panel body. A browser zoom or family filter can rebuild
the same content locally. The compact switch changes tick text and the
standalone page measures labels again on resize.

## Goals and non-goals

Give a chart one optional label that remains readable beside the plot.
Preserve unlabeled charts, numeric formatting, data and interaction rules.
Do not add unit inference, conversions or URL preferences.

## Decisions

1. Read a graph-level YAML node alongside other chart options. Keep the
   existing strict decode, name and format checks first. Reject any
   explicit `unit` on a table. On charts use the existing string check
   and trim surrounding whitespace. Missing and blank strings produce
   the empty default. Reject null and other types with `unit must be a
   string`. The existing safe error path identifies the file and graph
   or index without echoing the value.
2. Keep the text in the presentation layer. A narrow column beside the
   chart isolates it from variable-width ticks. Use escaped template
   text for server responses and plain DOM text for local redraws.
   Reuse the same styling in both views. Limit the column to the plot
   height and keep long text available in full. Do not repeat it on
   ticks or attach it to the measured values.
3. Reserve the column only for a configured chart with a Y axis. Keep
   the full height of the chart row and the width of the legend. Measure
   the remaining plot normally, including on standalone resize. Keep
   empty frames and error messages unchanged.

## Risks and trade-offs

- A narrower plot can affect screen coordinates and area smoothing.
  Check both views with real browser geometry, compact ticks, zoom and
  a resize. Preserve the existing pixel-based smoothing rules.
- Free text can resemble markup or be too long to fit. Render it as
  text, constrain it to one line and expose the full string on overflow.
- Refresh and local redraw can drop or repeat the label. Check the
  rendered count and placement after both paths, including recovery.

## Migration plan

Existing configurations require no edits. Upgrade yama-web before
setting `unit`, then restart it to load the file. Remove the field before
reverting to an older strict loader. No agent upgrade, new diagnostics,
background work, timeouts or shutdown changes are needed.

## Open questions

None.
