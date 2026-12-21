## 1. Product version and configuration

- [x] 1.1 Verify the baseline in VERSION at HEAD and the active proposal. Set VERSION to 0.15.0 once during apply before the full suite and verify with make check-version.
- [x] 1.2 Add table-driven failing tests in internal/config/self_test.go and internal/config/housekeeping_test.go for defaults, units, zero limits, disabled validation, overflow, duplicates, obsolete settings and unsafe names. Verify the expected failures with go test ./internal/config.
- [x] 1.3 Implement global settings and directory resolution in internal/config/config.go, internal/config/self.go and internal/config/housekeeping.go. Verify both logging modes and unchanged rotation settings with go test ./internal/config.

## 2. Owned segments and durable writes

- [x] 2.1 Add lifecycle and fault tests in internal/store/segments_test.go for shared parents, ownership, links, root locking, interrupted switches, bounded handles and restart. Verify red cases on temporary directories.
- [x] 2.2 Implement the owned catalog, root lock, active writer and shared read-only handle pool in internal/store/segments.go and internal/store/badger.go. Verify the lifecycle tests including cancellation.
- [x] 2.3 Add tests in internal/store/group_test.go, internal/store/scoped_test.go and internal/store/snapshots_test.go for handoff, sparse comparisons, late cycles, source changes, duplicate writes and atomic groups. Verify failures across a forced rotation.
- [x] 2.4 Integrate rotation, registration and comparison with internal/store/scoped.go, internal/store/group.go and internal/store/snapshots.go. Verify single publication and race safety with go test -race ./internal/store.
- [x] 2.5 Add accounting tests in internal/store/checkpoint_test.go and internal/store/recovery_test.go for active replay, sealed totals, interrupted retirement, unavailable accounting and disabled sampling. Verify expected failures and no full scan.
- [x] 2.6 Adapt internal/store/logical.go, internal/store/checkpoint.go and internal/store/recovery.go to combine owner totals and protected state once. Verify replay, concurrent writes and graceful restart.

## 3. Retention and storage measurement

- [x] 3.1 Test sparse allocation, links, incomplete scans, pending files and sibling exclusion in internal/selfmon/disk_linux_test.go and internal/monitor/disk_test.go. Verify the previous flat measurement misses owned segments.
- [x] 3.2 Share allocated byte measurement in internal/selfmon/disk_linux.go, internal/selfmon/disk_other.go and internal/monitor/disk.go. Verify size decisions never use logical lengths or incomplete measurements.
- [x] 3.3 Add table-driven tests in internal/store/housekeeping_test.go for exact cutoffs, overlapping timestamps, both limits, no progress, long readers, frozen state, restart and cancellation. Verify failures with a fake clock and real disposable segments.
- [x] 3.4 Replace self-only deletion in internal/store/self.go with bounded retirement in internal/store/housekeeping.go. Verify age first, oldest eligible removal, remeasurement to 95 percent, irreversible boundaries and safe recovery under go test -race ./internal/store.

## 4. Retained reads and memory

- [x] 4.1 Add cross-segment cases in internal/store/history_test.go, internal/store/latest_test.go, internal/store/self_test.go and internal/store/usage_history_test.go. Verify failures for overlapping ranges, ties, sparse state, outages, per-request limits and stale cursors.
- [x] 4.2 Implement chronological and reverse traversal across all history kinds in internal/store, including text.go, latest.go, history.go, snapshots.go, self.go and usage_history.go. Verify exact output against equivalent single-store fixtures and test cancellation.
- [x] 4.3 Test source checks, error handling, truncated streams, retained endpoints and memory use in internal/api/api_test.go, internal/api/history_test.go and internal/web/agent/agent_test.go. Verify baseline allocations with go test -bench . -benchmem on representative numeric ranges.
- [x] 4.4 Visit numeric records from internal/store/scoped.go, encode directly in internal/api/api.go and decode incrementally in internal/web/agent/agent.go. Verify raw data equivalence, no partial results on storage failure and reduced allocations. Keep aggregation unchanged.

## 5. Runtime and diagnostics

- [x] 5.1 Test lifecycle and diagnostics in cmd/yama/main_test.go and internal/monitor/monitor_test.go. Verify failed cases for disabled sampling, disabled cleanup, overlapping triggers, cancellation, text and JSON levels, redaction, repeats and recovery.
- [x] 5.2 Wire directory ownership and one independent worker into cmd/yama/main.go and internal/monitor/monitor.go. Verify graceful close, existing collector statistics and unchanged dashboard diagnostics with package tests and race checks.

## 6. Operator guidance and verification

- [x] 6.1 Test example loading in grouped_examples_test.go and storage explanations in internal/web/server. Update README.md, configs/config.yaml.example, sandbox/config.yaml, sandbox/config_uat.yaml, docs/agent.md, docs/api.md, docs/self-monitoring.md, docs/logging.md and internal/web/server/self_catalog.go. Verify the shared parent, migration warning, rollback guidance and self-monitoring browser fixture.
- [x] 6.2 Compare disk peaks, reclamation, CPU, RSS, I/O, collection latency and cold and warm range reads against the baseline on isolated Linux fixtures. Verify restart, interrupted retirement and concurrent reads and record measurements and limits in the active change.
- [x] 6.3 Verify independent task and full-diff reviews, make build, make check-version, make lint, make test, affected race and browser tests, openspec schema validate superpowers-bridge, openspec validate --all --strict and whitespace including new files. Leave the change active and unstaged for maintainer review. Repeat make check-version after feedback and before archival only after explicit approval.

## 7. Maintainer feedback on cleanup logging

- [x] 7.1 Add failing summary tests in internal/store/housekeeping_summary_test.go and internal/store/housekeeping_summary_linux_test.go. Verify missing INFO output with go test ./internal/store -run 'TestHousekeeping(Summary|ReportsAllocatedBytes)'. Cover age, size, both reasons, retries, partial errors, real allocation, concurrent growth, unavailable data and level filtering.
- [x] 7.2 Report one INFO summary per pass that removes segments in internal/store/housekeeping.go and internal/store/housekeeping_events.go. Update docs/logging.md. Verify the revised change with independent review, store race tests, make build, make check-version, make lint, make test, strict OpenSpec validation and whitespace checks. Keep the change active for review.

## 8. Housekeeping in self-monitoring

- [x] 8.1 Test the new status and stable history columns in internal/selfmon, internal/monitor, internal/api and internal/web/agent. Implement the optional status contract and reliable interval sampling. Verify old agents, failed writes and disabled sampling.
- [x] 8.2 Test and implement worker observations and oldest visible history in internal/store. Verify timing, accumulated bytes, limits, retries, partial segments, late writes, restarts and safe errors with store race tests.
- [x] 8.3 Test and implement dashed guides, maximum durations and summed columns in internal/web/chart. Verify raw and reduced frames, unchanged ordinary graphs and zoom.
- [x] 8.4 Test and implement the live status block, four panels and disk guides in internal/web/server. Verify lazy loading, filters, disabled and older agents, responsiveness and browser interactions.
- [x] 8.5 Update README.md and docs, review the complete feedback diff and run project, browser, race, version, OpenSpec and whitespace checks before returning the active change for review.
