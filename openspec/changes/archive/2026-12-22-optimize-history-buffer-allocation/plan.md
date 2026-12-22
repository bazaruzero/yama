# History buffer allocation implementation plan

> **For agentic workers:** Use superpowers:subagent-driven-development for the implementation task. Track steps here and in tasks.md.

**Goal** — Reduce allocation when reading Badger history across all stream types.

**Architecture** — Estimate the value capacity inside the shared page reader after a few observed rows. Reuse it for subsequent pages without changing the merge algorithm.

**Tech stack** — Go 1.27.1, Badger v4.9.6, Go tests, WSL Linux.

**Spec** — [Storage delta](specs/metric-storage/spec.md) and [design](design.md).

## Global Constraints

Work on the existing main checkout per AGENTS.md. No staging or commit until
maintainer approval. No YAML, logging, API, dependency, writer or format
changes. Existing cancellation and byte and row cutoffs stay in force. Do not
touch the running WSL agents or the sandbox launcher.

## Review Focus

- Empty or point reads must avoid page-sized reservations.
- A wide first value must not trigger an excessive estimate.
- A later oversized value must be copied intact.
- Refilling the same page must neither corrupt rows nor allocate a fresh buffer unnecessarily.
- Reverse reads and overlapping segments must preserve ordering and cancellation.

---

### Task 1: Bound history buffer growth across readers

**Files** — Change `internal/store/segment_read.go` and add
`internal/store/segment_buffer_test.go` for focused tests and benchmarks.

**Interfaces** — Keep `(*pageStream).load` and all public signatures unchanged.
Use a small internal helper only if it simplifies the sizing rule.

- [x] Write a real Badger regression test for copying a full self page. Demonstrate repeated backing allocations on the unmodified reader, e.g. by checking that later rows share the final backing array. Cover a refill, empty and singleton ranges, skewed widths including a record larger than 128 KiB, and reverse reading. Add `BenchmarkHistoryBuffer` with ReportAllocs for full self history and short and mixed cases.
- [x] Run `go test ./internal/store -run 'Buffer' -count=1` and capture the intended failure. Record `go test ./internal/store -run '^$' -bench BenchmarkHistoryBuffer -benchmem -count=3` on the old reader.
- [x] Reserve based on observed widths and page row limit after several records, using the 128 KiB page threshold as an overflow-safe cap on speculative capacity. Avoid speculative growth on tiny reads or repeated reservations on refill. Keep fallback growth for variable widths. Reuse the existing bound by naming it.
- [x] Recheck tests and benchmarks. Run `go test ./internal/store` including existing overlap and cancellation cases. Inspect the diff and hand off for independent review.

## Controller validation

- [x] Apply the maintainer's patch version decision. Set the shared `VERSION` to 0.17.1 from the 0.17.0 baseline, run `make check-version` and check both binaries with `--version`.
- [x] Run equivalent disposable Yama processes on loopback for none, snappy and zstd-1 with a fixed 15-minute history and ten panels. Compare RSS before, during and after load, allocation rate, GC, CPU and errors. Check a soft memory budget independently. Keep results separate from automated correctness checks.
- [x] Run `make build`, `make check-version`, `make lint`, `make test`, race tests where applicable, OpenSpec validation and whitespace checks. Review all code and artifacts, leave unstaged and uncommitted.
