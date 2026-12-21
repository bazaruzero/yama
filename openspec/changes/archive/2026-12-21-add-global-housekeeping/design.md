## Context

The DBA wants a 1–2 GB working store on a PostgreSQL host, with installations
around 10 GB possible. YAMA 0.14.0 uses one Badger directory. Only the self
sampler expires records. The existing Linux measurement counts allocated
blocks and the separate logical counters track live key and value bytes by
owner. A key deletion can lower those counters well before disk use falls.

## Goals / Non-Goals

Keep recent history for all sources in one agent-owned directory. Limit
maintenance work and memory as history grows. Preserve raw values, atomic
observations, source isolation and sparse state across rotation and restart.
Keep self sampling, log rotation and the storage policy independent.

Leave PostgreSQL graph aggregation, chart limits, legacy imports,
external quotas and PostgreSQL settings unchanged. No new dependencies.

## Approaches

The DBA selected B1. Independent Badger segments allow removal of a small
closed directory without rewriting surviving points. Sweeping a single
store needs many writes and can discard too much while waiting for
compaction. A custom archive format has a lower potential reader cost but
requires its own index, validation and conversion. Segment boundaries add
reader and recovery work. Use small internal targets and a bounded pool.

## Decisions

### D1. Configuration and ownership

After strict YAML decoding, resolve the PostgreSQL port and agent identity,
then validate self settings, housekeeping and the parent path before any
storage open. Preserve the normal config and SQL checks. Name the file and
full field on failure. Reject the former self retention keys with a pointer
to their replacements. Reuse the existing duration and decimal size grammar
with an explicit integer zero exception for the two limits.

| Field under housekeeping | Default | Accepted values |
| --- | --- | --- |
| enabled | true | YAML boolean |
| retention | 30d | Positive duration, integer seconds or whole days, or 0 |
| retention_max_size | 1GB | Positive whole B, KB, MB or GB, or 0 |
| check_interval | 5m | Positive duration or integer seconds |

Reject duplicates, unknowns, nulls, wrong types and overflow even when off.
Zero disables that limit. Both zero or disabled suspend filtering and new
retirements. Rotation continues. Previously retired history stays retired.

Resolve `storage.data_dir` (default `./data`) relative to the working
directory. Append `yama-` and the portable agent name, using the existing
local hostname and PostgreSQL port joined by a hyphen when blank. Validate
even for stderr logging. Reject unsafe components instead of rewriting
them. Acquire an exclusive root lock across rotations. Reject links at
managed directory boundaries, foreign nonempty roots, unsafe aliases of
inputs or log files and corrupt catalogs. Only create a new store in an
absent or empty child. Keep legacy files and other agents outside the lock,
accounting and deletion scope.

### D2. Segment lifetime and recovery

Keep the current Badger key formats in a single writable generation and
immutable, closed generations under `segments/`. A versioned checksummed
catalog records owned IDs, actual time bounds, active generation, sealed
owner totals and pending removals. Use stable source descriptors and
registered names across generations. Publish catalog changes durably with
a staged file, sync and atomic replacement under the root lock. Derive
paths from validated generation numbers. Never trust a path in metadata.

Keep one observation, including a filtered group, in one Badger transaction.
Serialize the writer handoff with commits and accounting checkpoints.
Prepare the successor before publishing it. Flush and sync the predecessor
and its summary first. Switch the catalog before admitting successor writes.
If the switch fails, keep the previous generation authoritative. On restart
recover the last committed generation and any recorded pending work. Ignore
unpublished preparations until their ownership is proven. Missing live
segments or invalid ownership must stop startup without erasing anything.

Use approximately 1/32 of the size budget, clamped to 16–128 MB, and 1/32
of retention as initial rotation targets. With no corresponding limit use
32 MB and 24h. Seal nonempty segments on either threshold. Coalesce growth
signals from committed bytes and age deadlines. Recheck allocation on
rotation. Internal thresholds are tuning choices, never permission to
delete. Include a test with a single large write. Avoid an empty-segment
loop and keep collection running if the budget is temporarily impossible.

### D3. One chronological view

Select segments by time and source. Take a consistent catalog view, an
active read snapshot when needed and lightweight references to matching
generations before allowing retirement. Use sorted series fingerprints
in the sealed catalog to skip irrelevant generations for sparse reads
and change checks. Verify matches against the full series key in Badger.
While rotation waits for the last active reader, let historical reads
and writes continue. New readers needing the writer wait for the handoff
with their request context.
Share up to two historical read-only Badger handles per agent with small
caches. Close idle handles before eviction, acquire one at a time and honor
cancellation while waiting. Release read references before sending an HTTP
response. Long requests may delay physical removal.

Store cycle timestamps unchanged. A slow query may cross a handoff.
Account for overlapping bounds by merging ordered, bounded pages for the
overlap, releasing each handle before acquiring another. Compare timestamps
first, then generation and local commit order on ties. Preserve same-key
replacement and dynamic retry rules. Traverse disjoint segments in order
and reverse for latest and paginated history. Keep cursor validation,
type changes, complete dynamic snapshots, empty snapshots, launch markers,
outage boundaries and request-wide caps across segments.

Retain one predecessor per source and scalar name or dynamic family as
state when retiring history. Obtain it by reverse seeks over registered
series, in bounded batches. Publish the updated state with the retirement
generation before removing files. Keep original type, value and timestamp.
Resolve change filtering and in-window state lookups against both retained
observations and predecessors. A state record never creates a raw sample.
Keep comparison valid when filtering is turned on later. This avoids a
second database commit on each observation. Count the state in the budget.

Use two distinct boundaries. Include observations exactly at the current
age cutoff. Filtering alone is reversible. Relaxing or disabling retention
can reveal records that are still physically present and were never retired.
Every segment retirement durably advances a common boundary through the
last retired timestamp, inclusive. Report raw observations only after
that boundary. A state lookup through an excluded instant returns absence.
An old unchanged reading can answer a current lookup. Validate cursors
against remaining records.

Retire closed segments in order of increasing maximum observation time
(generation breaks ties). For example, retiring a segment spanning 1–10
makes time 10 and earlier history unavailable across all sources. If the
active segment spans 8–15, it keeps its files, exposes 11–15 as history
and can supply earlier values as state. A slow job committing at time 9
after this decision writes atomically to the active segment with its
original timestamp. It can contribute to comparison and predecessor state,
never to a retired range. Include such records in internal lookups, conflict
checks and accounting. When those files later retire, merge predecessors
by original time and write order. Never move the boundary backwards.

### D4. Low-impact housekeeping

One cancellable worker checks at startup, at `check_interval` and after a
seal. Coalesce wakeups. Time filtering applies immediately on reads.
Retire only segments entirely older than the cutoff. A partially expired
segment waits for its last record to age out unless space is needed.
Apply the chronological rule in D3 so overlapping segments share one
visible range. A physical file remains charged until space is released.

Measure allocated bytes for the agent root, metadata and owned generations,
including pending removal. On Linux reuse the existing block accounting,
count hard links once and skip symlinks. Share the measurement with the
minute disk chart. Never trigger size deletion on an estimate, partial
scan or unsupported platform. Report the unavailable limit and retry,
continuing age-based cleanup and collection.

At or above the configured size, retire the oldest closed generation and
remeasure until at or below 95%. Check age first and remeasure after it.
Persist the retirement decision before removal, exclude it from new views,
wait for existing readers and close handles. Validate ownership again at
removal. Retry pending removal after failure or restart. If progress is
blocked, stop the pass and report it. Never compensate by deleting newer
segments. Record the limit and previous measurement with a pending size
removal. If the limit still applies when resuming, remeasure and continue
to 95% only while making progress. A pending age removal never activates
size cleanup by itself. Yield between removals. Avoid point sweeps and
forced compaction.

Keep the active checkpoint and incremental recovery model. Freeze exact
logical totals per sealed generation at the handoff. Combine active,
sealed and surviving state totals once, remove a retired contribution once
and exclude recovery metadata. If accounting is untrusted, keep ordinary
operations available and mark the breakdown unavailable. Never rebuild
by scanning all points at startup.

### D5. Numeric history without aggregation

Visit ordered points once and append directly to one encoded response
buffer. Discard it on errors before writing HTTP success. This eliminates
the two full intermediate arrays. The final JSON still scales with the
number of points. Decode the dashboard response incrementally into its
single final series, preserving source checks and rejecting truncated or
trailing data. Keep routes, response shapes, calculation order, plotted
detail, zoom and history caps. Do not introduce an aggregate endpoint.

### D6. Diagnostics and stop

Use `component=housekeeping`. Report `housekeeping_failed` at ERROR per
operation and safe cause, changed causes immediately and unchanged repeats
at most once per minute. Emit `housekeeping_recovered` at INFO after a
successful retry. Emit one INFO `housekeeping_cleaned` per pass with actual
removals, including a pass that later encounters an error. Include
`removed_segments`, `elapsed_ms`, `reason` (`age`, `size` or `age_and_size`),
`before_bytes`, `after_bytes` and `freed_bytes`. The last field measures
the net fall in allocated bytes, floored at zero during concurrent growth.
Only count a pending removal when its directory is removed and use the
saved pressure marker to recover its reason. Reuse size policy readings.
Take extra diagnostic readings only when a cleanup summary or an enabled
self-monitoring observer needs them, including during age-only cleanup.
Never use them for policy decisions. Mark
missing measurements and omit any unknown values. Keep the DEBUG event
`housekeeping_checked` for elapsed milliseconds, measured bytes, limit
bytes and removed count. Keep raw errors, values,
SQL and credentials private. Dashboard logging and collector statistics
stay unchanged. Test text and JSON and update storage chart explanations.

Stop admitting work at cancellation, stop timers, cancel blocked readers,
join collection and maintenance, save the final checkpoint and close handles
before releasing the root lock. Keep the existing ten-second HTTP shutdown
deadline and operation timeouts. Check cancellation between work units.
Badger close, sync and filesystem calls can outlast cancellation.

### D7. Housekeeping in self-monitoring

The maintainer requested live status and four built-in graphs during
review. Observe completed operations independently of log levels. Keep
safe current-run status in memory. Accumulate check and rotation maxima
and net reclaimed allocation by reason until the next successful sample.
Keep observations arriving during persistence for the next sample.
Use existing measurements and the cleanup summary. No SQL, log parsing
or new periodic filesystem scans. Self sampling remains optional.

Read active, closed and pending counts from one catalog view. Measure the
age of the oldest visible raw record across this agent, excluding preserved
state, retired timestamps and expired data. Use catalog time bounds and
bounded index seeks at a partial boundary. Keep expensive work off the
writer lock. Never scan the history. If a value is unknown, leave a gap.

Append twelve self series. Preserve all earlier IDs. Store both effective
size guides with each sample in MiB and time depth in days. Omit disabled
limits. Keep event durations in milliseconds. Use a null duration without
an event, and zero for a measured interval without reclamation. An unknown
amount leaves a gap for the affected reason. Report current process status
in the optional housekeeping object of the existing live response.

Add a Housekeeping category and a responsive live section. Use the existing
dashboard plot budget. In dense ranges only the new duration lines take
maxima and the new grouped columns sum values. Mark historical limits with
dashes. Preserve zoom semantics, using server redraw when local data cannot
represent a mode. Handle older agents without breaking existing charts.
No changes to regular collection, logging levels or dashboard configuration.

## Risks / Trade-offs

- Flushes, unusually large writes and pinned readers can exceed the target.
  Measure peaks and return to budget against the DBA's 5–10% allowance.
  Never promise a hard quota or drop a new observation to meet it.
- Benchmark cold and warm reads, rotation, maintenance, RSS, I/O and
  collection latency against the original store using disposable fixtures.
  Tune cache sizes and rotation targets from those results.
- Exercise crash boundaries, concurrent queries, failed unlinks and
  cross-segment state with restart, fault injection and race tests.

## Migration Plan

Stop the old agent and preserve its YAML and directory. Remove the legacy
self retention fields. Set a stable name and a shared writable parent.
Start 0.15.0 with a fresh child. Verify the resolved path and new history.
Renaming selects another store. To roll back, stop the new process and use
the old binary, old config and original flat store. No automatic migration.

## Open Questions

No operator decision remains about aggregation or migration. Validate the
internal rotation targets and read cache against measured load during apply.
