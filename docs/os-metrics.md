# Monitor the Linux host

[Documentation](README.md) · [Agent](agent.md) · [Graphs](graphs.md#os-panels) · [API](api.md#read-linux-host-metrics)

The **OS** panels show the machine running `yama`. If PostgreSQL
runs elsewhere, these charts describe the collector's end of the connection.
To inspect the agent process alone, use [Self monitor](self-monitoring.md).

## Enable one group

1. Use both binaries at 0.16.0 or later. For an existing installation,
   [save a rollback copy](#upgrade-and-rollback) first. Restrict the API
   and dashboard to trusted readers. For local use, bind `api.listen` to
   `127.0.0.1:19260` and `ui.listen` to `127.0.0.1:19269`.
2. In the [agent template](../configs/config.yaml.example), change only
   `os_metrics.cpu` to `true`. In an older config without that section,
   add the following at the top level and restart `yama`.

   ```yaml
   os_metrics:
     cpu: true
   ```

3. Use the [dashboard template](../configs/graphs.yaml.example) or copy
   the desired [OS panels](graphs.md#os-panels) into the graph
   file for this agent. Restart `yama-web` after changing its file.
4. Open the agent's main dashboard and expand **OS**.
   **Load Average** can appear immediately. **CPU Utilization** needs
   two readings. Wait one interval (10s in the template) and refresh.
   Other groups stay disabled. Use the **i** beside a title for help.

Omitting `os_metrics`, using `os_metrics: {}` or leaving every switch false
starts no OS worker. Each omitted group is off. To enable all five, replace
the section with this example.

```yaml
os_metrics:
  host_info: true
  cpu: true
  memory: true
  network: true
  io: true
  interval: 5s
  # network_interfaces: [bond0, lo]
  # io_devices: [nvme0n1, vg_pg-data]
```

The [primary sandbox](../sandbox/config.yaml) enables all five groups and
inherits 5s from `collector.interval`. Its [graphs](../sandbox/graphs.yaml)
keep the SQL panels alongside the OS category. The UAT agent and its graph
override stay SQL-only.

## Sampling and access

The four performance groups share `os_metrics.interval`, a duration or
integer seconds. Omit it to inherit `collector.interval`. Set an explicit
interval of at least 1s if SQL runs faster than that. The inherited minimum
applies only when a performance group is on. An explicit interval must
always be at least 1s. `host_info` checks at startup, on host changes and
every minute regardless of this setting.

Only Linux runs the sampler. All platforms validate the configuration.
The agent reads local procfs, sysfs, interface metadata and system files
with ordinary permissions. It runs no shell commands, network probes or
extra SQL. Container namespaces and restricted mounts can expose just part
of the machine or show host totals that exceed a container's quota.

**Host Information exposes infrastructure details**, including the hostname,
distribution, kernel, boot time and every visible assigned IPv4 and IPv6
address. This includes loopback, link-local and container addresses even
when their traffic is excluded. Leave `host_info` off to withhold these
fields from OS requests. Other groups can still reveal capacity, interface
and device names. Protect the store and backups as well as both listeners.

One worker skips missed ticks. Sampling continues through temporary
PostgreSQL outages and with self-monitoring disabled. The first reading
establishes counter baselines. Rates use actual elapsed time. A reset,
missing counter, detected replacement, restart or host change requires a
new baseline for affected rates. A gap means no measurement. A measured
zero means no increase over a valid interval. Check [OS logs](logging.md#diagnose-linux-host-sampling)
for persistent gaps.

## Select interfaces and devices

Omit the lists for automatic discovery. Each explicit list **replaces**
automatic selection in its group. Use distinct literal, case-sensitive
names without surrounding whitespace, control characters or path separators.
Empty lists, empty names, `.` and `..` are invalid even for disabled groups.
Missing names can appear later. A list alone never enables collection.

- **Network** excludes `lo`, names starting with `docker`, `veth`, `cni`
  or `flannel` and `br-` followed by exactly twelve hexadecimal digits.
  Bonds, VLANs, tunnels and other bridges remain eligible. To include
  loopback and only one other link, use `network_interfaces: [lo, eth0]`.
- **IO** selects whole devices including virtual disks, software RAID
  and device mapper. It skips partitions, loop, RAM, zram, optical and
  unclassified devices. To include a partition, use a kernel name such as
  `io_devices: [nvme0n1p1]`. Use device names without `/dev/` prefixes
  or mount paths. A mapper name and its kernel name select the device
  only once. A known mapping appears as `vg_pg-data (dm-0)`. Use `dm-0`
  if mapper metadata is unavailable.

Each sample can include up to 128 network interfaces and 256 block devices
after filtering. If a group exceeds its limit, the entire group is empty
for that sample. Narrow the selection with `network_interfaces` or
`io_devices`. Device metadata refreshes when membership
changes and at least once per minute. A replacement that reuses the same
visible identifiers can be indistinguishable from the original device.

## Identify the host

Within one agent directory, OS history follows the normalized hostname
and its kind. The agent lowercases ASCII letters and removes one trailing
dot. It prefers a qualified kernel name. For a short name it looks for one
unambiguous qualified canonical name in `/etc/hosts` with that exact alias.
It makes no DNS queries. It rechecks the kernel name each cycle and resolves
the identity at startup, on a name change and every minute.

Without a unique match the agent uses a separate short-name identity.
The FQDN row marks it as **short hostname**. Switching between short and
qualified names separates histories. Returning to a previous name and kind
reopens its retained readings. An IP change updates the table only. With
no usable name, OS collection pauses and retries independently.

**Reusing a name can combine different machines' readings**, especially
for short names. When copying a closed store, verify the destination name
or use a fresh directory. Changing PostgreSQL targets preserves OS history
in the same store. A blank `agent.name` includes the PostgreSQL port in the
directory name. To keep the directory through a port change, set a stable
explicit name matching the existing suffix after `yama-` and check
`storage_opened` at restart.

A live view opened without `host_id` can follow a changed host after
discarding old OS charts and table history. Saved links can pin the host.
If it differs, check the deployment before choosing **Use current host**.
A host-only change leaves SQL panels usable. A PostgreSQL source conflict
still affects the whole view. With `host_info` off, use the configured
agent to identify the deployment. The opaque host ID checks consistency.

## Read the panels

The table shows the latest known value of each field through the selected
end time. YAMA saves first observations and changes only, even across
restarts. A timestamp can predate the window. An unreadable field keeps
its last observation or shows no data. Select a row for the endpoint values
and changes in that period. Boot time and observation times display in
the browser's timezone.

| Host Information | Catalog name | Value |
| --- | --- | --- |
| FQDN | `host.fqdn` | Qualified name or short fallback |
| IP Addresses | `host.ip_addresses` | All visible addresses |
| Operating System | `host.os` | Distribution from os-release |
| Kernel Version | `host.kernel` | Running kernel release |
| System Boot Time | `host.boot_time` | OS boot instant from `btime` |
| CPU | `host.cpu` | Logical processors |
| Memory | `host.memory` | Total usable RAM in bytes |

For each named chart, combine the prefix and each suffix below. For
example, `cpu.` and `user` give `cpu.user`. Use the exact family names
for devices and interfaces. Units below are the API and threshold units.

| Chart | Prefix and suffixes or family | Unit |
| --- | --- | --- |
| CPU Utilization | `cpu.` total, user, nice, system, iowait, irq, softirq, steal | % |
| Load Average | `load.` avg1, avg5, avg15, cpu_count | count |
| Memory Utilization | `memory.utilization` | % |
| Memory Usage | `memory.` total, used, available, free, cached, buffers | B |
| Memory Writeback | `memory.` dirty, writeback | B |
| Swap Usage | `swap.` total, used, free | B |
| Swap Activity | `swap.` in, out | B/s |
| Network Interface Traffic | `network.traffic` | B/s |
| Network Interface Packets | `network.packets` | packets/s |
| Network Interface Errors/Drops | `network.errors_drops` | events/s |
| IO Latency | `io.latency` | ms |
| IOPS | `io.iops` | IOPS |
| IO Traffic | `io.traffic` | B/s |
| IO Utilization | `io.utilization` | % |

- **CPU** divides each mode's increase by the sum of the increases in the
  first eight modes of the aggregate `cpu` row in `/proc/stat` over the same
  interval. Idle contributes only to the denominator. Guest time is
  already included. **Total** adds all seven non-idle shares, including
  IOWait and Steal. Hiding any of the seven lines leaves Total unchanged.
  A fully idle interval shows 0%. A missing mode leaves a gap in Total.
  Compare the 1, 5 and 15 minute load averages with **CPU Count**,
  hidden initially in the legend. Load includes uninterruptible waits,
  so check IO if load rises without a matching increase in CPU time.
- **Memory** includes swap. Used RAM equals `MemTotal − MemAvailable`.
  Divide by total and multiply by 100 for utilization. Cache, buffers
  and available memory overlap. Dirty pages await writing and writeback
  is underway. Used swap equals total minus free. Activity multiplies
  page counter changes by the system page size per elapsed second.
- **Network** uses `/proc/net/dev`. IN and OUT are separate nonnegative
  lines on the same scale for both bytes and packets. Compare RX Errors,
  TX Errors, RX Drops and TX Drops with packet rates. A bond and its
  members may count the same traffic.
- **IO** uses `/proc/diskstats`. Read and Write show completions per
  second, throughput in 512-byte sectors converted to bytes per second,
  or total request milliseconds including queue time divided by completions.
  With no completions, latency has a gap even when IOPS is zero. Utilization
  is 100 times busy milliseconds divided by elapsed milliseconds. Parallel
  devices can remain responsive at 100%. Compare layers separately to
  avoid counting one request at multiple levels.

[Zoom](charts.md#drag-to-zoom) to investigate spikes hidden by interval
averages. The largest visible original reading sets a common display unit
for sizes, byte rates or latency. Hiding a line or zooming can change the
unit. For a [response limit](api.md#read-linux-host-metrics), shorten the
period or narrow the collection filters.

## Estimate cost and retention

At 5s, each enabled performance group can produce 17,280 samples per day.
At 1s that rises to 86,400. Each network or IO sample can contain many
members. Start with a longer interval and select only useful groups and
devices. Compare process CPU, resident memory, bytes written and allocated
disk growth with sampling off, at 5s and at 1s under the same workload.
Allow for startup and compaction. Closing a category reduces dashboard
reads while collection continues.

SQL, self and OS data share [housekeeping](agent.md#storage-and-housekeeping)
limits, even for disabled groups. The default 1 GB target can shorten the
30-day window for all three. Check **Operating System** in
[Badger Logical Size by Source](self-monitoring.md#compare-sources) for the
combined OS contribution. Housekeeping can retain the last known host
field as state after its raw history expires. Its original timestamp stays
intact and it adds no new change to a history page.

## Upgrade and rollback

1. Stop the agent. Save its complete closed directory, both binaries and
   their YAML files before enabling any group. Keep one writer per store.
2. Upgrade both programs to 0.16.0 or later before adding their new YAML.
   Existing 0.15.0 settings still work. An older dashboard cannot load
   `source: os`. A new dashboard shows OS panels as unsupported with an
   older agent and continues serving SQL. An unsupported platform or a
   disabled group also affects only the relevant panels.
3. Enable the desired groups, restart and verify the [discovery headers](api.md#read-linux-host-metrics),
   recent readings and expected host. Restart again to check retained
   history. Unchanged host fields should keep their original timestamps.
4. To stop collection on the current version, disable the groups and
   restart. This hides their retained observations from OS reads. To
   downgrade, stop both programs, restore the previous binaries and YAML
   and use the pre-enable copy or a fresh directory. Older readers can
   reject stores with OS series. A restored copy lacks later observations.
