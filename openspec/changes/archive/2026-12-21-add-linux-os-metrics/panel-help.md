# OS panel help

Use the same English descriptions in `configs/graphs.yaml.example` and
`sandbox/graphs.yaml`. Keep units in the plot when the display scale
changes with the selected range. The entries below follow dashboard order.

## Host Information

Shows the machine running YAMA at the end of the selected period. CPU counts logical processors. Memory is total usable RAM. Addresses include all interfaces visible to the agent. Each timestamp shows the latest recorded change to that field. Select a row to see its history.

## CPU Utilization

Total shows the percentage of time outside Idle across all logical CPUs. It includes IOWait and Steal even when their lines are hidden. IOWait tracks idle time with outstanding IO. Steal shows time the hypervisor gave to other workloads.

## Load Average

The 1, 5 and 15 minute averages include runnable tasks and tasks in uninterruptible wait, often for IO. Compare with CPU Count. If load rises while CPU usage stays low, check IO Latency.

## Memory Utilization

Shows the percentage of usable RAM in use, calculated as 100 × (Total − Available) / Total. Linux includes reclaimable memory in its estimate of Available. Check Swap Activity if utilization stays high.

## Memory Usage

Used equals Total minus Available. Free counts unused RAM. Available estimates how much memory applications can allocate without swapping. Cached and Buffers overlap other readings, so adding all lines would double-count memory.

## Memory Writeback

Dirty is the amount of modified memory waiting to be written. Writeback is the amount currently being written. If Dirty keeps growing, compare write throughput and latency on the devices carrying database files.

## Swap Usage

Shows total, used and free swap space. Used swap can remain high long after memory pressure subsides. Check Swap Activity to see whether pages are moving during the selected period.

## Swap Activity

Shows the volume of memory paged in from swap and out to swap per second. Both directions are nonnegative. Repeated spikes in both directions alongside low available memory can indicate sustained memory pressure.

## Network Interface Traffic

Shows received (IN) and transmitted (OUT) bytes per second on each interface. Both lines use the same scale. A bond and its member interfaces can report the same traffic.

## Network Interface Packets

Shows received (IN) and transmitted (OUT) packets per second on each interface. Compare both directions with Network Interface Traffic. A higher packet rate at similar throughput usually means smaller packets.

## Network Interface Errors/Drops

Shows receive and transmit errors and dropped packets per second on each interface. All rates are positive or zero. Compare spikes with packet rates to identify the affected interface and direction.

## IO Latency

Shows mean time per completed read or write, including queue time. A gap means no operations completed in that direction or a reading was unavailable. Short spikes can disappear in a long-range average.

## IOPS

Shows completed reads and writes per second for each block device. Both directions are nonnegative. The same IO can pass through a logical volume, a RAID array and a disk. Compare those layers separately.

## IO Traffic

Shows bytes read and written per second at each block device. Both directions are nonnegative. Rising throughput at a steady operation rate suggests larger requests. Cache hits can keep disk traffic below database read volume.

## IO Utilization

Shows the percentage of elapsed time with IO in progress on each device. SSDs and RAID arrays can handle requests in parallel. Check latency and throughput before concluding that a busy device is saturated.
