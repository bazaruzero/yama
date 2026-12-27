package server

import (
	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/web/config"
)

// The order of the categories, panels and series is part of the built-in page.
// Machine names select agent columns. All operator-facing text lives here.
func selfGraphs() []config.Graph {
	const displayUnit = " Before averaging, the graph finds the largest absolute value across visible series in the selected period. This sets one unit for the graph ("

	var graphs []config.Graph
	type line struct{ key, label string }
	category := "Process CPU"
	add := func(name, unit, description string, lines ...line) {
		g := config.Graph{Name: name, Category: category, Unit: unit, Description: description, MetricLabels: map[string]string{}}
		for _, s := range lines {
			g.Metric = append(g.Metric, s.key)
			g.MetricLabels[s.key] = s.label
		}
		graphs = append(graphs, g)
	}
	add("Process CPU Usage", "%",
		"Linux getrusage measures user and kernel CPU time across all YAMA threads. Each line shows the increase in CPU seconds divided by elapsed seconds times 100. Total adds user and system time. One fully occupied logical processor is 100%. Parallel work can exceed 100%. Compare equal workloads on either side of a launch marker.",
		line{"cpu_user", "User"}, line{"cpu_system", "System"}, line{"cpu_total", "Total"})
	add("Process CPU Share of Host", "%",
		"User, system and total process CPU percentages from getrusage divided by the number of logical CPUs listed in /proc/stat. On an eight-CPU host, one busy CPU accounts for 12.500%. This measures the share of visible host capacity. A container CPU quota can be much smaller.",
		line{"host_user", "User"}, line{"host_system", "System"}, line{"host_total", "Total"})

	category = "Process Memory"
	add("Resident Memory and Swap", "MiB",
		"Linux /proc/self/status reports the resident set size (RSS). Anonymous, file-backed and shared memory are components of RSS. File-backed pages can include Badger mappings. Swap is shown separately and is outside RSS. The kernel estimates these counts and other processes can share pages."+displayUnit+"B to EiB in powers of 1024). If all readings are zero, the graph uses MiB.",
		line{"rss", "RSS"}, line{"anon", "Anonymous"}, line{"file", "File-backed"}, line{"shared", "Shared"}, line{"swap", "Swap"})
	add("Go Heap", "MiB",
		"Go runtime heap gauges. Allocated includes objects awaiting collection. Live is the last GC estimate of reachable objects. Goal is the target for the next cycle. Released counts unused heap pages returned to the OS. The lines overlap and exclude file mappings and most runtime overhead, so their sum cannot explain RSS."+displayUnit+"B to EiB in powers of 1024). If all readings are zero, the graph uses MiB.",
		line{"heap_alloc", "Allocated"}, line{"heap_live", "Live"}, line{"heap_goal", "Goal"}, line{"heap_released", "Released"})
	add("Go Allocation Rate", "MiB/s",
		"Increase in cumulative Go heap allocations divided by actual sample time. The counter includes objects freed between samples. A high rate with stable live heap points to allocation churn. Compare against GC cycles and CPU before attributing growth to a leak."+displayUnit+"B/s to EiB/s in powers of 1024). If all readings are zero, the graph uses MiB/s.",
		line{"alloc_rate", "Allocated"})

	category = "Process I/O"
	add("Disk Throughput", "KiB/s",
		"Deltas of read_bytes, write_bytes and cancelled_write_bytes in /proc/self/io per elapsed second. Linux attributes storage activity to the process. Cancelled writes reflect discarded dirty pages, potentially dirtied elsewhere. Keep them separate. Cache hits, buffering and writeback affect comparisons with device counters."+displayUnit+"B/s to EiB/s in powers of 1024). If all readings are zero, the graph uses KiB/s.",
		line{"disk_read", "Read"}, line{"disk_write", "Write"}, line{"disk_cancel", "Cancelled writes"})
	add("Logical I/O Throughput", "KiB/s",
		"Changes in rchar and wchar from /proc/self/io per elapsed second. Counts bytes transferred through read and write interfaces, including cached data, sockets and pipes. High logical throughput with little disk activity can be normal. Memory-mapped access need not appear here."+displayUnit+"B/s to EiB/s in powers of 1024). If all readings are zero, the graph uses KiB/s.",
		line{"logical_read", "Read"}, line{"logical_write", "Write"})
	add("I/O System Calls", "calls/s",
		"Linux /proc/self/io syscr and syscw deltas divided by elapsed seconds count read and write system calls. Calls can target cached files, sockets or pipes. A call may produce zero or multiple block requests. Compare with logical throughput to identify many small operations.",
		line{"sys_read", "Read"}, line{"sys_write", "Write"})
	add("Block IOPS", "IOPS",
		"Read and write operations per second from device counter changes in cgroup v2 io.stat (rios and wios). These count block operations for the cgroup, including any other members. Auto requires evidence of isolation. Enabled relies on operator-confirmed isolation. Missing access, a reset or uncertain attribution leaves a gap. System calls are never substituted.",
		line{"iops_read", "Read"}, line{"iops_write", "Write"})

	category = "Metrics Collection"
	add("Collection Throughput", "per second",
		"Interval counts divided by elapsed seconds. Successful jobs count each scheduled query once, including grouped queries. Collected values count individual results across columns and dynamic keys. Stored values count committed writes after changes_only filtering. Compare the gaps to see expansion and suppression. Self-monitoring and OS samples are excluded.",
		line{"jobs", "Successful jobs"}, line{"values", "Collected values"}, line{"stored", "Stored values"})
	add("Collection Errors", "jobs/s",
		"Scheduler failures, timeouts and skipped runs per elapsed second. Timeouts are a subset of failures. A skip means a job was already pending or running when due. A grouped failure counts once under its parent. A retry pause suspends scheduling, so a quiet chart alone does not prove database health.",
		line{"failed", "Failed"}, line{"timeouts", "Timeouts"}, line{"skipped", "Skipped"})
	add("Metric Health", "jobs",
		"Each enabled job counts once, including a group with several outputs. Healthy means the last attempt succeeded, Failing means it failed and Untested means no attempt has finished in this run. Suspended covers source outages, jobs with no matching SQL for the server version and restricted jobs on a server with an excluded role or an unknown role. Earlier incidents stay in the live failure table until recovery.",
		line{"healthy", "Healthy"}, line{"failing", "Failing"}, line{"untested", "Untested"}, line{"suspended", "Suspended"})

	category = "Collection Performance"
	add("Query Duration", "ms",
		"Arithmetic mean and maximum of the collector's measured query time for successful parent jobs completed during the interval. This is client-observed latency, including database round trips. It excludes the scheduler queue. No successes leave a gap. A high maximum can reveal an isolated slow query."+displayUnit+"ns, µs, ms or s). If all readings are zero, the graph uses ms.",
		line{"query_avg", "Average"}, line{"query_max", "Maximum"})
	add("Collection Duration", "ms",
		"Mean and longest execution time among successful jobs completed in the interval. Includes query work, result handling and persistence after the job starts. Compare with query duration to investigate storage costs. The two maxima may belong to different jobs. Failed jobs are excluded."+displayUnit+"ns, µs, ms or s). If all readings are zero, the graph uses ms.",
		line{"collection_avg", "Average"}, line{"collection_max", "Maximum"})
	add("Collection Queue Wait Time", "ms",
		"Average and maximum time from admission to the scheduler queue until a worker starts the job. Each start contributes once, regardless of its eventual result. Jobs still waiting appear in the pending count. Rising waits near the worker limit indicate contention. No starts leave a gap."+displayUnit+"ns, µs, ms or s). If all readings are zero, the graph uses ms.",
		line{"wait_avg", "Average"}, line{"wait_max", "Maximum"})
	add("Collection Workers", "jobs",
		"The scheduler integrates time spent at each running and pending job count, then divides by elapsed time. Peaks are the highest counts reached in the interval, even between samples. Compare average and peak running counts with the worker limit. A growing pending queue can explain delayed collection.",
		line{"running_avg", "Running avg"}, line{"running_max", "Running peak"}, line{"pending_avg", "Pending avg"}, line{"pending_max", "Pending peak"}, line{"workers", "Worker limit"})
	add("PostgreSQL Connection Pool", "connections",
		"Instantaneous pgx pool counts for the existing collector. Acquired connections are checked out, idle ones are ready, and total can include connections being created. Maximum is the configured limit. Compare saturation with queue delays. When no pool exists only the limit is available. Sampling opens no connections.",
		line{"acquired", "Acquired"}, line{"idle", "Idle"}, line{"connections", "Total"}, line{"max_connections", "Maximum"})

	category = "PostgreSQL Connectivity"
	add("PostgreSQL Connectivity", "state",
		"Collector connection state at each sample. A value of 1 means a pool is connected and 0 means disconnected or reconnecting. Shaded intervals indicate observed downtime. Short disruptions between samples can be missed. The state comes from ordinary collection and retry activity without an additional probe.",
		line{"connected", "Connected"})
	add("PostgreSQL Reconnection Attempts", "attempts",
		"Number of PostgreSQL reconnection attempts started during each sampling interval. This is a count per interval. The live summary counts attempts in the current outage. Retry backoff can leave intervals at zero while the agent is still disconnected. Compare alongside the connectivity chart.",
		line{"retries", "Attempts"})

	category = "Storage"
	add("Badger Disk Usage", "KiB",
		"Disk space allocated to this agent directory under storage.data_dir. The measurement includes the catalog, active and closed Badger segments and files pending removal. SST (.sst) holds sorted tables, Value log (.vlog) holds values, Memtable WAL (.mem) records pending writes and Other includes metadata and lock files. Total sums all four groups across SQL, self and OS history. Linux counts allocated blocks like du, so a sparse 2 GiB file can use only 4 KiB. YAMA checks at startup and every 60 seconds. Samples repeat the last reading between checks. Dashed guides show the size policy at each sample. Above the Retention limit, housekeeping aims to reduce allocation to the Cleanup target. Writes and pending removals can keep Total above either guide. Both guides disappear while the limit is off."+displayUnit+"B to EiB in powers of 1024). If all readings are zero, the graph uses KiB.",
		line{"lsm", "SST"}, line{"vlog", "Value log"}, line{"memtable_wal", "Memtable WAL"}, line{"badger_other", "Other"}, line{"size", "Total"},
		line{"hk_limit", "Retention limit"}, line{"hk_target", "Cleanup target"})
	graphs[len(graphs)-1].MetricColors = map[string]string{"hk_limit": "#81365c", "hk_target": "#007577"}
	add("Badger Storage Growth", "MiB/h",
		"Net change in the allocated Total from Badger Disk Usage. Every 60 seconds YAMA subtracts the baseline at or just before one hour ago from the current reading and divides by elapsed hours. Both readings are required, so growth is unavailable for the first hour after each start. Compaction and file deletion can make growth negative. A flat line can coexist with ongoing writes."+displayUnit+"B/h to EiB/h in powers of 1024). If all readings are zero, the graph uses MiB/h.",
		line{"growth", "Net growth"})
	add("Badger Logical Size by Source", "MiB",
		"Estimated logical size of live Badger keys and values across all segments, including retained state for unchanged readings. Self-monitoring includes samples, launch records and earlier size snapshots. Operating System combines retained OS data from all agent hosts in this directory. Each host:port/database line includes metrics, mappings and registration for a current or previous PostgreSQL source. Unassigned covers records with no known owner. A clean restart reuses saved counts. Initializing means the first complete estimate is pending. After an interruption, YAMA reads only the records beyond each series checkpoint and applies corrections for earlier data. Unavailable means accounting metadata is missing or invalid, or recovery failed. Disabled means storage_by_source.enabled is off. Turning off this switch or self-monitoring stops size samples and panel access. Internal accounting and checkpoints continue. YAMA records the first complete estimate and updates it every 60 seconds. Recovery metadata is excluded. Shared files, compression, indexes and obsolete versions explain why the sum can differ from Badger Disk Usage. Select one line to inspect a small source."+displayUnit+"B to EiB in powers of 1024). If all readings are zero, the graph uses MiB.",
		line{selfmon.StorageBySource, "Self-monitoring"})
	add("Filesystem Space", "GiB",
		"Linux statfs reports space for the entire filesystem containing the agent directory. Total is its capacity. Used is total minus free space and includes files from every application on the volume. Available is the space an unprivileged process can use. Reserved blocks can make Used plus Available smaller than Total. Compare Available with Badger Storage Growth when planning capacity."+displayUnit+"B to EiB in powers of 1024). If all readings are zero, the graph uses GiB.",
		line{"fs_total", "Total"}, line{"fs_used", "Used"}, line{"fs_available", "Available"})
	add("Filesystem Utilization", "%",
		"Share of the entire filesystem used by all applications on the volume containing the agent directory. YAMA takes total and free blocks from Linux statfs and calculates 100 × (total − free) / total. The dashed lines mark warning at 80% and critical at 90%. Reserved blocks can limit writes below 100%. Check Available on Filesystem Space for the space open to YAMA.",
		line{"fs_percent", "Used"})
	graphs[len(graphs)-1].Thresholds = []config.Threshold{
		{Value: 80, Label: "Warning", ColorHex: "#aa6700", LineStyle: "dashed"},
		{Value: 90, Label: "Critical", ColorHex: "#a12b36", LineStyle: "dashed"},
	}

	category = "Housekeeping"
	add("Housekeeping Duration", "ms",
		"Elapsed time for retention checks and Badger segment rotations. Each line shows the longest completed operation of its kind since the previous sample. A gap means no duration was recorded. Compare peaks with changes in segment counts. Dense intervals keep the maximum for each line. The largest visible duration sets the unit (ns, µs, ms or s).",
		line{"hk_check_ms", "Check"}, line{"hk_rotation_ms", "Rotation"})
	add("Housekeeping Space Reclaimed", "MiB",
		"Net reduction in allocated disk space measured across cleanups. Age and Size show cleanups triggered by one limit. Age and size counts a cleanup triggered by both limits once. Each column sums the reductions for its reason over the displayed interval. Concurrent writes can offset removals. Zero means no measured reduction and a gap means the amount is unknown. The largest visible sample sets the unit (B to EiB in powers of 1024).",
		line{"hk_freed_age", "Age"}, line{"hk_freed_size", "Size"}, line{"hk_freed_both", "Age and size"})
	graphs[len(graphs)-1].ColumnChart = true
	graphs[len(graphs)-1].Transparency = new(100)
	add("Badger Segments", "segments",
		"Segment counts from the agent's storage catalog at each sample. Active accepts writes. Closed segments still serve history. Segments pending removal have left history but can occupy disk until readers finish and deletion succeeds. Compare a persistent backlog with Badger Disk Usage.",
		line{"hk_active", "Active"}, line{"hk_closed", "Closed"}, line{"hk_pending", "Pending removal"})
	add("Badger Retention Depth", "days",
		"Configured retention shows the age limit in days when enabled. Available history measures days since the oldest visible raw record across this agent, excluding preserved state and expired or retired records. New stores, sparse collection and size cleanup can shorten the observed span. Individual series may cover less time.",
		line{"hk_retention_days", "Configured retention"}, line{"hk_history_days", "Available history"})

	category = "Runtime Diagnostics"
	add("Goroutines and OS Threads", "count",
		"The Go runtime reports goroutines, including waiting ones. Linux /proc/self/status reports OS threads. Many goroutines can share a thread. Persistent growth under steady workload may indicate blocked work. Compare both counts with active workers and connection usage before inferring a leak.",
		line{"goroutines", "Goroutines"}, line{"threads", "OS threads"})
	add("Garbage Collection Activity", "cycles/s",
		"Changes in automatic and forced Go garbage collection cycle counters divided by elapsed seconds. Automatic cycles respond to allocation and memory pressure. Forced cycles are explicit requests. More cycles with a stable live heap can reflect rapid allocation. The sampler never requests a collection.",
		line{"gc_auto", "Automatic"}, line{"gc_forced", "Forced"})
	add("Garbage Collection Pauses", "ms/s",
		"Change in the Go runtime's cumulative GC pause time per elapsed second. This measures aggregate stop-the-world time during the interval. Concurrent garbage collection CPU time is separate. Short individual pauses can add up, and one high sample does not give the longest pause."+displayUnit+"ns/s, µs/s or ms/s). If all readings are zero, the graph uses ms/s.",
		line{"gc_pause", "Pause time"})
	add("Context Switches", "switches/s",
		"Process-wide getrusage counters for voluntary and involuntary context switches divided as deltas by elapsed seconds. Voluntary switches often follow blocking I/O. Involuntary switches may reflect CPU contention. These are Linux scheduling events. Go can switch goroutines without a kernel context switch.",
		line{"voluntary", "Voluntary"}, line{"involuntary", "Involuntary"})
	add("Page Faults", "faults/s",
		"Minor and major page fault deltas per second across YAMA threads from getrusage. Minor faults need no disk read. Major faults can require I/O, including faults on mapped files. Compare with RSS and disk reads. Faults are normal memory management events and are distinct from collection errors.",
		line{"minor_faults", "Minor"}, line{"major_faults", "Major"})
	add("Open File Descriptors", "descriptors",
		"Open entries in /proc/self/fd excluding the descriptor used to count them, alongside the process soft RLIMIT_NOFILE limit. Files, sockets and pipes all count. Sampling can race an open or close. An unlimited or unreadable limit has no line. Sustained growth toward the limit can disrupt collection.",
		line{"fd_open", "Open"}, line{"fd_limit", "Soft limit"})
	return graphs
}
