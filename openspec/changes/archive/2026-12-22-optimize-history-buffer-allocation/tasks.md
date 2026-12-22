## 1. History storage

- [x] 1.1 Cover history allocation and row integrity with real Badger tests and a repeatable benchmark. Implement bounded per-stream sizing and review the change.

## 2. Validation

- [x] 2.1 Compare baseline and optimized processes for three compression modes and record memory, correctness and runtime costs.
- [x] 2.2 Run project checks and independent full review. Leave the change active for maintainer review.
- [x] 2.3 Apply the reviewed patch increment in `VERSION`. Verify both binaries with `--version` and run `make check-version` before archival.
