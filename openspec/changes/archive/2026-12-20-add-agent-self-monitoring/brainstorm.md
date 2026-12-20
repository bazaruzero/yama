# Agent self-monitoring

Starting commit `e1429198275e702fc478d613c157fb397ea44966` on main, version 0.13.0.
The maintainer authorized implementation through apply after these twenty decisions.
Keep the reviewed work active and uncommitted. Only the agent measures itself in this change.

## Purpose and approaches

A PostgreSQL DBA needs to compare the cost of collecting the same workload before and
after upgrading YAMA, and diagnose missing data without logging into a host.
Follow pidstat's model of sampling counters inside the process. Shell commands and
extra SQL add their own load. A RAM ring loses the comparison on restart. Another
database adds memory, files and maintenance. Use the existing Badger database with
an independent chronology. Expiring records when they are written would prevent a
new retention policy from applying to old records. Use bounded time-based cleanup.

## Decisions from the discussion

1. Support services, containers and manual launches as an ordinary Linux user.
   Read only the process's own counters, the existing filesystem, runtime, pool and
   storage statistics. No new system services, privileges, probes, system changes,
   external commands, temporary files or process scans. Show Unavailable if a source
   is missing. Compare disabled, normal and one-second operation under like workloads.
2. Use the existing Badger instance. Keep seven days by default, set by
   `self_monitoring.retention`.
3. Enable by default. Sample every 5s by default, independently of SQL and log reports.
   Accept `self_monitoring.interval` down to 1s. Use actual elapsed time for rates.
4. Plot successful jobs, individual collected values and persisted values per second
   together. Count a group once, expand columns and dynamic keys, respect changes_only
   for writes. Never include self samples in these counters.
5. Show failures, timeouts and skips per second plus current metric health. Show
   currently failing jobs with last success, first failure, consecutive failure count
   and safe reason. Clear on recovery. One failed group has one parent incident.
6. Apply retention to all self history on reads and clean up in the background at
   startup and every `self_monitoring.retention_check_interval` (default 1h).
   Do not promise immediate disk reclamation or touch PostgreSQL history.
7. When disabled, stop sampling, history access and cleanup. Retain stored data and
   apply the current policy on reactivation. Storage accounting stays active.
8. Follow storage.data_dir across changes of agent name, monitored database and
   build. Mark starts and upgrades on charts with timestamp, version and revision.
   Do not derive rates across restarts.
9. Two CPU panels show user, system and total to three decimal places with 100%
   representing one logical processor or the host's CPU capacity respectively.
   Explain sources, units, calculations, relationships, interpretation and limitations
   in every chart's built-in English description.
10. Plot resident memory and swap, allocated/live/goal/released Go heap and allocation
    rate. Distinguish mapped files from anonymous memory.
11. Show disk and logical throughput separately, including cancelled writes on disk
    throughput. Separate read/write syscall rates and cgroup read/write IOPS.
12. Following the maintainer's disk usage check, show allocated blocks for SST,
    value log, memtable WAL, other files and their total. Refresh on startup and
    every 60 seconds. Show net growth over a moving hour, filesystem total, used
    and available space and percent used with 80% and 90% lines.
13. Include successful job query and collection times, queue wait, worker activity
    and connection pool counts. No extra connections.
14. Include goroutines and OS threads, automatic/forced GC rates, GC pause time per second,
    context switches, faults and descriptors with their soft limit.
15. Integrate running and queued counts over elapsed time, record each maximum
    and show the worker limit. A short peak must survive an idle sample boundary.
16. Continue sampling during PostgreSQL outages. Show connection status, last connect,
    downtime, attempts, safe cause and retry time. Chart connectivity and retry attempts
    per interval, shade outages and mark suspended jobs separately from failures.
17. `self_monitoring.cgroup_io` accepts auto (default, conservative isolation),
    enabled (operator confirms isolation) or disabled (skip cgroup reads). No fabricated
    zeros. Do not enable controllers or change host policy.
18. Show live agent information and a collapsible failures table above 30 built-in
    charts in eight initially closed categories. Fetch panel data only on demand.
19. Preserve normal chart behavior including zoom, legends, descriptions, focused
    tabs, 15m initial range, existing refresh.interval and user controls. Do not use
    the sampling period to set refresh. No web configuration additions.
20. Add a final Self monitor column with accessible SVG icons and hints for View,
    Disabled, Unavailable and Unsupported. Carry enabled/disabled in the
    Yama-Self-Monitoring response header of existing source checks. Older agents
    lack the header. Keep the existing source body and checks.

During review the maintainer asked how several GiB of Badger data would
look on a KiB axis. Use one automatic unit for each size, byte rate or
duration plot. Select it from the magnitude of the largest visible reading
in the chosen period. Keep percentages, operation rates, states and counts
in their original units. Do not change agent collection or stored values.

The maintainer also requested a storage breakdown for self-monitoring and
each PostgreSQL database previously monitored in this directory. Shared
files prevent direct assignment of allocated blocks. Show estimated live
key and value bytes on a separate logical-size chart and keep the existing
disk usage measurement. Identify each source by host, port and database.

Review found that scanning four million scalar points at each start used
most of one logical CPU in the local fixture. The maintainer approved a
persistent checkpoint, low-impact recovery, a visible initialization state
and a separate default-on switch. Avoid adding a write for every metric.
Keep both the agent example and sandbox configuration in sync.

Following the memory measurements, the maintainer confirmed new deployments
start with empty directories. Replace the full scan with per-series recovery,
including after abrupt termination. Keep logical accounting active even when
sampling or the breakdown is disabled. Checkpoint every 60s by default, with a
10s minimum. Keep the chart on a separate one-minute cadence. If recovery
metadata is missing from an existing store or cannot be trusted, report
Unavailable and keep ordinary history usable.

## Implementation choices left to the builder

Use isolated self routes and a versioned compact snapshot, bounded reads and cleanup,
safe failure/recovery reporting and explicit missing values. Reuse dashboard controls
and source validation for the current connection while keeping self history independent
of the database. Preserve the existing diagnostic policy for both executables. Keep
diagnostics, UI text, tests and documentation in English. No history of SQL, credentials,
raw errors or workload values belongs in self monitoring.
