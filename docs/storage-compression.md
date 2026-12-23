# Choose storage compression

Agent 0.17.0 and later can compress the blocks in newly built Badger sorted
tables (SSTs). Omitting the setting selects Snappy. The [agent template](../configs/config.yaml.example)
and [main sandbox agent](../sandbox/config.yaml) explicitly select `zstd-1`.
To change methods, edit the agent configuration and restart.

```yaml
storage:
  data_dir: "./data"
  compression_method: zstd-1
```

Use exactly `none`, `snappy`, `zstd-1`, `zstd-3`, `zstd-6` or `zstd-10`.
An unsupported value fails configuration validation with exit status 78.
Check the agent's startup log at INFO or DEBUG for `component=storage`,
`event=storage_opened`, the expected `data_dir` and `compression_method`.
The ERROR level filters out this event. Query a metric over a range
spanning the restart and the next segment rotation to check your history.

Badger reads existing tables with the codec recorded for each table.
Restarting selects the method for subsequent table builds, including flushes
and normal compaction. It does not trigger a rewrite of closed segments.
To revert to Snappy, remove the key and restart with the same directory.
Before downgrading to 0.16.0, remove even an explicit `snappy` key because
the older YAML parser rejects it. For earlier releases, follow the
[version-specific rollback steps](agent.md#upgrade-and-rollback).

## Estimate how much space can change

Table blocks contain keys, small values and pointers to large values.
Encoded values at or above 32 KiB go to Badger's value log. The table codec
does not compress that payload, the memtable WAL or metadata. Gzip for
rotated application logs is controlled separately by `log.rotation.compress`.
The series' logical byte totals measure record sizes. For physical allocation,
check the **Badger Disk Usage** breakdown and compare the agent directory
with `du -sk /path/to/yama-production` on Linux. Directory blocks and writes
between measurements can account for differences. [Disk chart definitions](self-monitoring.md#compare-storage-with-linux).

A large SST share leaves more room for savings. If the value log dominates,
smaller tables can have little effect on the total. A size limit uses
allocated bytes, so reducing them can extend the history that fits before
size cleanup. Age limits, change filtering and whole-segment deletion still
apply. [Housekeeping settings](agent.md#storage-and-housekeeping).

## Measured allocation and cost

On this fixture, moving from Snappy to `zstd-1` saved 652 KiB (14% of
the directory). Moving from `zstd-1` to `zstd-10` saved a further
28 KiB with an additional 0.53 seconds of process CPU and 74 MiB of peak
RSS. On a host shared with PostgreSQL, compare these costs with the
available CPU, memory and collection interval.

The following sizes are allocated bytes after the final flush and close, before reopening.

| Method | SST | Value log | Memtable WAL | Other | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| `none` | 7,237,632 | 2,936,832 | 0 | 53,248 | 10,227,712 |
| `snappy` | 1,867,776 | 2,936,832 | 0 | 53,248 | 4,857,856 |
| `zstd-1` | 1,200,128 | 2,936,832 | 0 | 53,248 | 4,190,208 |
| `zstd-3` | 1,204,224 | 2,936,832 | 0 | 53,248 | 4,194,304 |
| `zstd-6` | 1,191,936 | 2,936,832 | 0 | 53,248 | 4,182,016 |
| `zstd-10` | 1,171,456 | 2,936,832 | 0 | 53,248 | 4,161,536 |

Wall and process measurements. Rotation shows the sum of two rotations.
Write includes both rotations and final close.

| Method | Write (ms) | Rotation (ms) | Restart (ms) | First read (ms) | Repeat read (ms) | CPU (ms) | Peak RSS (MiB) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `none` | 1052 | 229.6 | 100.8 | 47.9 | 41.8 | 1159 | 225.5 |
| `snappy` | 1140 | 244.3 | 25.4 | 75.7 | 42.5 | 1174 | 185.4 |
| `zstd-1` | 1019 | 227.6 | 17.4 | 70.1 | 43.6 | 1113 | 186.4 |
| `zstd-3` | 1078 | 231.3 | 25.5 | 84.1 | 45.7 | 1173 | 188.4 |
| `zstd-6` | 1083 | 220.6 | 25.8 | 69.7 | 45.3 | 1211 | 205.5 |
| `zstd-10` | 1318 | 341.3 | 14.0 | 67.2 | 47.1 | 1642 | 259.9 |

Latency per collection tick (µs) spans the SQL group, OS frame and self
sample writes together. Input generation and explicit rotation fall outside
these percentiles.

| Method | p50 | p95 | p99 |
| --- | ---: | ---: | ---: |
| `none` | 78.3 | 142.1 | 219.8 |
| `snappy` | 81.9 | 150.8 | 215.8 |
| `zstd-1` | 78.4 | 129.9 | 189.2 |
| `zstd-3` | 79.8 | 145.2 | 211.8 |
| `zstd-6` | 83.0 | 146.2 | 219.7 |
| `zstd-10` | 89.6 | 181.6 | 270.5 |

## Reproduce on Linux

From the repository root, use an empty temporary store for each run.
The benchmark creates and removes its own directory under `TMPDIR`.
Choose a disk-backed filesystem. The pinned Badger Zstd encoder initializes
its level once per process, so start a separate test process for each mode
and repeat. Compare per-column medians.

```sh
export CGO_ENABLED=0 GOMAXPROCS=2 TMPDIR=/var/tmp
findmnt -T "$TMPDIR" -no FSTYPE
for trial in 1 2 3; do
  for method in snappy none zstd-1 zstd-3 zstd-6 zstd-10; do
    echo "trial=$trial method=$method"
    YAMA_COMPRESSION="$method" go test ./internal/store -run '^$' \
      -bench '^BenchmarkStorageCompression$' -benchtime=1x -count=1 -timeout=3m
  done
done
```

These are medians of three runs per mode on Debian WSL2, Linux
6.6.87.2-microsoft-standard-WSL2, ext4, Intel Core i7-8650U, linux/amd64,
Go 1.27.1 and Badger v4.9.6. The measurements used one compiled test
binary with a fresh process and a fresh directory each run.

The [fixture](../internal/store/compression_linux_test.go) replays one day
at ten-second intervals without sleeps or a live PostgreSQL server. Each
of 8,640 ticks stores a counter, a gauge, a short status string, one
eight-category dynamic snapshot, one OS frame and one self sample. Every
hundredth tick, starting with the first, adds a 33,600-byte text value (87
in total). Logical accounting is enabled. Deletion and change filtering
are disabled. The writer rotates after ticks 2,880 and 5,760.

- Write wall time starts before input generation and ends after close
  flushes the final segment. Initial store setup falls outside it.
- Disk usage sums allocated file blocks in the closed agent directory.
  A running agent can also have a live WAL and temporary compaction files.
- Restart includes opening the store, initializing logical usage and
  binding the source. First and repeated reads each scan and validate the
  full retained range, including timestamps, counts and representative
  values across all three segments. The OS page cache stays warm after
  writes. First read includes opening historical handles on demand.
- CPU sums process user and system time from just before writing through
  the second read, including the allocation scan and reopen. Peak RSS is
  the process high-water mark through that read, including the Go runtime,
  Badger caches and the validation workload.

Repetitive text, fixed category counts, a single writer and three small
segments limit how far these figures generalize. High-cardinality data,
concurrent collection, colder reads and host contention can change the
ordering. Use a comparable workload and check the actual allocation on your
own host before sizing retention.
