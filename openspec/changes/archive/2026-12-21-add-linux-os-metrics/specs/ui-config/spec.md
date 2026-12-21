## Purpose

Let operators place Linux host information and charts in normal graph
files without reserving names in the PostgreSQL metric namespace.

## ADDED Requirements

### Requirement: Explicit OS graph source

A graph SHALL accept an optional `source: os` to select the host running
the agent. Omission SHALL retain existing PostgreSQL interpretation.
Validate references and compatible fields at startup without contacting
the agent. A single OS graph SHALL contain a named list with compatible
units from one group, a single dynamic line family, or a host information
table using the existing display labels. Preserve category, description
and applicable chart settings.

| Panel kind | Supported references |
| --- | --- |
| Host table | host.fqdn, host.ip_addresses, host.os, host.kernel, host.boot_time, host.cpu, host.memory |
| CPU percent | cpu.total, cpu.user, cpu.nice, cpu.system, cpu.iowait, cpu.irq, cpu.softirq, cpu.steal |
| Load | load.avg1, load.avg5, load.avg15, load.cpu_count |
| Memory percent | memory.utilization |
| Memory size | memory.total, memory.used, memory.available, memory.free, memory.cached, memory.buffers, memory.dirty, memory.writeback |
| Swap | swap.total, swap.used, swap.free for sizes, swap.in and swap.out for byte rates |
| Interface families | network.traffic, network.packets, network.errors_drops |
| Device families | io.latency, io.iops, io.traffic, io.utilization |

#### Scenario: Independent names
- **WHEN** two uniquely named panels refer to cpu.user and only one sets source to os
- **THEN** only that panel reads OS CPU time and the other still uses the configured SQL name

#### Scenario: Compatible graphs
- **WHEN** a file defines an OS host table, CPU lines including Total, named memory lines and line families
- **THEN** they load in file order while the agent is offline without SQL definitions for OS values

#### Scenario: Incompatible graph
- **WHEN** an OS graph uses unknown references, mixes units, mixes tables and charts, stacks a device family or CPU Total, converts a rate again or supplies a conflicting unit
- **THEN** the dashboard rejects the file identifying the graph and field
- **AND** an unknown, duplicate or null source also fails at startup
