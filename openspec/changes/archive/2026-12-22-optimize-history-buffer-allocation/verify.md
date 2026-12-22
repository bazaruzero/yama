# Verification report for optimize-history-buffer-allocation

Verified on 2026-12-22 at 09:05 UTC by Codex after maintainer approval
and the requested patch version update.

## 1. Structural validation

- [x] `openspec schema validate superpowers-bridge` passed.
- [x] `openspec validate --all --json` returned ten valid items.
- [x] `openspec validate --all --strict` passed the active change and all nine specifications.

## 2. Task completion

All four [tasks](tasks.md) and seven [plan steps](plan.md) are checked.
In a disposable copy based on the approved working tree, Go 1.27.1 on
Debian WSL passed `make build`, `make check-version`, `make lint` and
`make test`. A fresh race run passed with
`go test -race -count=1 ./internal/store -run 'HistoryBuffer|SegmentRanges'`.

The working checkout also passed `make check-version` with the active
patch proposal. Both uncommitted builds reported `0.17.1-dev` and API v1
with `--version`. The baseline was `0.17.0`. No diagnostic, dependency,
configuration or data format change was required.

## 3. Delta spec sync state

| Capability | Requirement | Scenarios | Before archive |
| --- | --- | ---: | --- |
| metric-storage | Bounded reservation during history reads | 3 | Needs sync |

The requirement heading was absent from the main storage specification.
Archive will add it once.

## 4. Design and specification coherence

| Scenario | Implementation and evidence |
| --- | --- |
| Empty and single-record reads | `TestHistoryBufferShortRanges` checks stream lengths through eight rows and the first reservation boundary. A self-history request can read ahead to find outage boundaries. |
| Multiple pages | `TestHistoryBufferReuse` checks timestamps, values and reuse across two 128-row pages. The second reservation requires an incoming value that no longer fits. |
| Uneven observations | `TestHistoryBufferWideThenNarrow` covers eight 3,968-byte values followed by one-byte values. `TestHistoryBufferUnevenText` covers a 129 KiB row and a refill at the 128 KiB cutoff in both directions. |

The [design](design.md) bounds speculative capacity per stream. It
preserves whole records, page cutoffs, cancellation and ordering. Task
review, full review and the version review left no blocking findings.

## 5. Implementation evidence

The [isolated evidence procedure](../../../../docs/development.md#isolated-commit-evidence)
kept the working branch at `6e7bc53a1fdfcccb09c4b29d26387c32dc320178`.
The disposable checkout had the same merge base with its local
`origin/main`. The bridge prechecks found one commit in
`6e7bc53..05ecd90` and four completed tasks. The disposable checkout
and index were clean.

All ten files matched the approved contents byte for byte, with 408
insertions and two deletions. The disposable copy used the same 100644
modes as Windows Git. Comparing the full-index binary diffs gave SHA-256
`3decd31ebbe91f8c6a43a5e4e18ff52dee21a2c52b64dc5092909bbb2941a5f8`.
The independent Windows Git tree matched the evidence tree
`8375ae5cd141f07e6a8036b9fd75cf92685d9727`.

The single final local commit also includes these reports, the synchronized
storage specification and the archive. No publication is part of this change.

## 6. Design artifact routing

No Markdown files were present under `docs/superpowers/specs/`.
The [brainstorm](brainstorm.md) and [design](design.md) stayed in OpenSpec.

## 7. Deferred manual checks and automated coverage

No steps were deferred. During Apply, two runs per codec compared isolated
agents against the original reader. Each process served ten panels every
five seconds for two minutes over the same 15-minute history, then ran
without refreshes for 125 seconds. The test used synthetic storage and a
loopback PostgreSQL fixture. Response bytes matched and collection reported
no failures, skips or timeouts.

| Compression | Original peak RSS, MiB | B1 peak RSS, MiB |
| --- | --- | --- |
| None | 100.9 / 99.8 | 74.4 / 74.2 |
| Snappy | 100.0 / 99.9 | 71.1 / 71.1 |
| Zstd level 1 | 99.5 / 100.0 | 71.8 / 71.2 |

In the first run, averages across codecs changed from 4.64 to 2.30 MiB
allocated per refresh and from 67.3 to 37.1 MiB RSS after recovery. Both
groups averaged one automatic GC cycle. CPU averaged 2.72% and 2.75%.
The mean of the per-process request p95 values was 18.1 and 19.5 ms.
Shared host timings do not establish a latency improvement. The separate
experimental process memory policy is outside B1.

## Overall Decision

- [x] ✅ PASS
- [ ] ⚠️ PASS WITH WARNINGS
- [ ] ❌ FAIL

Proceed to the retrospective and archive the storage requirement.
