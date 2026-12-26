# Offline dashboard investigation

Start on main at `1976d41f1022cb140b06f169dd63721066afd1d3` (0.36.0).
The initial `make test` and bridge schema validation passed.

## What the DBA needs

A DBA investigating an incident wants to hand a colleague a single HTML
file. The colleague has no dashboard access. Opening the file from disk
must let them compare all of the current agent's panels over the same
incident and investigate progressively shorter intervals without a network.

The maintainer chose original detail for **all** series, including hidden
ones. Restore the initial visibility and let the recipient change it.
The two other options were saving just the selected series, which would
exclude useful comparisons, and saving plotted summaries, which would lose
individual spikes inside a display interval. The complete file is larger
and can disclose database and object names even when a series starts hidden.

The maintainer explicitly extended the scope to every panel of the selected
agent, including all table types. Only the separate self-monitoring dashboard
is excluded. Keep the stored history available for inspection offline.

## Agreed interaction

- Put the **Export HTML** download arrow first in the dashboard icon
  group, followed by the category toggle when present and Refresh. The maintainer wants
  it to open a period editor like **Custom** with the applied period already
  filled in. Only **Export** in that editor starts the download. Show no
  warning or confirmation. Give progress and a clear failure message.
  Editing or cancelling leaves the live view intact.
- Use one inclusive interval. An active dashboard zoom wins, then the
  applied custom period, otherwise freeze the rolling preset when the
  editor opens. Ignore an unsubmitted calendar edit. Use the final edited
  period for every panel, even one with an individual range override.
- Include ungrouped panels and every panel in every category, even when
  collapsed. Keep order, expansion, legend disclosure, selected series,
  colors, compact axes, units, descriptions and configured chart style.
  Capture state when export starts. Opening categories in advance is optional.
- Name the file after the agent and the two bounds in the export editor.
  Follow the maintainer's example, `yama-agent-example-01122026T1100MSK-02122026T1600MSK.html`.
  Keep seconds and fractional instants inside the report.
- The file identifies itself as an offline report, gives the agent label,
  the same verified PostgreSQL host, port and database as the live page,
  export time, exact saved bounds, current selection and timezone. Use
  browser-local times with unambiguous UTC instants. Preserve precision.
  No online status, polling, live navigation or links back to the installation.
- Support category toggles, tooltips and crosshairs, series selection,
  legend statistics, chart details and compact axes. Dragging repeatedly on
  any plot narrows all panels, including those opened later. **Reset** returns
  to the saved interval. Reload restores the exported view. No interaction
  can move the selection beyond the exported bounds.
- Include numeric and text tables, OS charts, host information and operation
  records. Keep full-width tables, labels, descriptions, scrolling, the
  historical cutoff, observation times and snapshot inspection. Support
  table-only dashboards. Allow exact subinterval selection without dragging
  a chart. A local expanded view can focus on one panel without contacting
  the server.
- Exclude the separate self-monitoring page, live actions and other agents,
  chart-only downloads, PDF, scheduled reports and server-side report storage.

After maintainer review, the header keeps the agent, database and controls. The
summary below it groups the export time and both periods.

```text
YAMA   Offline report   warehouse   db.example:5432/orders     [Reset] [Hide All]
Exported              Saved                            Viewing
2026-12-26 11:05:16   2026-12-26 10:00:00 – 11:00:00  2026-12-26 10:12:00 – 10:17:00
v Workload
  Transaction Rate Total       Transaction Rate by Database
  Wait Event Types             Wait Events
v Server
  Server State                 As of 10:17 UTC
  Role      Replica            09:52 UTC   [History]
```

## Approaches

Saving the page directly cannot reproduce this investigation. Collapsed
categories can lack data, named hidden series are normally skipped and
local zoom coverage stops at 3,000 positions or 48,000 visible readings.
Sampled thresholds, ranked families and several calculated charts also
depend on server reads. Even the Workload database chart has a range-specific
omission count.

Extending the existing JavaScript zoom renderer would keep the download
smaller. It would duplicate the Go code for ranking, typed calculations,
aggregation and automatic scaling. The proposed alternative is to use
the same Go chart renderer offline through WebAssembly. This adds a fixed
cost to the file and build, but makes the observable calculations testable
against the live renderer. Use the existing Go toolchain and embedded local
styles and scripts. No additional service, external asset host, installed
reader or new third-party dependency is needed. Document the build and
preserve applicable code and runtime notices.

## Preparing and reading a report

Have yama-web collect verified history on an explicit download request.
Use the configured agent, graph definitions and current source identity
only. Pin the OS host when applicable. Reuse existing read-only APIs,
timeouts, history limits, admission control and safe request diagnostics.
Do not issue SQL or change agent collection, storage, configuration,
logging or the agent API. Read fresh data over the agreed bounds. The
result can include samples that arrived after the last live refresh.

Keep full-resolution observations through export, including genuine zeroes,
gaps, counter resets, dynamic identities and all eligible ranking candidates.
Include supporting evidence for ratios, thresholds, changes, status and
omission counts. Carry opening state and compute lookback contributions
at the server boundary where needed to avoid disclosing an earlier series
history. Reapply the chart rules to each selected window. In particular,
the first counter observation is a baseline, a different series can win a
shorter ranking, and a dense view can resolve to original samples.

Capture each table metric's opening state, even if the last observation
predates the selection, and every recorded reading after the start through
the end, including repetitions. Validate every page before publishing.
Keep original timestamps and types, never agent cursors. For any subinterval,
show the last observation through the new cutoff. Show the opening and
closing values and up to 25 readings per history page, newest first,
preserving ordering at ties. Open complete record snapshots with the fields
of that observation. Distinguish zero, empty text, no records and no reading.
For example, a role change and reversal during the incident remain visible
even if the table shows Replica at both ends.

Build a bounded download in memory. Cap concurrent exports, input and
output size, and overall preparation time. Stop on cancellation. Reject a
source or host mismatch, missing required history, timeout or excessive
volume with a useful error before offering a file. Suggest shortening an
oversized interval. Keep verified empty ranges visible. A confirmed disabled
or unsupported OS source or group retains its panel message and does not
block the PostgreSQL charts. Match live warnings for unavailable optional
evidence without inventing measurements.

Use an explicit data allowlist. Show only the verified metrics source in
the header. Omit the agent and web endpoints, connection settings,
credentials, query definitions, arbitrary page contents and other agents.
Retain configured labels, descriptions, series names, table cells and
record fields as untrusted data. They may include sensitive content such
as object names, hostnames, IP addresses, query text or process IDs.
Explain the contents in the guide. Do not display a download warning.
Do not include member identities or per-member values solely to reproduce
a configured total. Save the full-resolution result of each pair and its
coverage, resetting the first pair on zoom. For ranked charts include
candidates that can qualify in any saved subinterval, including historical
label changes. Exclude identities that never pass a configured label filter.
An independent chart of those same members can still expose them.
Embed the scripts, styles, renderer
and data, block network access from the document and avoid any request
when opened from disk. Handle unavailable browser features visibly.
Builder choices include the wire format, data compression, allocation
limits, code sharing boundaries and responsive control layout.

## How we will check it

Test first. Compare live and offline windows on deterministic fixtures,
including Workload, previously closed categories, hidden series, empty and
dense ranges, rates, ranking, resets, derived values, OS data, table-only
dashboards, multi-page history, opening state and record snapshots. Exercise
untrusted strings, failures and bounds. Download a real file, stop both
fixture services and open it in a fresh offline browser context. Verify
no network attempts, nested zoom, Reset, series changes and original values
inside a previously grouped interval. Review each task and the whole diff.
Leave the OpenSpec change active and all edits uncommitted for the DBA
after apply. Finalization requires explicit approval.
