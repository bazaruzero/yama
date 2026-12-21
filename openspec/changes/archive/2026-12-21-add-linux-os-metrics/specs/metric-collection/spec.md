## Purpose

Describe the local host represented by an OS sample and the meaning of
each measurement.

## ADDED Requirements

### Requirement: Independent Linux host sampling

Only a Linux agent with an enabled group SHALL sample local OS metrics.
Use ordinary permissions and read-only local counters. Avoid additional
SQL, DNS queries, active network probes, subprocesses, scans of other
processes and system changes. Keep the work independent of SQL scheduling,
log windows, self-monitoring and UI requests. Use one UTC timestamp for
observations due together and elapsed time between valid measurements
for rates. Bound the work and serialize cycles. Finish before storage closes.

#### Scenario: Database outage
- **WHEN** the running agent is retrying PostgreSQL with self-monitoring off
- **THEN** enabled local sampling continues without consuming a database connection or changing SQL job statistics

#### Scenario: Unsupported platform
- **WHEN** a valid configuration enables OS groups on Windows or another non-Linux OS
- **THEN** the agent starts normally without OS readings, collection workers or recurring OS failures

#### Scenario: Partial loss or reset
- **WHEN** a counter is missing, decreases, changes identity or lacks a previous reading, or elapsed time is nonpositive
- **THEN** no rate crosses that boundary and unrelated valid measurements remain available
- **AND** a subsequent unchanged valid pair yields a measured zero

#### Scenario: Slow collection and shutdown
- **WHEN** another tick becomes due during sampling or the agent stops
- **THEN** unfinished work does not accumulate and shutdown drains OS activity before closing storage

### Requirement: Local host identity and information

The agent SHALL use its local FQDN when available, preferring a qualified
system hostname, then a unique qualified canonical entry matching the
short hostname in the local hosts file. Compare names case-insensitively
after removing a trailing root dot. Fall back to a distinct short-name
identity. Recheck local identity at startup, at least every minute and
on a detected system name change. The `host_info` group SHALL observe
the identity, assigned addresses, OS name and version, running kernel
release, OS boot time, logical CPU count and total usable RAM at startup,
on identity change and every 60 seconds.

#### Scenario: Ambiguous or missing name
- **WHEN** a short hostname has multiple distinct canonical names or none
- **THEN** the host uses its short name and reports the fallback
- **AND** if even the local name is unavailable the agent suspends only OS collection and retries identification

#### Scenario: Complete address list
- **WHEN** network traffic is disabled or filtered and host information is enabled
- **THEN** the table source includes all assigned local IPv4 and IPv6 addresses visible to the agent, including loopback
- **AND** a change in enumeration order alone produces no change in the stored value

#### Scenario: Agent restart
- **WHEN** the agent restarts without an operating system reboot
- **THEN** the reported boot time remains the OS boot instant

### Requirement: Host CPU and memory measurements

The CPU group SHALL report aggregate time shares for user, nice, system,
IOWait, IRQ, SoftIRQ and steal over all logical CPUs, plus the 1, 5 and
15 minute load averages and logical CPU count. Include idle time in the
denominator, count guest time once and omit per-core series. The memory
group SHALL report Total, Used, Available, Free, Cached, Buffers, Dirty
and Writeback in bytes, percent used, swap Total, Used and Free in bytes
and swap In and Out in bytes per second.

#### Scenario: Whole machine normalization
- **WHEN** one of four equivalent CPUs runs user work for the interval and the rest are idle
- **THEN** the user share is 25%, independently of the agent's own process usage

#### Scenario: Reclaimable memory
- **WHEN** total RAM is 16 GiB, available RAM is 6 GiB and free RAM is 1 GiB
- **THEN** Used is 10 GiB and Memory Utilization is 62.5%
- **AND** if available RAM becomes unknown both derived readings are absent while Free remains available

#### Scenario: Swap and writeback
- **WHEN** swap total exceeds swap free and two 4096-byte pages move out in four seconds
- **THEN** used swap equals total minus free and Swap Out is 2048 bytes per second
- **AND** Dirty and Writeback remain separate instantaneous byte counts

### Requirement: Interface and block device measurements

The network group SHALL provide received and transmitted bytes, packets,
errors and drops per second per selected interface. By default omit
the exact name lo, the prefixes docker, veth, cni and flannel, and
Docker bridges named br- followed by twelve hex digits. Keep ordinary
bonds, VLANs, bridges and tunnels. The IO group SHALL include whole
disks, virtual disks, device mapper and software RAID by default and
exclude partitions, loop, RAM, zram and optical drives. Explicit lists
SHALL override exclusions. Keep devices separate and never sum storage
layers. Match mapper and kernel names without double counting.

#### Scenario: Explicit exceptions and hotplug
- **WHEN** the configured interfaces include lo and a returning interface or a disk list selects a partition
- **THEN** only selected devices contribute and each new or returning member establishes its own baseline

#### Scenario: Positive network counters
- **WHEN** an interface sends 4096 bytes and drops four outgoing packets in two seconds
- **THEN** the recorded outgoing rates are positive 2048 bytes/s and 2 drops/s independently of display direction

#### Scenario: Read and write metrics
- **WHEN** a disk completes 20 reads over two seconds, spends 30 ms on them including queue time, reads 80 standard sectors, has 500 ms of busy time and completes no writes
- **THEN** it reports 10 read operations/s, 1.5 ms mean read latency, 20480 read bytes/s and 25% busy time
- **AND** write IOPS and write throughput are zero and write latency is absent

#### Scenario: Mapper identity
- **WHEN** the list includes both vg_pg-data and dm-0 for one mapping
- **THEN** the device occurs once with the friendly and kernel names when available
- **AND** a newly observed mapping cannot inherit a former mapping's counter baseline
