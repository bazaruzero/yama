## Context

The agent stores text and numbers under separate source-scoped prefixes.
Latest reads already find the correct state through an inclusive cutoff.
The dashboard requests only visible panels. Its numeric graphs have
their own zoom, selection, legend and redraw logic. See [brainstorm](brainstorm.md)
for the DBA's choices and alternatives.

## Goals / Non-Goals

Let operators compare current and historical PostgreSQL state in the
existing dashboard and inspect any recorded value on demand. Preserve
source isolation and bound each history page independently of the time
span. Keep existing chart behavior, collector and disk format intact.
Exclude dynamic rows, chart aliases, rates, event coloring and new probes.

## Decisions

### Configuration

Validate the graph format first in the existing strict dashboard loader.
Omitted format and explicit `chart` use existing validation. A table uses
the usual name, description, category and ordered metric references.
Accept an optional trimmed nonblank `display_name` on an object in a
metric list, including a one-item list. Keep original names for selection,
lookups, logging and fallback. Reject aliases on charts, family tables and
any explicit chart-only settings on tables, including metric colors.
Preserve duplicate-name checks, identify file, panel and invalid field at
startup and avoid network validation. The list form avoids a second
top-level alias syntax.

### Panels above categories

Keep the existing trimmed, case-sensitive category string. Accept YAML
Boolean `false` as a separate flag on a graph. Preserve the string
`"false"` and `no` as category names. Reject Boolean `true`, null and
other invalid types. Place ungrouped panels in a heading-free grid in
file order before the disclosures. Preserve all other panel ordering.
Share panel markup, responsive sizing and row alignment. Render no empty
grid, disclosure or bulk control. Keep standalone panels independent.

Serve source-checked links and controls in the initial HTML. Start
visible panel reads once through the normal fragment path when the
dashboard initializes, including with polling off or no categories.
Closed sections stay lazy. Show All and Hide All affect only disclosures.
Keep the visible grid in range changes, refresh, request feedback, source
invalidation and freshness calculations. Table history remains on demand.
No new agent requests for hidden panels or new diagnostics in either binary.

### Window and pagination

Use one verified source and one UTC end for all rows of a panel. Use
`/latest?to=...` for each row, including rolling ranges. Accept only a
source-matched no-value 404 as missing. Distinguish failures from absent
readings and keep healthy rows usable. Partial failure cannot advance
the last complete panel update. A conflict invalidates the entire view.

Add `GET /api/v1/metrics/{name}/history` with required `from` and `to`,
optional `source` and optional `cursor`. Return JSON fields `at_start`,
`at_end` (nullable latest-shaped readings), `records` (array) and
`next` (opaque continuation string, empty at the end). Use the same
Badger read transaction for both endpoints and the page. Seek backwards
in both scalar prefixes, merge by descending time and break ties by
newest write first. Preserve both kinds on a tie after the start.
Include each record in (from, to] once. A reading exactly at the start
appears as the opening state. Return up to 25 records, with at most one
lookahead. A cursor identifies a timestamp and kind so ties spanning a
page cannot lose an observation. No offset scans, global count, synthetic
points, averaging or client-side download of the whole window.

Use the existing 30 second agent history deadline, request cancellation
and 32 MiB encoded response ceiling. Use bounded encoding during iteration
and discard partial responses. Keep the dashboard's existing upstream
timeout. Verify source, timestamps, scalar types, JSON structure and
limits on the server. Keep all browser requests same-origin. Validate
the panel and configured metric membership before contacting the agent.
Never accept a destination from the browser.

### Presentation and lifecycle

Use the existing dashboard and standalone panel handlers. Render escaped
plain text and preserve original whitespace and empty strings. Show a
neutral empty-string indicator distinct from a dash. Keep values black.
Use browser-local dates and times with precise UTC instants in transport.
Use a full row in normal YAML order. Align chart headers by actual row
and fit the panel to the rendered rows. Keep the height of a responsive
chart with a closed legend as the dashboard limit. Standalone tables may
use the available viewport. Preserve a usable scrolling region under
wrapped titles and controls using the measured panel header height.
CSS sizes the panel to its content, so wrapping and revealing a long
value update the height without counting rows or estimating row sizes.
Keep the sticky header and scroll only excess rows.
Prefer a right drawer to inline expansion to avoid moving other panels.

Keep a single accessible drawer outside the swappable panel bodies.
Copy the selected panel's rendered bounds and source on activation.
Render the full opening and closing readings and a scrollable page.
Keep a stack of cursors for Newer, request Older only with a continuation
and update the visible page only on success. Discard superseded or closed
requests. Refresh may replace the table behind the drawer. Restore focus
to the corresponding current trigger and retain table scroll positions.
Dismiss stale history during navigation or source invalidation. Fresh
opens use fresh bounds. A fixed period freezes time selection, without a
long-running storage transaction between requests.

### Diagnostics

Reuse `metric_read_failed` in agent component `api` for genuine storage
or invalid stored-value failures. No collector, retry or statistics changes.
Use dashboard component `agent` with operations `latest` and `history`
through the existing observer. Preserve DEBUG duration_ms, ERROR incident
and one-minute repeats, and INFO subsequent recovery. Use safe configured
agent, graph and metric identifiers. Exclude aliases, values, request
arguments, cursors, raw errors and SQL. Neither expected absence nor
cancellation or verified source changes imply a failed agent.

## Risks / Trade-offs

- Very large strings can exceed the page limit. Fail the page explicitly
  and show a safe error. Never display a partial page as complete.
- A 0.6.0 agent can serve the summary but lacks the history route.
  Keep the overview usable and explain missing history without falling
  back to unbounded range reads.
- An odd chart before a table can leave one unused grid cell. Preserve
  configured order and leave that cell available as whitespace.

## Migration Plan

Upgrade the agent for history, upgrade the dashboard, then enable the
table. Check a fixed period spanning a role change. Remove the table
definitions before rolling back the dashboard. No data conversion.
Before downgrading, also remove Boolean `category: false` from any
remaining charts. Dashboard versions before 0.7.0 reject this value.

## Open Questions

None for apply. Keep the change active until maintainer review.
