# Storage load observations

These are local engineering measurements on Debian under WSL, Go 1.27.1,
linux/amd64, Intel Core i7-8650U and 7.7 GiB of guest RAM. The fixture uses
a temporary directory on the Linux disk. No PostgreSQL server or live agent
data is involved. The workload intentionally stresses file allocation.

## Reproduce

Use an isolated Linux filesystem with several gigabytes free for temporary
test data and a writable Go cache. Set `TMPDIR` to a directory on that
filesystem. Each run has its own temporary root and process. For the flat
baseline, export revision `41feac6be92c1370af8d4f694eb1c925c141c1cc`
and copy only the shared test workload into its store package. This
keeps the original query implementation and all original production code.

```sh
baseline=$(mktemp -d)
git archive 41feac6 go.mod go.sum internal | tar -x -C "$baseline"
cp internal/store/housekeeping_load_linux_test.go "$baseline/internal/store/"
(cd "$baseline" && YAMA_STORE_LOAD=flat go test ./internal/store -run '^$' -bench '^BenchmarkStoragePressureFlat$' -benchtime=1x -count=1 -timeout=3m)
YAMA_STORE_LOAD=segments go test ./internal/store -run '^$' -bench '^BenchmarkStoragePressureSegments$' -benchtime=1x -count=1 -timeout=3m
go test ./internal/store -run '^$' -bench '^BenchmarkSegmentRead$' -benchmem
```

Each of 17,600 transactions writes one high-entropy 64 KiB text value and
one numeric reading. Both modes maintain logical accounting. The baseline
uses the original single-store path and materializes its numeric query.
The segmented path runs the worker with a 1,000,000,000 byte target, a
five-minute periodic interval and no age limit. A final check settles
space pressure after the writer stops. The fixture samples allocated blocks
every 128 transactions and at worker scans. The sampled peak can miss a
shorter spike. The final allocation precedes shutdown.

| Measurement | Flat store | Segmented store |
| --- | ---: | ---: |
| Sampled peak, bytes | 1,514,496,000 | 1,016,684,544 |
| Final allocation, bytes | 1,514,496,000 | 968,134,656 |
| Numeric readings retained | 17,600 | 14,718 |
| Write phase, seconds | 10.98 | 14.97 |
| Median write, microseconds | 417.2 | 250.9 |
| Write p99, milliseconds | 2.338 | 0.654 |
| Longest observed write, milliseconds | 183 | 457 |
| Process CPU, user plus system seconds | 46.68 | 9.95 |
| Peak process RSS, KiB | 5,442,752 | 396,356 |
| Process input / output blocks | 0 / 7,497,712 | 0 / 2,277,456 |
| Reopen and recover, milliseconds | 50.0 | 37.7 |
| First full numeric read, milliseconds | 22.6 | 272.9 |
| Mean of three following reads, milliseconds | 17.7 | 25.8 |

The table uses a sequential pair of isolated runs. The segmented path
spent more wall time on writing and had a longer worst observed pause.
It used fewer CPU seconds and output blocks. The baseline's background
compaction can continue after the write phase. Timing and peak RSS vary
with filesystem activity and scheduling. In a separate run with concurrent
tests the segmented store reached 1,011,748,864 bytes and used 467,580 KiB
peak RSS. Its first and repeated reads took 579.3 and 110.7 ms.

The final settings use a 4 MiB active block cache, at most two 1 MiB
historical block caches and a 32 KiB threshold for the value log. An
earlier run with the default inline threshold observed 761,920 KiB peak
RSS, 4,534,864 output blocks and a longest write of 1,026 ms. Moving
large values out of the in-memory tables reduces work when sealing this
text-heavy fixture. These cache sizes do not bound total RSS.

The sampled peak in the paired run was 1.67% over the target. The
worker retires through 95% when pressure starts. Later writes can fill
some of that space before the next intervention. There is no guaranteed
overshoot ceiling. A delayed reader, a burst, a sync failure or a large
observation can delay reclamation.

The first read starts with closed Badger handles after a reopen. The OS
page cache was left intact. Timing includes opening historical handles and
visiting all retained numeric readings, without JSON or network transfer.
The two stores have different retained lengths. Process resource counters
include initialization, readback and shutdown and reflect filesystem
caching. Production latency depends on the workload and the filesystem.
No server-side aggregation is applied.

## Recheck after segment selection changes

After adding the sealed series index and limiting read references, a
further run of the same 17,600 transactions on ext4 reached 1,016,676,352
bytes and finished at 968,056,832 bytes. It kept 14,717 numeric readings.
Writing took 13.29 seconds. Median, p99 and maximum write times were
206 microseconds, 562 microseconds and 350 milliseconds. The process used
7.86 CPU seconds, 460,320 KiB peak RSS and 2,277,664 output blocks.
Reopening took 26.2 ms. First and repeated full reads measured 272.8 ms
and 28.1 ms.

In `TestSparseComparisonsSkipUnrelatedSegments`, two unchanged series in
the first of six sealed segments previously required 18 historical handle
borrows per poll, dropping to 15 after retirement. With the series index
the same poll takes at most two borrows before retirement and none once
the predecessor state has been saved. A borrow can reuse an open handle.

## Numeric endpoint and client

Run `go test -bench . -benchmem ./internal/api ./internal/web/agent`.
The HTTP benchmark issues a request for 10,000 one-second readings
against an in-memory scoped store. The client reads the same number
of points from a local HTTP fixture. The baseline was measured before
changing the numeric path. Neither benchmark includes chart rendering.

| Operation | Before, B/op | After, B/op | Before, ms | After, ms |
| --- | ---: | ---: | ---: | ---: |
| Encode numeric history | 6,777,305 | 1,560,221 | 9.49 | 3.46 |
| Decode numeric history | 2,697,878 | 1,821,551 | 8.93 | 12.68 |

Allocated bytes per operation fell by 77% on the agent and 32% on
the dashboard. Incremental decoding was slower in this run. These
timings are sensitive to other activity in the VM. The response buffer
and final client series still scale with the raw point count. The
client validates each point before decoding the next one. Both paths
discard partial results if an error occurs.
