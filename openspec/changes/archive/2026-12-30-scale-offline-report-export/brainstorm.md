# Export a complete interval as one offline report

Starting revision: `7536c979a12c065935edb7258675b0a7c63f02cb` (1.0.7).

## What the DBA needs

A DBA who investigates an incident should be able to save any chosen
interval of retained history in one interactive HTML file. Keep the
existing Export HTML editor, single and comparison modes, direct download,
filenames and local controls. The recipient can disconnect, open the file
from disk and inspect the original detail anywhere in the chosen interval.
The maintainer accepts private temporary storage on the dashboard server
to limit memory consumption. Remove it after delivery, failure or cancellation.

The duration of the stored history and the cost of producing a file are
different things. There is no calendar cap or guaranteed maximum file that
every browser can open. The service cannot reconstruct expired readings
or fill gaps. An empty interval stays empty. The export must never shorten
a single period, silently drop a panel, discard hidden data or permanently
reduce the time resolution. Keep the existing explicit comparison rule
that aligns durations by trimming the longer end.

## Reproductions

At the starting revision the sandbox Blocking Sessions chart uses a typed
history because it sets precision. With one zero every 15 seconds the
real agent API over in-memory Badger delivered 3,200 records after Start
for a 13 h 20 min export. The next record and the full day (5,760 records)
both yielded HTTP 413 after 128 pages. A different synthetic case with
one constant member per snapshot succeeded for 32 selected family panels
(62.69 MiB of JSON, 6.59 MiB HTML) and failed for 33. The offline reader
also checks the 64 MiB limit after unpacking the entire JSON document.

## Approaches

1. Higher or configurable limits alone keep the existing reader and
   defer the failure. A single large allocation can still exhaust the
   dashboard or browser, and the per-input page count remains independent.
2. Saving only coarser points makes small files but loses spikes, accurate
   comparisons and detail on zoom.
3. The DBA chose lossless capture in independently compressed blocks with
   on-demand replay in the same file. There is more indexing and replay
   work, but data volume need not set a fixed time horizon.

The following implementation choices are proposed for review.

## Read and validate bounded portions

Keep the read-only agent API, verified PostgreSQL source and OS host,
all live dashboard budgets, SQL, collection and Badger unchanged. Use
the agent that already supports the configured panels. No new service,
network dependency or external library is required.

- Give Export its own traversal. Page typed numeric histories, settings,
  omissions, statuses and tables to completion, even past 128 or 32 pages.
  Preserve type checks, fixed endpoints, ordering, legal ties and cursor
  progress. Use the original page and response validation. A setting's
  opening state is distinct from an observed numeric sample at Start.
- When the agent verifies a 422 size rejection on a paged history, discard
  any staged pages for that attempt and retry smaller intervals. A large
  page can hold many individually valid readings. Join (Start, middle]
  and (middle, End] in newest-first order, checking the shared state and
  preserving all tied readings. Only the original opening state is saved
  separately. Rebuild the offline pages across the join. Stop if the
  problem persists at the smallest legal range. Never retry a malformed
  page, identity conflict or unrelated error as a size issue.
- Read numeric series, dynamic families and OS histories in bounded time
  windows. Split on verified size refusals and respect existing admission
  and per-call timeouts. Visit disjoint inclusive pieces in order with one
  nanosecond between adjacent bounds. Reject an indivisible oversized
  observation. Exceeding an old cumulative count alone is never an error.
- Preserve every selectable series, closed group, original timestamp,
  stored zero, empty snapshot, gap and change of identity. Keep related
  numerator, denominator, reset and lookback inputs aligned. A block edge
  has no meaning for a rate, gap or reset. Preserve status, sampled
  thresholds, omissions, table opening state and typed record snapshots.
  Keep disabled and unsupported OS states distinct. Identity conflicts
  and required read failures reject both sides of the file.
- Keep existing privacy boundaries. A lookback chart saves the in-range
  results and missing baselines. Member totals save the evidence for
  totals. A rank filter excludes permanently ineligible identities but
  keeps every identity that could qualify after zoom, with its label
  history. Where a decision requires future frames, process verified
  staged blocks again before publication.

## Package and deliver the file

Use a small versioned manifest and separately compressed blocks indexed by
panel, input, period and observation bounds. Use compact time offsets and
values with lossless numeric precision, dictionary entries for repeated
keys and explicit missing evidence. Retain original timestamp precision.
Share identical blocks after validation when safe. Keep A and B independent
even when their dates overlap. Treat graph metadata and values as inert
data. Only build-time assets are executable.

Stage compressed blocks progressively. Keep a small bounded buffer and
spill to a private, exclusively created temporary file in the operating
system's temporary directory. Use owner-only permissions and unlink the
open file where supported, or use the platform's delete-on-close mechanism.
Never use a client path, serve the staging location or retain reports.
Clean up on every exit, including an interrupted download. A deployment
may point its service temporary directory at an appropriately sized
private filesystem. Document disk usage and that compression is not encryption.

Finish capture and validate the complete attachment before offering it.
Count the final HTML including base64, embedded code, templates and metadata.
Stream the prepared parts in order with the exact Content-Length and the
existing cache, content and filename headers. Avoid a second complete HTML
buffer. The dashboard saves only a fully received response. The reader
rejects a damaged or incomplete document. Preserve the offline content
security policy and zero network access.

## Resource controls and errors

- Keep two concurrent exports across agents, the 64 KiB request bound
  and the short request-body deadline. An export holds one slot across
  both periods, preparation and delivery. Scope agent timeouts to actual
  calls rather than an entire long series. Apply a bounded write idle
  deadline during transfer. Stop on cancellation and honor the dashboard's
  existing graceful shutdown window.
- Propose optional settings in `webui.yaml` for the final file size
  (`export.max_size`, default `1GB`, decimal B, KB, MB or GB) and overall
  preparation time (`export.timeout`, default `30m`, duration or seconds).
  Validate positive values, duplicate keys, types, unknown fields and
  overflow at startup. Report file and field. Existing configurations
  need no edits. Operators may raise or lower these limits for their
  resources. They replace the 64 MiB raw payload, 96 MiB HTML and one
  minute capture limits. There is no new limit on the number of days.
- Distinguish an oversized final file, an indivisible agent response,
  insufficient temporary storage, timeout, cancellation, busy service,
  changed source or host and an unavailable reader in English. Identify
  an adjustable limit when relevant. No partial attachment on preparation
  failure. Keep diagnostics for both binaries unchanged. Use the dashboard's
  safe request events once per logical read, with existing grouping and
  recovery. Expected splits, cancellation and resource limits are not
  outages. Omit raw data, URLs, filenames of temporary files and raw errors.

## Investigate from disk

The file contains the matching Go WebAssembly reader. Previously saved
files continue to run with their embedded readers. Start with metadata,
then unpack only blocks required by displayed panels and their selected
periods. Avoid building a single decoded dataset or a complete expanded
history for a large panel. Process blocks incrementally and release them.
The browser still parses the HTML and stores its compressed content.
Memory also depends on active plots, distinct identities and lookback
state. Do not promise constant total browser memory.

Reuse the chart calculations and bounded display reduction. Calculate over
the entire selection, carrying state across blocks. Compute exact winners
before plotting ranked series, replaying blocks when needed. A narrower
range starts its own counter baselines. Preserve common scales, elapsed
time alignment and independent calculations for A and B. Read a table's
cutoffs and 25-row history pages through the index. Preserve the saved
view, category and legend state, colors, visibility, statistics, tooltips,
crosshairs, focus, nested zoom, explicit bounds, Reset and reload. Newer
selections supersede pending draws and history requests.

## Evidence for review

- Reproduce the 3,200 to 3,201 transition, zero-only 24 h history and the
  former 64 MiB payload failure. Cover longer sparse ranges, dense families
  beyond a single response, OS, repeated table values and A/B. Check old
  live limits separately. Test exact boundaries, resets, spikes, ranking,
  hidden series, omissions, thresholds and late failures.
- Exercise real downloads against a loopback fixture. Stop both services
  and use a fresh offline browser for single and paired investigations.
  Verify zoom across block boundaries, closed groups, table paging, rapid
  changes, reload, inert values and no network. Record sizes, timings
  and memory observations for a representative large export.
- Test cancellation, write failure, temporary storage, configurable
  limits, cleanup and diagnostics. Run OpenSpec validation, Go, race,
  build, version, lint, browser and whitespace checks. Update operator
  and developer guidance and configuration examples.

Work on main in one active change. Use test-first implementation and
independent reviews. Stop after apply for maintainer inspection. Leave
all changes unstaged and uncommitted until explicit final approval.
