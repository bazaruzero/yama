# Keep chart diagnostics available without extra rows

The DBA saw a healthy Database Size chart with two lines of status text
above the legend. The neighboring Transaction Rate panel carried an
unconditional warning above its plot. The screen filled with notices
when polling was healthy and neighboring panels no longer aligned.

## Approaches

Removing the bindings would lose visibility into incomplete measurements.
Shortening the same labels would still move the plot and the legend.
The maintainer chose contextual help and compact attention indicators
beside the title. Keep healthy detail quiet. Explain a limitation of
stored totals alongside the graph description. Put a confirmed reason
like disabled checksums where the empty graph would otherwise be.

Use the existing information popover and a single fixed-size trigger
per panel that can change shape with severity. This implementation
choice makes warnings discoverable without introducing another row.
Keep the ranking rule in the same popover so it also cannot push the
legend down. Leave ordinary chart interactions, alarms from the agent,
inspection, zoom and table details intact.

Only confirmed data from the selected range can establish status or
omissions. Preserve the opening uncertainty even when the first recorded
count is zero. Distinguish problems with data from static caveats. Retain
valid observations on subsequent failures. Never expose raw status values.
Test with a healthy pair of charts like the screenshot and with adverse
cases in the dashboard and standalone view.

Start from `1b8cd1a05dfffc19b691ac04a1da7db5b81b3a72` in the existing main checkout. The
maintainer authorized this change to continue through verification, archive
and one local commit without a separate approval pause. Keep the working
PostgreSQL template separate from tracked files.
