## Context

The live page gets panel fragments from yama-web and loads categories and
history on demand. Browser zoom coverage can omit entire families, hidden
series and dense windows. A portable report must reconstruct those views
using one explicit data collection step. See [the discussion](brainstorm.md).

## Goals / Non-Goals

Cover the selected agent's configured charts and tables with synchronized
offline exploration. Preserve the investigator's initial display choices
and allow changing the proposed export period independently. Keep the
self-monitoring page, live navigation, refresh, other agents and server
report retention out of the download.

## Decisions

### Selection

Use the existing header icon style for a download arrow first, followed
by Show All or Hide All when present, then Refresh. Use Export HTML for
its accessible name and tooltip. Keep keyboard and visual order aligned.

Use an independent accessible editor styled like Custom. Prefill zoom,
applied absolute period or the current rolling period in that order when
opening. Reuse local time handling, including disambiguation, exact unchanged
bounds and validation. Only Export submits. A bounded same-origin request to
the agent dashboard's /export endpoint carries UTC from/to, source and OS
host pins and display preferences. Accept no client-supplied graph definition,
URL or agent address. Use one period everywhere, including overridden panels.

### Report identity

Render the same verified metrics source as the live header next to the
agent. Use the descriptor checked during capture and the existing endpoint
formatter. Escape this text in the HTML header only. Omit connection
details, API and web addresses, credentials, and source identifiers.

Build the browser download name from the agent ID and the submitted
bounds at the time of export. Follow the maintainer's example with
minute precision and no colons. Resolve the timezone for each bound
independently, including MSK for Moscow, UTC, and a compact numeric UTC
offset where a short abbreviation is unavailable. For direct HTTP clients
use UTC for both bounds. No client filename or timezone data is needed
on the server. Keep exact values inside the report.

### Acquisition

Restrict work to configured graphs. Keep interactive history admission and
request diagnostics. Verify the source and any applicable host throughout.
Collect data on demand with finite shared limits for simultaneous reports,
elapsed time and bytes. A cancelled request stops reads. Enforce the existing
per-operation timeouts within an overall deadline and the existing shutdown
grace period. Never send a partial attachment. Return actionable, safe
errors for busy, invalid, changed, failed and oversized requests. Keep
intentional disabled OS states and known empty panels distinct from errors.

Capture original numeric points, typed inputs, reset events, dynamic
identities, threshold settings, status and omission evidence. Retain the
information for any narrower selection before display reduction. For
lookback calculations store in-range results. Preserve pair coverage for
member totals without carrying otherwise invisible member data. Do not
leak permanently excluded ranked members. Reuse the same rendering
logic, including source-scoped colors, label selection and OS scaling.

For tables collect verified scalar, record and OS pages to completion.
Store the opening state and the ordered history once. Validate stable
endpoints, cursor progress and page boundaries. Resolve snapshots and
history locally from the selected interval. Preserve repeated values and
exact timestamps. Display configured text as inert content.

### Reader and packaging

Keep the report identity and controls in the dark header. Show Exported,
Saved and Viewing as a compact, aligned summary immediately below it.
Use three columns on wide screens and rows on narrow screens. Avoid
duplicating dates within same-day ranges. Keep precise instants in time
elements and tooltips, distinguish offset changes and preserve the exact
bounds used for calculations. Only Viewing changes with the selection.

Use a small Go WebAssembly entry point to call the same chart code and
templates from the browser. Reimplementing the algorithms in JavaScript
would leave two implementations of ranking, resets and display reduction.
Build the module and include the matching Go support script during
`make build`. Keep generated binaries out of Git. Include the runtime
notices. Use embedded, version-matched assets, a typed payload, safe
encoding and a restrictive document policy. Do not serialize the live DOM,
configuration credentials, arbitrary URLs, raw responses or cursors.
Reuse interaction code while isolating the report from live requests.
Keep the full saved period immutable and validate every selected interval.
Report initialization failures visibly. No local installation is needed.

### Operations

No startup inputs or migration. No change to yama logging. For yama-web,
use existing scoped request events, one result per logical read, with
existing suppression and recovery. Do not add access logging, sensitive
fields or new probes. Cancelled work, limits and identity conflicts are
not agent outages. Surface report-only failures in the editor.

## Risks / Trade-offs

- Large data and the embedded module increase file size. Compress data,
  bound collection and recommend a narrower interval on overflow.
- A download contains table values, host information, hidden series and
  labels. Explain that in documentation. The editor needs no warning.
- Browser policies can block local scripts or WebAssembly. Test a real
  file in a fresh offline browser, including inert text and no requests.
- A rolling dashboard continues to move. Freeze the draft on open and
  acquire fresh verified observations only on submission.

## Migration Plan

Deploy the rebuilt dashboard, test export on a loopback fixture and keep
existing configuration. Roll back by restoring the previous binary. Files
already saved remain self-contained.

## Open Questions

None.
