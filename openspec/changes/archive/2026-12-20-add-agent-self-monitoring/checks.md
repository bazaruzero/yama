# Apply checks for agent self-monitoring

## Local workload

The comparison used a non-root account (UID 1000) in Debian on WSL, Linux
binaries built with CGO disabled and fresh temporary data directories. A
loopback PostgreSQL protocol fixture returned one integer for each of five
gauge queries every 250 ms. Each process warmed up for two seconds. The
harness checked source discovery at startup and read back the ordinary
values, status and self history after each 30-second measurement. No charts
were open during the timed section.

The CPU column is the change in user plus system ticks from the process
stat file divided by ticks per second and elapsed time, as a percentage
of one logical CPU. RSS is the mean of one external reading per second.
Rows appear in run order. The third series included a repeated default run
and a breakdown of anonymous and file-backed RSS.

| Run | Setting | Values | Snapshots | CPU (%) | RSS (MiB) |
| --- | --- | ---: | ---: | ---: | ---: |
| 1 | off | 595 | 0 | 3.500 | 17.61 |
| 1 | 5s | 595 | 6 | 2.867 | 18.21 |
| 1 | 1s | 595 | 30 | 3.300 | 18.72 |
| 2 | 1s | 595 | 30 | 3.833 | 18.82 |
| 2 | 5s | 595 | 6 | 3.800 | 101.21 |
| 2 | off | 595 | 0 | 3.200 | 17.40 |
| 3 | 5s | 595 | 6 | 2.033 | 18.41 |
| 3 | off | 595 | 0 | 2.933 | 17.88 |
| 3 | 1s | 595 | 30 | 3.967 | 18.78 |
| 3 | 5s | 600 | 6 | 4.533 | 101.45 |

The number of stored values varied by one five-job cycle. All enabled runs
returned the expected sample count and positive job throughput. The short
runs show considerable CPU variation. They cannot establish a precise
incremental CPU cost or predict production performance.

In the last run anonymous RSS was already 87.12 MiB three seconds after
startup, before the first periodic sample. File-backed RSS was 12.62 MiB.
A further 36 launches checked RSS half a second after discovery, before
the first periodic sample in either mode. RSS exceeded 90 MiB on 3 of 12
disabled launches, 3 of 12 default launches and 6 of 12 one-second launches.
The cause of this intermittent startup footprint is unresolved. Include
several restarts and comparable warm-up periods in production comparisons.

Linux process write_bytes did not advance during these short windows. That
counter cannot establish the storage cost of buffered writes. The current
fixed layout after storage feedback uses up to 73 eight-byte values per
snapshot. At 5s the raw values alone take about 67.4 MiB for seven days.
At 1s they take about 336.8 MiB. Keys, launches, compression and allocated file space
affect actual disk usage. Long-running storage and device IOPS still need
measurement on a representative Linux host with attributable counters.

## Integration

A separate loopback run used both Linux binaries and the same directory
across six launches. It checked a connected dashboard and CPU data, explicit
IOPS unavailability, disabled discovery and denied status access, then a
new database target on an unavailable port. The previous samples remained
visible with two launch markers, a downtime interval and suspended jobs.
After another restart, full and clipped requests agreed on the last
disconnected observation. A query entirely inside the shutdown interval
returned no outage. The earlier build had incorrectly shaded the whole gap.
Changing retention to two seconds hid old self samples while preserving the
database readings. Restoring seven days after the sweep did not bring the
expired data back.

The browser fixture uses an independent agent response simulator to make
timestamps, failed jobs, gaps, thresholds and restart markers repeatable.
Chrome checked directory discovery, initial collapsed categories, status
recovery, details disclosure, local chart zoom, precision, descriptions,
tooltips, thresholds and a narrow viewport. Test data is synthetic.
All 20 test files passed over two runs. The first 16 files completed with
347 passes before an interruption. The remaining four files ran again in
full with 106 passes, for 453 checks without counting partial runs twice.

## Allocated storage follow-up

The updated Linux agent ran as UID 1000 against a temporary Badger store
and a loopback PostgreSQL protocol fixture. The value log was 2,147,483,646
bytes long and occupied 4,096 bytes. The initial total was 24 KiB. A 512 KiB
test file was added to the temporary directory after the first snapshot.
All eleven 5s snapshots before the first minute kept the initial value.
The next scan reported 544 KiB (557,056 bytes), equal to GNU du over the
files. The four categories summed to the same number. Growth had no baseline.

Virtual-time tests exercise one-second cache reads, a failed scan, recovery,
an hour of disk measurements independent of regular samples and shutdown.
The browser fixture shows the maintainer's example of 4 KiB in the value log,
584 KiB in the memtable WAL and 16 KiB in other files, totaling 604 KiB.
The self-monitoring, chart unit and threshold browser suites passed 17 checks.
For both binaries, logging behavior stays unchanged. A missing scan uses
the same unavailable status as other inaccessible Linux measurements.

The six-launch check also exercised the updated Linux agent and web binary
together. The first disk total matched the API at 24 KiB, the volume chart
used GiB and growth showed the expected one-hour wait. During final review,
a real HTTP test reproduced a disconnected response on a history read
timeout. The regression now receives JSON 408. Only that error response
gets an extra second to write. The read deadline remains 30 seconds.

## Display unit follow-up

The web audit covered all 29 graphs. Eight byte-based panels and four
time-based panels select a shared unit. The other 17 keep their original
units. A 6,000-sample test verified that a single 1 GiB/h peak selects
GiB/h even when every plotted interval mean is lower.

Six Chrome suites passed 119 checks covering self-monitoring, chart units,
cached zoom, compact axes, rates and thresholds. A 604 KiB history switched
to GiB after a 3 GiB sample arrived. A covered zoom restored KiB without
another agent request. A 4 KiB value log remained nonzero next to the total.
A separate case checks that 0.03125 TiB displays identically before and
after local zoom. A fresh six-launch Linux run matched the API to the web
dashboard at 24 KiB. Neither binary changes its diagnostics for this update.

Final review added coverage for CPU rounding at 0.0625% and for history
windows ending before a new sampling failure. A current failure reason
belongs only to its matching missing sample. A valid older value remains
visible even if a previous agent build supplies a stale reason.

## Logical storage by source

The new tests failed before implementation on missing store and monitor
methods, rejected history queries, missing dynamic labels and 29 charts.
Focused store, monitor, API and web tests passed under the race detector.
The store tests compare totals against a full read of the fixture. They
cover overlapping startup writes and cleanup, replacement, suppression,
rollback, registration, grouped and dynamic writes. History checks cover
reopening a directory and expiring its old size records independently.

Six Linux agent starts against a temporary directory and protocol fixture
included a change of database with PostgreSQL offline. The API and web
graph showed both sources and a gap before the second one appeared.
Another live run recorded two estimates 60.00035 seconds apart. Self
history grew from 108 to 35,978 bytes and the test source from 219 to
31,302 bytes. These figures measure the fixture's logical records.

Before adding restart checkpoints, a temporary directory held 400,000 synthetic scalar points split
equally between two sources. The initial walk after reopening took about
244 ms on this WSL setup. One additional write then increased only the
intended source by the length of one key and its value. This run used a
recently written directory. It cannot predict startup time on a cold disk.

A 12-second comparison with the same five-job fixture after adding accounting
returned 235, 240 and 235 ordinary readings with monitoring off, at 5s and at
1s respectively. The corresponding CPU readings were 2.000%, 2.167% and
2.333% of one CPU, with 0, 2 and 12 periodic self snapshots. The short
sample and variable startup RSS still limit comparisons.

Chrome passed 17 checks across self-monitoring, chart units and thresholds.
An expanded browser check passed after review, selecting the previous
database and zooming across its first measurement. The gap triggered one
fresh read and the hidden source stayed hidden. The chart switched from
GiB to KiB when only self-monitoring was visible. The dashboard has 30
panels, 13 with adaptive units.

The final review found that a zoom entirely before a selected target
appeared could restore hidden sources. The new Go and Chrome checks
failed on that case. The fix preserves the explicit selection even if a
target disappears and skips local zoom when it cannot reconstruct that
selection. The rebuilt browser suite passed all 17 checks. The Linux
journey confirmed that selecting the newer source in the earlier period
returns an empty plot. Scoped re-review found no remaining issues.

Both binaries built. Version policy, lint, all Go tests and the full race
suite passed. Agent storage failures use the existing safe reporting path
with operation `usage`. The dashboard treats a 400 for the new selector
from earlier builds as unavailable.

## Earlier restart checkpoints and controlled initialization

The measurements in this section apply to the intermediate shutdown-only
checkpoint. The incremental recovery results below supersede them.

The new tests first failed for missing checkpoint methods, settings, lost
progress, the absent shutdown checkpoint and panel state handling. Focused
race tests passed for the store, agent process, configuration, monitor, API,
web client and server. The Chrome regression timed out waiting for the
initialization message on the earlier build. All 17 checks then passed,
including transitions from data to Initializing to Disabled and back.

### Write cost

A temporary ext4 directory in Debian WSL held 25,000 gauge points, one
descriptor and one metric mapping in each of four independent trials.
Two had logical tracking enabled and two disabled. All four runs used
25,000 commits to add the points. The enabled runs each added one final
checkpoint commit with 147 bytes of key and value. Directory allocation
was 4,513,792 bytes before the checkpoint and stayed the same immediately
afterward. After close all four directories occupied 577,536 bytes each.
This measurement counts allocated blocks. It cannot establish physical
device write amplification. Startup consumes an existing checkpoint with
one deletion. Normal minute history writes are separate from this test.

### Recovery and collection

A second fixture used four million synthetic numeric points in about 99 MiB
of SSTs and the Linux agent under an unprivileged account. Only the test
directory's SSTs received a cold-cache hint before each run. The local
PostgreSQL protocol fixture served 20 queries every 250 ms with four
connections. CPU covers the whole process in units of one logical CPU.
Read volume comes from Linux process accounting after API readiness.

| Run | First size from process launch | CPU | Read MiB | Jobs | Failed or skipped |
| --- | ---: | ---: | ---: | ---: | ---: |
| Breakdown disabled | Disabled | 5.35% | 0 | 180 | 0 |
| Initial rebuild | 74.042 s | 9.91% | 88.48 | 5,920 | 0 |
| Clean restart | 0.160 s | 3.90% | 0.25 | 180 | 0 |

The rebuild averaged 1.20 MiB/s of storage reads. RSS reached 309.8 MiB
at the end of that run and was 29.4 MiB at the end of the clean restart
test. Pacing spreads out work. It does not cap the block cache, memory,
CPU or physical bandwidth. Short comparison windows were about 2.05 seconds.
The setup cannot predict the exact cost on a busy production host.

The next clean restart also loaded counts, then the fixture forcibly
terminated that agent. Its successor returned Initializing without stale
measurements. A graceful stop preserved a partial baseline, verified
separately by reopening Badger and checking the cursor and final counts.
Turning off only the nested switch returned Disabled and preserved
collection. Diagnostics for the two lifecycle operations were checked at
all three log levels in JSON and text with injected private error details.

## Incremental recovery after maintainer review

The previous implementation failed the bounded replay and untrusted metadata
tests. The settings, cadence, storage state and label tests failed before the
corresponding changes. A disabled-agent shutdown test caught a call to the
inactive HTTP cancel function. The worker now shuts down independently.
Focused race tests passed for the store, monitor, command, API, config,
dashboard client and server. Chrome passed 53 checks covering the directory
including its narrow label, self-monitoring states, units and thresholds.
The Linux agent and dashboard passed a separate six-launch test of source
switches, page availability, outage gaps and shorter retention.

Four temporary ext4 trials under Debian WSL wrote 25,000 numeric points
to a single series. Two used the new accounting and two used the store
test harness without initialization as a control. All used exactly 25,000
point transactions. In the two tracked runs the explicit final checkpoint
wrote 265 key and value bytes across two records in one transaction. The
directory occupied 4,513,792 bytes before and after that checkpoint, then
577,536 bytes after close in all four trials. This does not measure device
write amplification. Catalog entries cost space once per series. The saved
boundary vector grows by eight bytes per series before JSON encoding.

The real agent ran without special permissions on four million seeded
numeric points in 64 series, about 99.4 MiB of SSTs. A loopback PostgreSQL
protocol fixture served 20 queries every 250 ms using four connections.
Only the temporary SST files received a cold-cache hint. Checkpoints ran
every 10s. Kill tests terminated only the spawned test agent. First size
measures the first recorded snapshot relative to process launch. Peak RSS
uses Linux VmHWM for the entire process.

| Run | First size | Observation | Peak RSS | Jobs | Failed or skipped |
| --- | ---: | ---: | ---: | ---: | ---: |
| Clean restart | 0.207 s | 2.2 s | 28.8 MiB | 180 | 0 |
| First forced stop | 0.185 s | 12.3 s | 35.6 MiB | 1,000 | 0 |
| Direct restart following SIGKILL, killed again | 0.308 s | 12.3 s | 41.5 MiB | 1,000 | 0 |
| Restart after verification | 0.230 s | 2.2 s | 35.3 MiB | 180 | 0 |
| Panel disabled, killed | Disabled | 12.3 s | 123.7 MiB | 1,000 | 0 |
| Panel re-enabled | 0.232 s | 2.2 s | 35.4 MiB | 180 | 0 |

A separate verifier opened the test storage after the second kill, after
the disabled run and after final close. The first two checkpoints lagged
the latest Badger revision by 180 and 200 respectively. All three sets of
recovered totals matched an independent enumeration of live user keys and
values for the two database sources and self-monitoring. Only the verifier
performed this full count. These short trials provide no memory ceiling
or guarantee about larger stores.

Another temporary directory held 224,000 text readings across 32 series
with 503.84 MiB of SSTs. The first size arrived after 0.877 s on a clean
start and 0.331 s on a direct restart following SIGKILL. Peak RSS was
140.1 and 60.6 MiB respectively during these 2.6 s windows. Both runs
completed 220 jobs without skips or failures. The verifier found matching
totals for all three owners after a second kill, with 200 Badger revisions
beyond the checkpoint. These results include normal Badger startup activity.

An isolated directory containing a source and a reading without accounting
metadata kept the old reading and accepted new readings from the live agent.
Other self samples were available. Only the breakdown returned unavailable
with empty history and no source descriptors. The dashboard rendered the
matching state and both Self monitor labels. The agent logged one sanitized
restore failure and no duplicate replay or shutdown failure.

With both switches off and a 10s checkpoint interval, the running agent
collected 47 points without publishing self history. After SIGKILL the
verifier found a periodic checkpoint seven revisions behind the visible
state and matching totals. After both switches were enabled the first
size sample included the previous points. No earlier samples were invented.

The scoped review found that overlapping legacy names could make the
iterator return already covered keys from a different series. Bounded
tests reproduced the issue for a suffix, an embedded zero, an empty name
and the reverse overlap. The corrected iterator jumps over unrelated
extensions and filters interleaved legacy keys by revision. Six overlap
cases including overflow and the full store race suite passed. These
tests count application visits. Badger can still read blocks containing
older versions while locating the requested records.
