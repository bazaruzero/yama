# Monitor the agent

[Documentation](README.md)

Open [Agents → Self monitor → View](dashboard.md#inspect-agent-health)
to investigate the selected `yama` process, its collector and its data
directory. Each agent has its own history even when several agents
watch the same database. The web server and PostgreSQL processes are
outside the process measurements.

## Configure sampling

Agent 0.14.0 uses these defaults when the section is omitted. Edit the
top level of [config.yaml](../configs/config.yaml.example) and restart
`yama` to change them.

```yaml
self_monitoring:
  enabled: true
  interval: 5s
  retention: 7d
  retention_check_interval: 1h
  cgroup_io: auto
  storage_by_source:
    enabled: true
    checkpoint_interval: 60s
```

Use positive duration strings or integer seconds. The minimum interval
is 1s. Retention also accepts whole days such as `7d`. The sampler runs
independently of query schedules and statistics logs. It uses existing
connection and retry observations without extra SQL, probes or connections.

Set `enabled: false` to stop sampling, launch recording and cleanup.
This hides existing self history and live status from both self endpoints.
Stored records remain on disk. Normal database collection and dashboards
continue. Re-enabling applies the current retention to earlier records.

To disable only the [logical storage breakdown](#compare-sources), set
`self_monitoring.storage_by_source.enabled` to `false` and restart. This
stops new size measurements. The panel shows **Disabled** and the agent
hides previous source labels and sizes on that route. Cleanup still
expires old snapshots. Disk usage, growth, other charts and ordinary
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
Lengthen the interval to reduce sampling work, shorten retention to bound
history, or close unused chart categories to reduce reads.

For capacity planning, a full 0.14.0 snapshot holds 73 values of 8 bytes
each. Seven uninterrupted days of full snapshots would produce about
67.4 MiB of raw values at 5s or 336.8 MiB at 1s. Actual disk usage depends
on keys, launch records, minute size snapshots, compression, compaction
and cleanup timing. Each size snapshot holds one count per source and
the self count, plus an unassigned count when needed.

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
- **Performance** shows query and full collection times for successful
  jobs and queue wait for started jobs. Compare time-weighted running
  and pending counts and their peaks with worker and pool limits.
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
sets the unit before the dashboard averages samples for display. Zooming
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

## Compare storage with Linux

**Badger Disk Usage** counts the blocks allocated to regular files directly
in `storage.data_dir`, including database metrics and self history. Linux
reports `st_blocks` in 512-byte units. A sparse value log can have a logical
length of almost 2 GiB while occupying only 4 KiB. The agent reads directory
entries and file metadata at startup and every 60 seconds. It skips symlinks
and subdirectories and counts hard links once. Keep this directory dedicated
to YAMA because unrelated regular files also contribute to the total.

In a typical flat Badger directory, compare the graph with `du -skc -- *`
run inside that directory. The command excludes hidden files by default.
The worker includes hidden regular files. The command reports KiB, so
convert its output to the graph's unit. Allow for writes between checks.
The graph repeats the last reading until the next scan, independently of
`self_monitoring.interval`. An incomplete scan leaves a gap.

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
| `host:port/database` | One current or previous PostgreSQL target, including metric records, mappings and its source registration |
| Unassigned | Legacy or other records without an identifiable source, when present |

Select a line in the legend to rescale the graph for that source. The same
database name on two servers produces separate lines. An idle source can
still occupy space. Its first measurement includes existing data, with a gap
beforehand. Upgrading does not reconstruct past sizes.

### How the counters recover

Start with an empty Badger directory for this breakdown. YAMA initializes
the counters before registering the first database. It records each new
series in a persistent catalog and tracks committed size changes in memory.
A checkpoint saves the totals and the last covered timestamp of each
series. Checkpoints and the catalog use the same Badger directory and are
excluded from the graph and from retention cleanup.

Normal appends to a known series need no extra persistent counter write
or disk sync. A new registration, a late point, an overwrite or a batch
of retention deletes can affect data that a checkpoint already covers.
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
Directories created by older builds without this catalog can still serve
ordinary metrics. To start a new breakdown, preserve that directory and
configure a separate empty `storage.data_dir`. Previous history stays in
the original directory. Do not mix writes from older agents with a
directory that uses the new counters.

Badger shares files between sources.
Compression, indexes, free blocks and older versions can move disk usage
in either direction relative to the sum. For example, retention can lower
the self line before compaction releases any space. Compare `du` with
**Badger Disk Usage**.

Access to this graph or its [history query](api.md#read-agent-health-and-history)
reveals host, port and database names for earlier sources as well as the
current target. Keep both endpoints within the trusted monitoring network.

## Manage history and rollback

Self history follows `storage.data_dir` across launches and PostgreSQL
target changes. Database readings remain source-specific. Reads exclude
expired samples and launches immediately. Cleanup deletes expired self
keys in batches at startup and then at `retention_check_interval`.
Badger can reclaim space later. Shortening retention can permanently
remove older self records.

Upgrade either binary first. Use both at 0.14.0 or later for the page.
No migration command or dashboard YAML is required.

Before [rolling back the agent](agent.md#upgrade-and-rollback) to a version
before 0.14.0, stop it and leave the original data directory untouched.
Remove the entire `self_monitoring` section and point `storage.data_dir`
to a separate empty directory. Older agents reject unknown fields and
can add series without updating the catalog, silently skewing storage totals.
When upgrading again, stop the older agent and restore the original path
and configuration. History collected during rollback stays separate.
