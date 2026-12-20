## Context

YAMA keeps a verified pool and a reporter that outlives connection retries. Measurements
are bound to a PostgreSQL source. The dashboard already has controls, chart rendering
and independent agent clients. One source may be monitored by several agents.

## Goals / Non-Goals

Support low-cost comparisons across runs of a single data directory. Keep the main
collector independent of self storage and retain current query, logging and scheduling
contracts. Host monitoring and yama-web process statistics are separate work.

## Decisions

### Configuration and lifetime

Validate optional self_monitoring during strict agent YAML decoding, before opening
Badger. Report the file and full field on error. Defaults are true, 5s, 7d, 1h and
auto for enabled, interval, retention, retention_check_interval and cgroup_io.
The nested storage_by_source.enabled boolean defaults to true.
Use the normal string/seconds durations, allow whole days for retention, require
interval >=1s and other durations >0. The nested checkpoint_interval defaults to
60s and requires at least 10s. Only sampling and history depend on the switches.
Cancel the sampling and cleanup loops on shutdown and join before closing storage.
The existing 10s HTTP deadline applies. Bound cleanup transactions, honor cancellation
between batches and wait for an active local database operation to finish.

### Sampling

Use getrusage for process CPU and fault/switch counters, procfs for process status,
I/O, descriptors and host CPUs, statfs for the data volume, and Go runtime statistics.
Resolve the current cgroup with no controller changes. Auto requires evidence of
isolation. Operator-enabled mode requires readable counters. Leave gaps for unknown
values, zero denominators, counter regressions and first rate samples. Record actual
elapsed time before converting sample instants to UTC. Avoid allocating by process
or metric cardinality on each tick.

Sparse Badger files can have large logical lengths while using only a few blocks.
On Linux, scan regular files directly in the dedicated data directory once on
startup and every 60 seconds in one independent worker. Read metadata in batches
and count allocated blocks (st_blocks times 512 bytes) without following symlinks.
Classify .sst, .vlog, .mem and other files. Publish the complete measurement as
one snapshot. Reuse it on ordinary sampling ticks. Failed scans leave gaps.
Compute growth from successful measurements in this run over a trailing hour.
Keep previous logical lengths out of allocated-space history. Preserve other
series and their stored units. Let the web dashboard choose display units.

Record scheduler transitions under a small lock independent of log reporting.
Measure pending and busy time by integrating changes. Track per-job incidents by
configured parent, including failures hidden by log suppression, and count values
at collection and persistence boundaries. Use existing pool and retry observations.
Expose current safe incident details only. No copying SQL, row labels or driver text.
Monitor failures use safe components, ERROR once per incident and at most once per
minute, INFO on recovery. Dashboard request diagnostics follow existing grouping and
cancellation rules. Disabled and legacy states are expected.

### History and delivery

A versioned key prefix outside source and legacy records orders snapshots by UTC.
Use one entry per tick, plus launch events and outage context. A ring loses prior
builds. Per-entry TTL freezes the initial policy. Use a read cutoff and sweep
only expired self keys in small batches, on startup and hourly by default. Keep
the growth baseline near one hour old. Record starts independently of rate baselines.

Use GET /api/v1/self-monitoring for live information and GET /api/v1/self-monitoring/history
for inclusive bounded chart data with requested series, start markers and outages.
The new source header avoids a second directory probe. Disable reads when disabled.
Keep requests local to a configured agent, with bounded concurrent range preparation
and payloads. Avoid transferring all metrics when expanding a single chart.

### Screen

Use the Self monitor column on Agents to open the second dashboard at
/agents/{id}/self-monitoring with a fixed graph catalog.
Keep ordinary gestures, refresh defaults and HTML descriptions. Display current
safe summaries and a collapsible incident table even with all categories closed.
Use the same rendering path for standalone panels. Draw restart markers and outage
intervals relative to the visible time window, including after zoom. These belong
to the selected agent, independent of database target.

For the thirteen size, byte-rate and duration panels, choose a common unit
from the largest absolute visible reading in the selected window before
averaging. Scale sizes in powers of 1024 from B to EiB, keeping /s and /h.
Scale durations in powers of 1000 from ns to s. GC pause time per second
stops at ms/s. Use the panel's default for an all-zero range. Retain small
nonzero components alongside large totals. Carry the scale into local zoom
so a new selection uses its own units without mutating the cached samples.
The 17 other panels keep their native units, including percentages and IOPS.
Unit conversion does not change ordinary YAML graphs, stored values or sampling.

### Logical storage by source

Badger can place multiple sources in one table, value log or memtable. A
prefix estimate based only on whole SSTs can miss small or mixed sources.
Use visible key length plus the stored value length. Include descriptor
and metric mapping records. Read exact lengths for affected value-log records.
Exclude obsolete versions, tombstones and shared engine overhead. Keep
legacy records separate. Never derive a source's disk blocks by prorating
the directory size.

Maintain internal counters even when self sampling or the panel is disabled.
Start with an empty directory and persist an initial checkpoint before registration.
Register each series prefix once in the same transaction as its first point. Keep
the catalog independent of metrics.yaml. Use separate prefixes for text, numeric,
dynamic and self records. Store compact per-series time boundaries in a versioned,
checksummed checkpoint with totals, time and storage revision. Validate metadata
before trusting it. Missing metadata in a nonempty directory, including data from
a previous format, leaves this panel unavailable. Preserve ordinary history.

Under a shared writer gate, stage size changes with the transaction. Merge only
successful commits. Ordinary appends update memory. Persist a compact correction
with each transaction that changes already covered keys or registers metadata.
Include deletes at or before the checkpoint boundary. Points beyond it are
recounted from the visible state, so overwrites or deletes there need no separate
adjustment. A failed checkpoint leaves the previous state recoverable.

Restore metadata before registration. For a newer store revision, take a read
snapshot and seek directly past each prefix's inclusive watermark. Count surviving
records once and merge with concurrent committed changes before publishing.
Skip replay on a clean restart. Keep the previous checkpoint through recovery.
Cancel recovery on shutdown without replacing it with partial results. Never
walk the full history or depend on earlier versions surviving compaction.

Checkpoint under the exclusive gate after in-flight commits, absorbing corrections
atomically. Combine coincident checkpoint and minute samples in one transaction.
The history sample represents the state just before storing that sample. Count
the sample itself in later measurements. Save a final checkpoint after all writers
stop. Use normal Badger durability with no additional file or per-point sync.
Disable new size samples and panel access when either switch is off. Parent
disablement also stops the remaining self history and cleanup.

Use the existing bounded history route with the exclusive storage_by_source
selector. Return aligned size estimates in MiB and validated source descriptors
for labels. Only this panel exposes the previous source identities held in
the data directory. Normal queries remain scoped to the current source.
Show one adaptive unit, gaps before a source appears, the normal legend,
visibility controls, focused view and event markers.

## Risks / Trade-offs

- Attribution errors in shared cgroups → conservative auto detection and explicit hints.
- Sampling overhead → compare off, 5s and 1s, including the cost of writes.
- Missing OS access → skip affected metrics while preserving other charts.
- Disk pressure → enforce retention on reads and bounded deletes. Reclamation is asynchronous.
- Changing source during a request → preserve existing source checks for regular panels
  and keep the current selected agent for self history.

## Migration Plan

Deploy either binary first. Old dashboards ignore the header and old agents show
Unsupported. Remove the new section before rolling the agent back. Keep the directory.
Pre-existing source data remains readable. Use a fresh directory for accounting
when recovery metadata is absent. Keep older writers separate from a directory
using the new catalog. No new web YAML or migration command.

## Open Questions

None for implementation. Leave review, verification and archival to the agreed gates.
