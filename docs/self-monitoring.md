# Monitor the agent

[Documentation](README.md)

Open [Agents → Self monitor → View](dashboard.md#inspect-agent-health)
to investigate the selected `yama` process, its collector and its data
directory. Each agent has its own history even when several agents
watch the same database. The web server and PostgreSQL processes are
outside the process measurements. To compare these readings with the
whole Linux host, enable [OS metrics](os-metrics.md) separately and open
**OS** on the main dashboard. Each sampler works even with
the other disabled.

## Configure sampling

Agent 0.15.0 uses these defaults when the section is omitted. Edit the
top level of [config.yaml](../configs/config.yaml.example) and restart
`yama` to change them.

```yaml
self_monitoring:
  enabled: true
  interval: 5s
  cgroup_io: auto
  storage_by_source:
    enabled: true
    checkpoint_interval: 60s
```

Use positive duration strings or integer seconds. The minimum interval
is 1s. The sampler runs
independently of query schedules and statistics logs. It uses existing
connection and retry observations without extra SQL, probes or connections.

Set `self_monitoring.enabled: false` to stop sampling and launch recording.
This hides existing self history and live status from both self endpoints.
Normal database collection, dashboards and global housekeeping continue.
To suspend automatic deletion, use `housekeeping.enabled: false`.
Re-enabling sampling exposes the self history that is still retained.

To disable only the [logical storage breakdown](#compare-sources), set
`self_monitoring.storage_by_source.enabled` to `false` and restart. This
stops new size measurements. The panel shows **Disabled** and the agent
hides previous source labels and sizes on that route. The global policy
still covers old snapshots. Disk usage, growth, other charts and ordinary
collection continue. The parent switch takes precedence.

Internal accounting stays active when either switch is off. Set
`self_monitoring.storage_by_source.checkpoint_interval` to a duration or
integer seconds, at least 10s. The default is 60s. A longer interval
reduces checkpoint writes and can increase recovery work. The graph
always records its first complete measurement and then updates every
60 seconds while enabled.

## Control access and overhead

Restrict both HTTP listeners to trusted users. For a local setup bind
`api.listen` to `127.0.0.1:19260` and `ui.listen` to `127.0.0.1:19269`.
Anyone with access can learn agent identity, version, commit, PID,
resource usage, job names, failure causes, outage times and the host,
port and database for current and earlier targets. Self diagnostics
exclude credentials, SQL, query results and raw driver messages. Use
non-sensitive job names and protect the directory and backups.

Run as an ordinary Linux service account with the usual writable storage
and configured log paths. Missing procfs fields, restricted mounts and
unsupported OS measurements can leave individual lines unavailable.
Keep existing permissions and controller settings.

Sampling reads local counters and writes a snapshot to Badger each tick.
The agent's own CPU and I/O include that work. Compare disabled, 5s and
1s runs under the same workload using independent process CPU, memory,
write volume and disk usage measurements. Allow for startup and compaction.
Lengthen the interval to reduce sampling work, adjust [global retention](agent.md#storage-and-housekeeping)
to bound all history, or close unused chart categories to reduce reads.

For capacity planning, a full snapshot holds 85 values of 8 bytes
each. Thirty uninterrupted days of full snapshots would produce about
336.2 MiB of raw values at 5s or 1,680.9 MiB at 1s. Actual disk usage depends
on keys, launch records, minute size snapshots, compression, compaction
and cleanup timing. Each size snapshot holds one count per source and
the self count, plus OS and unassigned counts when present.

## Interpret the charts

- **CPU** shows process user and system time as percentages of elapsed
  time across threads. One busy logical CPU is 100% and parallel work can
  exceed it. Host share divides each percentage by the logical CPU count
  in `/proc/stat`. A container quota can be smaller than visible capacity.
- **Memory and runtime** show RSS, swap and Go heap sizes, the allocation
  rate and GC pause time per second. Threads, goroutines and descriptors are
  counts. GC cycles, faults and context switches use events per second.
- **Collection** counts successful parent jobs, collected values and
  committed values per second. A grouped job can return many values.
  `changes_only` can suppress writes. Self samples are excluded. Timeouts
  count as failures. Skips occur when a due job is still pending or running.
- **Metric Health** counts each enabled parent once. **Suspended** includes
  a source outage, missing SQL for the server version, a role mismatch or
  a restricted job awaiting a known role. A connected agent can therefore
  have suspended jobs. Check the [selection events](logging.md#check-version-and-role-selection).
  A pause preserves prior failures until a successful collection.
- **Performance** shows query and full collection times for successful
  jobs and queue wait for started jobs. Compare time-weighted running
  and pending counts and their peaks with worker and pool limits. The worker
  limit is the smaller of `max_db_connections` and the number of enabled jobs
  compatible with the connected PostgreSQL version. If none match, it is zero.
  A change of role alone leaves this limit unchanged.
- **Connectivity** shows verified connection state and retries per interval.
  During a [temporary outage](postgres-connections.md), scheduling pauses,
  jobs show as suspended and local sampling continues while the agent runs.
  Check the live retry time and current failures. A fatal startup error or
  stopped agent requires [log investigation](logging.md#diagnose-self-monitoring).

Missing baselines, counter resets and intervals without eligible jobs can
leave gaps. A measured zero indicates a known value.

### Read display units

Each size, byte rate or duration graph uses one unit for all its lines.
The largest absolute sample across visible series in the selected period
sets the unit before the dashboard groups samples for display. Zooming
or hiding a series can change the unit. Check the axis when comparing
views. For example, a peak of −2048 MiB/h appears as −2 GiB/h even if
every positive growth rate is smaller.

Sizes use powers of 1024 from B through KiB, MiB, GiB, TiB and PiB to EiB.
Throughput and allocation retain /s and storage growth retains /h.
Durations use powers of 1000 from ns through µs and ms to s. GC pauses
measure time per second and use only ns/s, µs/s or ms/s.

If every visible reading is zero, the graph keeps its default unit.
The [history API](api.md#read-agent-health-and-history) and stored samples
always use fixed units. Other graphs, including CPU and IOPS, keep their
usual units.

## Diagnose missing IOPS

Check `unavailable` in [live status](api.md#read-agent-health-and-history)
for `iops_read` and `iops_write`. These measure block operations per second
from cgroup v2 `io.stat` across devices.

- `auto` requires a non-root group with no descendants and only the
  agent PID. `isolation_unknown` means the agent cannot establish this.
- Choose `enabled` only after confirming isolation yourself. The agent
  trusts this setting and accepts readable shared counters, which can
  include other processes and descendants. `disabled` skips cgroup IOPS.
- Missing or incomplete counters can yield `unavailable`. After a group
  or device change or counter reset, wait for a fresh baseline.

Use process `/proc/self/io` for storage and logical throughput,
including a separate cancelled-write line. Logical bytes can involve
cached data. Read and write system calls per second count calls. Neither
bytes nor calls can establish the number of block operations.

## Check housekeeping

The live **Housekeeping** section follows the current agent process even
when you select an earlier chart period. **Last check** includes passes
that removed nothing. **Last cleanup** describes the most recent pass
that actually removed segments, with its reason, net space reclaimed,
segment count and duration. **Unknown** means a size measurement failed.
**Last error** shows the latest safe operation and cause with its time.
It can remain visible after recovery. Check the [housekeeping events](logging.md#diagnose-housekeeping)
to follow retries and recovery. A restart clears the live observations.

Open **Housekeeping** to inspect retained samples.

| Chart | How to read it |
| --- | --- |
| Housekeeping Duration | Check and Rotation show the longest completed operation since the previous successful sample. A quiet interval has no duration. Dense views keep the maximum for each line. |
| Housekeeping Space Reclaimed | Grouped columns sum net reductions by Age, Size and Age and size. A mixed pass counts once. Concurrent writes can offset a deletion. Zero means no measured reduction and a gap means the amount was unknown. |
| Badger Segments | Active receives writes. Closed still serves history. Pending removal has left history and can occupy disk until readers finish or a deletion succeeds. |
| Badger Retention Depth | Compare the configured age limit with days since the oldest visible raw record across the agent, including self history. Preserved state and expired records are excluded. A single metric can have less history. |

Shorter history can result from a new installation, sparse data or
size-based cleanup. Depth remains blank if the oldest record cannot be
determined. With cleanup disabled, segment rotation and self sampling
can continue. Inactive limits leave gaps. Older agents omit the live
block and cannot supply the new charts. Existing storage charts still work.

## Compare storage with Linux

**Badger Disk Usage** counts regular files in the resolved agent directory
and its numbered Badger segments. Active, closed and pending removal files
all count, including the catalog, lock and retained state. The chart and
housekeeping exclude the two [local password files](agent.md#local-postgresql-passwords).
A sibling agent
and old flat files in the parent belong to different directories.

Linux reports `st_blocks` in 512-byte units. A sparse value log can have a
logical length of almost 2 GiB while occupying only 4 KiB. YAMA skips
symlinks and counts each hard-linked file once. Keep the directory
dedicated to the agent. The store can reject unexpected files and links
to protect existing data.

Run `du -sk /srv/yama/data/yama-production` for a rough comparison in KiB.
Directory blocks and writes between checks can explain small differences.
The chart scans at startup and every 60 seconds. It repeats a measurement
between scans independently of `self_monitoring.interval`. An incomplete
scan leaves a gap. [Housekeeping](agent.md#storage-and-housekeeping)
uses the same definition on its own schedule even when sampling is off.

Compare **Total** with the two dashed guides. **Retention limit** shows
the configured size budget. **Cleanup target** is 95% of that budget.
For example, a decimal 1 GB budget appears as about 953.7 MiB with a
906.0 MiB target. Each sample preserves the settings in force at that time.
The guides disappear while size cleanup is disabled. Writes, compaction
and pinned segments can temporarily keep the total above the limit.

| Series | Files | Example in KiB |
| --- | --- | ---: |
| SST | Sorted tables (`.sst`) | 0 |
| Value log | Value logs (`.vlog`) | 4 |
| Memtable WAL | Write-ahead logs for in-memory tables (`.mem`) | 584 |
| Other | Remaining files such as DISCARD, KEYREGISTRY, LOCK and MANIFEST | 16 |
| Total | Sum of all four groups | 604 |

**Badger Storage Growth** shows the net change in allocated space divided
by elapsed hours. It requires the current reading and a baseline at or
just before one hour ago in the same run. Missing intermediate readings
do not prevent this calculation. Compaction can make growth negative. Earlier
development builds recorded logical lengths. Those readings appear as gaps
on the disk usage and growth charts after an upgrade. Other series keep
their history.

**Filesystem Space** shows the whole volume. Used equals total
minus free space. Available excludes blocks reserved for privileged users.
**Filesystem Utilization** shows 100 times used divided by total, with
guides at 80% and 90%. Other applications can fill the volume even when
Badger stays small. Check Available before estimating time to exhaustion.

## Compare sources

**Badger Logical Size by Source** estimates the combined length of live
keys and values. Each line describes data held by this agent.

| Line | What the estimate covers |
| --- | --- |
| Self-monitoring | Retained samples, launches and earlier size snapshots |
| Operating System | OS history across all agent hosts in this directory, combined without host labels when present (0.16.0+) |
| `host:port/database` | One current or previous PostgreSQL target, including metric records, mappings and its source registration |
| Unassigned | Legacy or other records without an identifiable source, when present |

Select a line in the legend to rescale the graph for that source. The same
database name on two servers produces separate lines. An idle source can
still occupy space. Its first measurement includes existing data, with a gap
beforehand. Upgrading does not reconstruct past sizes.

### How the counters recover

YAMA registers each new series in the active Badger segment and tracks
committed size changes in memory. A checkpoint saves the totals and the
last covered timestamp of each series. At rotation the agent saves the
closed segment's totals in its catalog. The graph combines active and
closed segments with retained state. A retirement removes the old
contribution once, even if a reader still needs the files. The logical
totals exclude accounting metadata.

Normal appends to a known series need no extra persistent counter write
or disk sync. A new registration, a late point or an
overwrite can affect data that a checkpoint already covers.
YAMA writes the combined correction in the same transaction. The next
checkpoint absorbs those corrections. When its deadline coincides with
a size measurement, both share one transaction. The snapshot itself
contributes to subsequent measurements.

At orderly shutdown YAMA saves a final checkpoint after all writers stop.
A clean restart reads the checkpoint and catalog. After an interruption,
YAMA uses the previous checkpoint and corrections, then seeks past each
series boundary to count the surviving newer records. Collection can
continue during this step. A second interruption leaves recovery data
intact. Recovery uses the series recorded in Badger, including those
removed from `metrics.yaml` or belonging to an earlier database.

**Initializing** means the first complete measurement is pending. The cost
depends on the series count, recent records, index access and cache state.
A failed checkpoint can extend the period that needs replay. Badger can
also use memory for its own caches, mapped files and compaction. This
mechanism does not impose an RSS limit. YAMA keeps Badger's default
write synchronization policy. Recovery covers the data that Badger can
restore. A host power failure can lose recent writes.

**Unavailable** means the recovery metadata is missing or invalid, or
reading recent data failed. Check the [agent logs](logging.md#diagnose-self-monitoring).
YAMA preserves the existing history and skips an automatic full scan.
A segment with untrusted totals leaves the graph unavailable until all
remaining contributions can be trusted. A later segment can continue
saving its own checkpoints. If necessary, preserve the existing child
and use a new agent name for a fresh start.

Badger shares files between sources.
Compression, indexes, free blocks and older versions can move disk usage
in either direction relative to the sum. For example, retention can lower
a source line before an active reader releases the retired files. Compare `du` with
**Badger Disk Usage**.

Access to this graph or its [history query](api.md#read-agent-health-and-history)
reveals host, port and database names for earlier sources as well as the
current target. Keep both endpoints within the trusted monitoring network.

## Manage history and rollback

Self history follows the agent directory across launches and PostgreSQL
target changes. Database readings remain source-specific. Global
[housekeeping](agent.md#storage-and-housekeeping) controls all records,
including launches and size snapshots. The default retention is 30 days
with a 1 GB target. Size pressure can remove older records sooner.
A narrower chart range only changes what you read.

Version 0.15.0 starts a fresh child directory. Remove the obsolete
`self_monitoring.retention` and `self_monitoring.retention_check_interval`
keys before starting. Keep old flat files and the former YAML for
[rollback](agent.md#upgrade-and-rollback). These files still consume space
outside the new agent budget. The dashboard requires no YAML change.
