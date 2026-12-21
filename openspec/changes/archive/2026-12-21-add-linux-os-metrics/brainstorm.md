# Linux metrics for the agent host

Base on main `4c7580cd7ea949ab2919dc95a36f3abbd6a12d69`, YAMA 0.15.0.
Keep this one change active and uncommitted after implementation. The
maintainer will review it before verification, archival and a single commit.

## The DBA's question

Was PostgreSQL slow because of CPU pressure, memory reclaim, network
problems or a busy device on the machine running YAMA? Compare the same
period on the main dashboard, including periods when PostgreSQL is
unreachable. Make each panel understandable without opening a guide.
The monitored PostgreSQL instance can be remote. Identify the agent's
machine explicitly. Keep process measurements on the self-monitoring page.

## Decisions from the discussion

1. Collect only on Linux. Omission of `os_metrics` leaves existing
   installations unchanged. No collector runs on Windows.
2. An omitted group is off, including in a partial mapping. Start with
   `cpu`, `memory`, `network` and `io` booleans. The interval decision
   changed during the discussion. Use an explicit `os_metrics.interval`
   when set and inherit `collector.interval` otherwise. Keep sampling
   independent of SQL, self-monitoring, log reports and viewers.
3. Aggregate CPU time over all logical CPUs. Plot User, Nice, System,
   IOWait, IRQ, SoftIRQ and Steal as lines with Idle omitted. Add a Total
   line for the sum of the seven modes, independent of legend selection.
   One fully occupied host represents 100%. Per-core series would
   increase the number of samples on large servers.
4. Plot load averages over 1, 5 and 15 minutes and a selectable CPU
   Count line. The user can hide the reference when it compresses the
   other lines.
5. Show Memory Utilization as a percentage of total RAM using
   `MemTotal - MemAvailable` for Used. In Memory Usage draw separate
   lines for Total, Used, Available, Free, Cached and Buffers. Values
   overlap. Give Dirty and Writeback their own Memory Writeback panel
   so that small changes remain visible.
6. Include Swap Usage with Total, Used and Free, and Swap Activity
   with incoming and outgoing page volume per second. Both belong to
   the memory group.
7. Omit loopback and common container interfaces by default. An explicit
   `network_interfaces` list replaces the automatic filter and can
   include excluded names. Discover changing interfaces without needing
   to edit a graph file.
8. Use regular lines for Network Interface Traffic and Network Interface Packets.
   Plot IN and OUT as separate nonnegative rates on the same scale.
   Network Interface Errors/Drops has separate, nonnegative receive
   and transmit error and drop rates for each interface.
9. Measure block devices. Mount paths can share an underlying device.
   Include whole disks, virtual disks, LVM/device mapper and software
   RAID by default. Exclude partitions and helper devices. An explicit
   `io_devices` list takes precedence and may select a partition.
   Never sum layers that may describe the same operation.
10. Accept both kernel and device mapper names in the list. Label a
    known mapping as `vg_pg-data (dm-0)`. Keep `dm-0` usable when
    the friendly name is unavailable.
11. Keep all four IO panels nonnegative. For each device show Read
    and Write for IO Latency (mean completion time including queuing),
    IOPS and IO Traffic. IO Utilization shows active time per device.
    An interval without completions has no latency for that direction.
12. A PostgreSQL source would split one host's timeline on a database
    change. A directory-wide timeline like self-monitoring could mix
    hosts after a move. The maintainer chose the agent machine's FQDN
    within the existing agent store. Keep the global housekeeping
    policy. Changing the resolved data directory still selects a
    different store. An explicit stable `agent.name` avoids a path
    change when the PostgreSQL port changes.
13. Try the local system name and an unambiguous canonical entry in
    `/etc/hosts`. Use a separate short-hostname identity with a log
    notice if no FQDN is available. Never invent a domain. DNS lookups
    introduce network traffic and a new failure mode. A mandatory
    operator override would prevent automatic collection on some hosts.

## The requested host table

Place OS first among named categories, below ungrouped tables. Start
with Host Information in OS. Use the existing table
experience with a cutoff and per-row history. The seven English labels are
FQDN, IP Addresses, Operating System, Kernel Version, System Boot Time,
CPU and Memory. Include every assigned IPv4 and IPv6 address visible to
the agent, independently of traffic filters. CPU counts logical CPUs and
Memory shows total usable RAM. Time refers to the operating system boot.
Use the proposed opt-in `host_info` group. Check on startup and every
minute and save changes only.

## Delivery and constraints

Provide the complete category in `configs/graphs.yaml.example` and
`sandbox/graphs.yaml`. Choose ordering, colors, units and English help for
all 14 charts and the table. Keep the help concise and include enough
context to interpret calculations, unusual results and limitations.
Match the agent example and sandbox settings. Keep existing dashboards
and SQL metric names usable.

Read only local counters and host metadata with ordinary permissions.
No external commands, additional SQL, network probes, file writes outside
ordinary YAMA storage and logging, or host reconfiguration. Preserve
measured zeros and represent unknown readings as gaps. Use elapsed time
between valid samples. Host changes, restarts, resets and disappearing
devices must not create fictitious spikes. Fit the change into existing
Badger segments, account for all data and keep reads bounded.

The builder will choose the encoding, read-only API and graph source
syntax, concrete default filters, sampling safeguards, error handling and
tests. The following design records those choices separately from the
maintainer's decisions.
