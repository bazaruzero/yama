## Context

DBAs compare SQL activity with the machine running the agent. YAMA 0.15.0
already has an independent process sampler, source-checked SQL dashboards
and one segmented Badger directory per agent. The process collector has
fixed slots. Interfaces and devices change at runtime. The PostgreSQL
target and the local machine can also change independently.

## Goals / Non-Goals

Deliver one optional Linux collector and one configurable dashboard
category. Preserve SQL, process monitoring, log statistics, time controls
and the existing retention budget. Use Go with CGO disabled and the
current dependencies. No DNS queries for OS collection, shell commands,
remote collection, host changes, scanning other processes, privileged
operations or disk writes outside normal agent storage and logging.
The agent observes only the resources exposed to its process. Container
namespaces can give a partial view.

## Approaches

The maintainer chose host identity within the agent's store. Reusing a
PostgreSQL source would split the history during a database change. Using
a directory-wide stream like self-monitoring would combine hosts after a
move. A separate service or database would add a deployment and its own
maintenance cost. The choices below translate the discussion into a
design. The API, storage layout, exact filter rules and safeguards are
implementation decisions.

## Decisions

### D1. Opt in by group

Parse an optional strict `os_metrics` mapping after resolving collector
defaults and before opening logs, storage or PostgreSQL. Validate on all
platforms. Every omitted switch is false. Omission or an empty mapping
starts no worker. The following example enables all groups.

```yaml
os_metrics:
  host_info: true
  cpu: true
  memory: true
  network: true
  io: true
  # interval: 5s
  # network_interfaces: [bond0, lo]
  # io_devices: [nvme0n1, vg_pg-data]
```

Use strict YAML booleans and the existing duration grammar (duration or
integer seconds). An explicit interval must be at least 1s. Otherwise
inherit `collector.interval` exactly. If an enabled performance group
would inherit a shorter period, name both fields and require an override.
Leave old configs, disabled groups and information-only configurations
unaffected by that inherited minimum. The lists, when present, contain
distinct nonempty strings and at least one item. Reject surrounding
whitespace, controls, slashes, path components `.` and `..`, nulls, bad
types, unknown and duplicate fields, including for disabled groups. Match
case-sensitive literal names. Missing devices may appear later. Never
construct filenames from configuration values. Report the file, full
field and index where applicable. Preserve SQL configuration validation.

### D2. Identify the local machine

When any group is enabled on Linux, read the kernel hostname. Normalize
ASCII case and remove one trailing DNS root dot. Prefer a valid qualified
name. For a short name accept one distinct, valid qualified canonical name
in local `/etc/hosts` matching that exact name as an alias. Ignore comments,
bogus addresses, localhost aliases and ambiguous results. No reverse
lookup or resolver fallback. Use the short name in a distinct scope if
necessary. Show it as a short hostname in the FQDN row and log the
fallback. A missing usable name suspends OS sampling only. Retry locally.

Derive an opaque host ID from the normalized name and its kind with a
dedicated versioned domain. Resolve at startup and every 60s, even if
only a performance group is active. Check the kernel name before each
sample and re-resolve immediately on a change. Publish identity and
reset baselines together. Distinct names, including short and qualified
forms, have independent histories. A return to an earlier identity
reopens its retained history. An IP change is a table update only.
Identity never changes the directory or PostgreSQL source descriptor.

### D3. Bounded collection

Use one sequential cancellable worker beside the scheduler. Read enabled
sources at startup for gauges and baselines. Use a monotonic clock for
deltas and a common UTC timestamp for a sample. Coalesce due work, skip
missed deadlines and never overlap ticks. Schedule identity and optional
host information on a separate one-minute deadline within this loop.
Keep running during temporary PostgreSQL failures and with self monitoring
disabled. On non-Linux systems use a stub with no worker or OS reads.
Join the worker before closing the store. Check cancellation between
bounded local reads, while parsing, and before committing. Bound each
cycle's cancellable work by the shorter of the applicable period and 30s.
An in-progress kernel read or Badger commit can finish before shutdown.

Read each needed aggregate file once per cycle. Bound file sizes, parsed
rows, labels and output. Isolate an unreadable group from its neighbors.
Use checked unsigned deltas, positive elapsed time and finite results.
Reset affected baselines on a missing observation, identity change, device
replacement, reset or restart. Do not carry a rate across that boundary.
Zero change over a valid interval is a true zero. Missing values cause
gaps, including in dense or locally redrawn charts.

| Input | Result |
| --- | --- |
| `/proc/stat`, `/proc/loadavg` | Divide each aggregate CPU delta by the sum of the first eight mode deltas including idle. Omit the idle line and avoid adding guest twice. Count logical CPU rows. Read the first three load fields. |
| `/proc/meminfo` | Convert kB to bytes. Used is total minus available. Utilization is 100 times Used divided by total. Read free, cached, buffers, dirty, writeback and swap total and free. Swap Used is total minus free. |
| `/proc/vmstat` | Multiply pswpin and pswpout deltas by the runtime page size and divide by seconds. |
| `/proc/net/dev` | Use RX and TX deltas for bytes, packets, errors and drops per second. Store positive magnitudes. |
| `/proc/diskstats` | Per direction calculate operations/s, 512-byte sectors/s converted to bytes/s and elapsed request milliseconds per completion. No completions means no latency. Use the busy milliseconds delta divided by elapsed milliseconds times 100 for utilization. |

See the Linux [procfs fields](https://docs.kernel.org/filesystems/proc.html),
[interface statistics](https://docs.kernel.org/networking/statistics.html)
and [block counter units](https://docs.kernel.org/block/stat.html).

Default network exclusions are `lo`, `docker*`, `veth*`, `cni*`,
`flannel*` and Docker bridges matching `br-` plus twelve hex digits.
Keep bonds, VLANs, other bridges and tunnels. The explicit list replaces
these exclusions. Identify block devices by kernel name and major/minor.
Use local sysfs metadata to distinguish whole devices and partitions,
including NVMe, virtual disks, md and device mapper. Exclude loop, ram,
zram and optical drives by default. Cache topology and mapper names,
refresh on membership changes and at least once per minute. If a partition
cannot be classified, skip it in automatic mode. Explicit names may still
select a diskstats row. Match exact kernel or mapper names once. Label
a known mapping as `vg_pg-data (dm-0)`. Follow the kernel name otherwise.
Refresh baselines when a mapping changes.

### D4. Sparse host information

With `host_info`, check all seven values at startup, on identity changes
and every minute. Share CPU and memory reads when due together. Read
the distribution name and version from os-release as data, the running
kernel release from Linux, boot time from btime, logical CPU count and
MemTotal. Use local interface addresses for all assigned IPv4 and IPv6
including loopback, link-local and container addresses, regardless of
traffic filters. Use stable ordering, preserve address scope where needed
and avoid duplicates from enumeration order. No reachability tests.

Keep boot time as a UTC instant and memory as bytes. Format boot time in
the browser timezone, including drawer history. Compare each available
field against the last committed value for this host. Persist first and
changed values only, including across restarts. Unreadable fields create
no fake readings or empty replacements. Show the last observation with
its real timestamp or no data when nothing was recorded.

### D5. Storage and limits

Extend the segmented store with a versioned OS namespace keyed by host
ID. Avoid fake database descriptors and SQL name reservations. Batch the
due groups into one transaction. Store a compact frame per active
performance group per instant with fixed numeric slots or sorted, labeled
device readings and explicit absence. This avoids one Badger entry per
counter. Keep the seven sparse host fields independently seekable, using
existing scalar encoding and page semantics where possible. Retain their
last values across retirement for comparison and as-of reads. Never
render retained predecessors as raw history.

Register OS series with the existing bounds, fingerprints, accounting
and checkpoint recovery. Add a single logical owner `os_metrics` shown as
Operating System when present on the existing logical usage panel. No
host names in that breakdown. Include OS records in the existing age
and size policy even while disabled. Handle rotation, overlapping time
ranges, close, partial recovery and abrupt restart without an extra scan
or sync per point. Bound reads before assembling responses. Do not load
unrequested groups for long periods.

### D6. Read-only API and source isolation

Extend the current source check with `Yama-OS-Metrics` (enabled, disabled,
unsupported or unavailable) and `Yama-OS-Host-ID` when available. Keep
its JSON and PostgreSQL headers intact. An absent capability header
identifies an older agent. Serve only the active host and enabled groups.
Use the existing source selector for the PostgreSQL view and a separate
`host_id` for the host. Check both against the active identities before
reading and again before delivering a result. The UI supplies both.
Never accept an arbitrary host for browsing past machines.

| GET route under `/api/v1/os` | Behavior |
| --- | --- |
| `/history` | Require inclusive RFC3339 from and to and either repeated series from one group or one family. Return ascending UTC snapshots with finite named values. Absence and measured zero are distinct. |
| `/info` | Return the available seven typed readings with observation times at or before one inclusive to cutoff. |
| `/info/{name}/history` | Use existing scalar page bounds, 25 records, start and end state, and a cursor bound to host, field and range. |

Return identity headers and no-store on OS replies. Reject unknown or
malformed selectors with 400 and mismatches with 409 before any data can
escape. Use 404 for disabled/unsupported, 405 for mutations, 408 for
deadline, 422 for oversized results, 503 for unavailable identity or
admission and 500 for safe storage failures. No partial data on request
failure. Use the existing 30s, 32 MiB, 100,000 samples, 500,000 values and
512 distinct family keys per range limits. Admit at most two heavy OS
history reads concurrently. Queue dashboard work within the existing
timeout. Bound client decoding as well as server output. Cancel and join
active reads at shutdown. Keep ordinary requests independent.

### D7. Configurable panels and presentation

Use an explicit `source: os` graph option alongside `metric` or `family`.
Omission uses the current PostgreSQL behavior. Validate a shared catalog of
allowed names, chart modes and units at startup. Each panel uses one group.
Allow named lines, a named CPU area, independent family lines and a host
table. Reject rate conversion of already calculated rates and nonsensical
stacking of independent device or interface lines. Use normal category loading, configured colors,
visibility, legends, range changes, browser-local zoom where supported,
refresh, standalone tabs and table history. Keep the browser on the
frontend origin.

Bind OS responses, cached zoom samples, open history and pending requests
to the displayed host and verified database view. Carry the host proof
through the current source check and panel requests. On a conflict
invalidate old samples and cancel or discard delayed results before
showing fresh data. For views with OS panels, include the opaque host
selector in shareable links when available. A live view opened without
that selector can follow a host change after invalidating OS data and
showing a notice. A restored or explicitly pinned link with a mismatch
requires a deliberate Use current host action before reading another
host. A host-only conflict leaves valid SQL panels usable. Preserve the
existing whole-view PostgreSQL conflict behavior. With host_info off,
identify the deployment by the configured agent and keep the readable
hostname out of OS responses. A host ID serves only as a consistency
check. Do not probe the host from the web process. Use panel-local
explanations for disabled, unsupported or unavailable OS data. Never
mark the agent down for an absent capability.

Use bytes, bytes/s and ms as stable storage and transport units. Choose
common display units from the largest absolute visible sample for each
panel as self-monitoring does. Rescale on zoom and series selection.
Plot received (IN) and transmitted (OUT) rates as ordinary nonnegative
lines on one scale for both traffic and packet counts. Keep the legend,
statistics, tooltip and redraw consistent. Preserve separate family
members, measured zeros and gaps. Show busy time as a percentage and
never add up layers of an IO stack.

Make OS the first category in both graph files, below ungrouped tables.
Place the template's Connectivity chart in Activity to avoid the reserved
first position of Default. Preserve global category ordering rules.
Render CPU Utilization as ordinary lines. Derive `cpu.total` during API
projection from all seven persisted mode percentages including IOWait
and Steal. Preserve zero and omit Total on incomplete observations.
This keeps prior CPU history usable without modifying the v1 storage
slots or adding writes. Keep custom CPU stacks limited to component modes.

In both graph files put Host Information first in OS with
exact labels FQDN, IP Addresses, Operating System, Kernel Version, System
Boot Time, CPU and Memory. Follow it with the 14 charts in the discussion.
Pair CPU and load, memory percent and volume, then memory writeback,
swap, network and device panels in order. Keep SQL panels and other
categories unchanged. Each panel has short English help explaining the
measurement, how to interpret it and a relevant pitfall. Put the actual
help in YAML so operators can edit it. See the
[proposed descriptions for all 15 panels](panel-help.md).

### D8. Diagnostics

Use agent component `os_metrics`. Emit INFO `os_metrics_identity` on
initial identity or a transition with only the kind (fqdn or short).
Use ERROR `os_metrics_failed` with allowlisted operation and cause for
identity, group read, persistence and history failures. Group identical
failures per operation, repeat at most once per minute, report changed
causes immediately and emit INFO `os_metrics_recovered` once on later
complete success. Missing baselines, idle disks and counters resetting
are ordinary sample states. Keep SQL statistics independent.

For yama-web reuse the agent client incident tracker for `os_history`,
`os_info` and `os_info_history`. Scope by agent and configured graph,
metric or family. Preserve per-agent connection grouping, the one-minute
repeat limit and complete-success recovery. Ignore cancellations, expected
local queuing, identity conflicts, optional feature absence and successful
range splitting. Keep routine details at DEBUG. Never emit host readings,
addresses, raw errors, request parameters, cursor values, responses, SQL
or credentials. Preserve UTC milliseconds, elapsed_ms and byte units.

## Risks / Trade-offs

- A reused name can identify another machine in the same directory.
  Document this, including separate histories on short-name fallback.
- Volatile interface names increase storage and query cost. Provide
  explicit filters, bounded input and clear limit responses. Compare
  disabled, 5s and 1s costs under a controlled workload.
- An OS-enabled agent can expose infrastructure details to API and
  dashboard readers. Keep collection opt-in and explain listener access.
- A 100% busy SSD can still have capacity. Explain the distinction in
  the plot and recommend comparing latency and throughput.

## Migration Plan

Existing settings require no edits. Upgrade both programs to 0.16.0 for
the new YAML. Preserve the previous YAML and a consistent closed-store
copy before enabling OS records. Keep a stable explicit agent name if
changing the PostgreSQL port. Enable the desired groups and add the OS
panels from the example. Keep the five switches off in the agent example
with activation guidance. Enable all five in `sandbox/config.yaml`, which
uses `sandbox/graphs.yaml`. Leave the separate UAT override and agent alone.
Verify labels, data freshness and retained history after restart.
For rollback, restore the old YAML and use the preserved directory or
a fresh location. Older readers can reject unknown registered series.
Never run two writers on the same directory.

## Open Questions

The product choices are recorded in [brainstorm.md](brainstorm.md).
Implementation can choose internal data types, filenames, encoding
details and test fixtures within these contracts.
