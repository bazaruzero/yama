# Apply evidence

## Baseline and compatibility

The baseline `make test` passed at `a484155cf1ea9a22c845750e2adbee7a6739f490`
with Go 1.27.1 on Debian under WSL. The original agent was rebuilt with
`CGO_ENABLED=0` from a local archive of that commit. The candidate came
from `make build` in the working checkout.

Nine separate agent processes shared one disposable directory on ext4.
Each process used the same agent name and target, a reserved loopback
port without a PostgreSQL listener, an ephemeral loopback API, one-second
self sampling and disabled housekeeping with a 16-second age setting for
frequent rotation. No production server or existing data was used.

For each start, check the INFO `storage_opened` event, read the `rss` series
from `/api/v1/self-monitoring/history` through the new sample and compare
all previously observed timestamps and values. Send SIGTERM, wait for
exit 0 and inspect each segment's MANIFEST with Badger's read-only
`ReplayManifestFile`. Check the codec on new tables and stability of
the codecs on surviving tables.

| Agent | YAML selection | New tables | Codec | Samples read |
| --- | --- | ---: | --- | ---: |
| 0.16.0 | omitted | 3 | Snappy | 1 |
| 0.17.0-dev | zstd-1 | 3 | Zstd | 2 |
| 0.17.0-dev | none | 3 | None | 3 |
| 0.17.0-dev | zstd-3 | 3 | Zstd | 4 |
| 0.17.0-dev | snappy | 3 | Snappy | 5 |
| 0.17.0-dev | zstd-6 | 3 | Zstd | 6 |
| 0.17.0-dev | zstd-10 | 3 | Zstd | 7 |
| 0.17.0-dev | omitted | 3 | Snappy | 8 |
| 0.16.0 | omitted | 3 | Snappy | 9 |

All checks passed. The run ended with 27 SSTs in 19 segments containing
tables. The manifest identifies the codec family. The store tests check
the exact Zstd level on the writer. The previous agent was always given
its compatible configuration without the new field.

## Measurements and portability

The Linux fixture used three separate runs per method. The measured
workload, commands, per-column medians and caveats are in
`docs/storage-compression.md`. A control pass in a different order
reproduced the allocated byte counts for every method. Timings and peak
RSS varied. The fixture synthesizes agent data without a PostgreSQL server.

On Windows amd64, the native test binaries for `internal/config`,
`internal/store` and `cmd/yama` passed with `-test.run=Compression`.
The test assertions account for the quoted Windows configuration path
and the resolved storage directory. The Linux benchmark widens the RSS
counter to `int64`. The store test package also compiled for Linux 386
and ARM. Those two targets were compile checks only.

## Project checks

On Debian under WSL, `make build`, `make check-version`, `make lint`
and `make test` passed. Both binaries reported `0.17.0-dev`. A fresh
`go test -race -count=1 ./internal/config ./internal/store ./cmd/yama`
passed. The bridge schema and all ten items in
`openspec validate --all --strict` passed.
