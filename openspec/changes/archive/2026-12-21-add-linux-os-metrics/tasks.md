## 1. Agent settings and Linux observations

- [x] 1.1 Confirm the clean baseline and the active proposal against `git show HEAD:VERSION`. Verify `make check-version` detects the pending feature bump. Update `VERSION` once from 0.15.0 to 0.16.0 during apply and rerun the check before the full suite.
- [x] 1.2 Add failing table tests in `internal/config/os_metrics_test.go` for defaults, inheritance, overrides, invalid mappings and exact lists. Implement in `internal/config/config.go` and `internal/config/os_metrics.go`. Verify `go test ./internal/config`.
- [x] 1.3 Test local names, ambiguous aliases, addresses, boot time and the seven host fields in `internal/osmetrics/host_linux_test.go`. Implement bounded local reads in `internal/osmetrics/host_linux.go` with a portable model and non-Linux stub. Verify fixtures and a Windows cross-build.
- [x] 1.4 Add fixture tests in `internal/osmetrics/cpu_memory_linux_test.go` before implementing CPU, load, memory, writeback and swap in `internal/osmetrics/cpu_memory_linux.go`. Verify checked deltas, page sizes, resets, zeros and partial files with `go test ./internal/osmetrics`.
- [x] 1.5 Test then implement interface and block series in `internal/osmetrics/devices_linux_test.go` and `internal/osmetrics/devices_linux.go`. Verify topology, overrides, alias deduplication, hotplug, per-direction latency, device math, invalid data and bounded work.

## 2. Host storage and lifecycle

- [x] 2.1 Start with host isolation, atomic frames and range tests in `internal/store/os_metrics_test.go`. Add host keys and snapshot writes and reads in `internal/store/os_metrics.go`. Verify overlapping segments, cancellation, failed writes and identity boundaries.
- [x] 2.2 Test sparse updates and predecessor preservation in `internal/store/os_info_test.go`. Implement per-field change detection, latest state and history in `internal/store/os_info.go` and `internal/store/segment_state.go`. Verify retirement, pagination, restart and original timestamps.
- [x] 2.3 Add failing accounting and recovery cases in `internal/store/os_usage_test.go`. Integrate OS registration, logical ownership, checkpoints, rotation and age and size cleanup in `internal/store`. Verify old stores and abrupt recovery with `go test -race ./internal/store`.
- [x] 2.4 Test the independent sampling loop and captured text and JSON events in `internal/monitor/os_metrics_test.go`. Implement `internal/monitor/os_metrics.go`. Verify scheduling, skipped ticks, cancellation, name transitions, safe fields, levels, suppression, recovery and SQL statistics independence.

## 3. Agent API and startup

- [x] 3.1 Write failing route tests in `internal/api/os_metrics_test.go` for discovery, host and SQL conflicts, disabled groups, history, information and cursors. Implement read-only routes in `internal/api/api.go` and `internal/api/os_metrics.go`. Verify status codes, bounded reads, no-store, cancellation and unchanged SQL responses.
- [x] 3.2 Test then connect sampler and reader lifecycle in `cmd/yama/main_test.go` and `cmd/yama/main.go`. Verify self monitoring off, database retries, unsupported platforms and shutdown before storage close with `go test -race ./cmd/yama ./internal/api ./internal/monitor`.

## 4. Dashboard data and panels

- [x] 4.1 Add strict graph cases in `internal/web/config/os_metrics_test.go`. Implement `source: os` and the fixed reference catalog in `internal/web/config` and `internal/osmetrics`. Verify SQL name isolation, unit and chart compatibility and disabled-agent startup.
- [x] 4.2 Test the client in `internal/web/agent/os_metrics_test.go` before implementing discovery and host reads in `internal/web/agent/os_metrics.go`. Verify missing capabilities, mismatches, invalid responses, limits, deadlines and no incomplete results.
- [x] 4.3 Test host-aware navigation, delayed replies and safe incident tracking in `internal/web/server/os_source_test.go`. Update `internal/web/server/source_context.go`, the dashboard templates and `internal/web/server/assets/app.js`. Verify live and pinned transitions, cancellations, overlapping agents and recovery.
- [x] 4.4 Test and implement OS table snapshots and row history in `internal/web/server/table.go`, `internal/web/server/templates/table.tmpl` and `internal/web/server/assets/table.js`. Verify local boot time, memory formatting, exact labels, safe text, frozen windows and disabled groups.
- [x] 4.5 Add chart and server tests in `internal/web/chart` and `internal/web/server`. Implement OS panels, gaps, nonnegative IN and OUT lines and shared units in `internal/web/server/os_metrics.go`, `internal/web/chart` and `internal/web/server/assets/zoom.js`. Verify raw and dense charts, visibility, zoom, standalone views and the OS logical storage series.
- [x] 4.6 Add browser fixtures in `internal/web/server/testdata/os_metrics.cjs`. Verify all panels, descriptions, history, delayed host changes, selection, lazy loading and compact and wide displays. Run the relevant existing browser tests and `go test -race ./internal/web/...`.

## 5. Operator examples and verification

- [x] 5.1 Extend `grouped_examples_test.go` before updating `configs/config.yaml.example`, `configs/graphs.yaml.example`, `sandbox/config.yaml` and `sandbox/graphs.yaml`. Verify the host table, ordered labels, 14 charts, concise English help and intact SQL and UAT graphs with `go test . -run Group`.
- [x] 5.2 Update `README.md`, `docs/README.md`, `docs/agent.md`, `docs/api.md`, `docs/graphs.md`, `docs/logging.md`, `docs/self-monitoring.md` and the OS operator guide. Verify links, controls, address exposure, limits, fallback, retention, upgrade and rollback against the examples.
- [x] 5.3 Compare disabled, 5s and 1s sampling on isolated Linux fixtures. Verify CPU, memory, writes, disk growth, startup, restart, host and source changes, API results and the dashboard without touching shared services or data.
- [x] 5.4 Resolve independent specification and quality reviews for each task and the complete change. Verify `make build`, `make check-version`, `make lint`, `make test`, race and browser tests, Windows compilation, `openspec schema validate superpowers-bridge`, `openspec validate --all --strict`, English-only additions and whitespace including new files. Leave everything unstaged and active for maintainer review. Recheck the version after feedback and before archival following explicit approval.

## 6. Maintainer review adjustments

- [x] 6.1 Test and implement cpu.total from existing complete CPU observations. Verify zero, gaps, standalone requests and compatibility with past frames.
- [x] 6.2 Put OS above other categories after ungrouped tables. Use ordinary CPU lines including Total in both examples. Verify placement, selection, history and zoom.
- [x] 6.3 Update operator guides and contextual help, review the change and rerun version, build, lint, tests and OpenSpec checks. Pause for further maintainer review.
