# Global housekeeping implementation plan

> **For agentic workers:** Use superpowers:subagent-driven-development to implement this plan task-by-task. Track the paired red and green checks in tasks.md.

**Goal:** Bound the disk footprint of an agent with independently removable history segments and preserve raw reading semantics.

**Architecture:** Keep the single Badger store as a segment. Coordinate writer handoff, durable ownership and bounded historical reads in a store facade. Keep the observation paths under one transaction per write and perform cleanup on one cancellable worker.

**Tech Stack:** Go 1.27.1, Badger v4.9.6, yaml.v3 and x/sys.

**Spec:** [Design](design.md), [requirements](specs/) and [checklist](tasks.md).

## Global Constraints

- The approved scope covers B1 independent Badger segments and reduced history allocations. No aggregation, migration or new dependency.
- Use the existing main checkout, English only. No staging, committing or archiving during apply. Each task ends at an independent specification and quality review of its unstaged diff.
- Keep raw JSON and routes, source identity, observation atomicity, the PostgreSQL connection ceiling and the ten-second HTTP shutdown deadline.
- Use temporary roots for all tests. Exercise actual files and real Badger in addition to controlled clocks and failures. Preserve the operator's configs and data.

## Review Focus

- A shared parent can contain flat files, other agents or an unexpected link. Restrict changes to verified ownership.
- A slow query can cross a rotation. Compare observation time before commit order.
- A read in progress or failed unlink must never cause excess retirement.
- An unchanged value can predate the oldest visible record and remain the correct current value.
- A storage error late in a numeric response must still produce a safe error without a partial array.

---

## Task 1: Policy and allocated byte measurement

**Files** Work in internal/config/{config,self,housekeeping}.go, internal/selfmon/disk_{linux,other}.go, internal/monitor/monitor.go and their package tests. Adjust configs/config.yaml.example, sandbox/config.yaml, sandbox/config_uat.yaml and grouped_examples_test.go to exercise shared defaults.

**Interfaces** Expose AgentConfig.Housekeeping as HousekeepingConfig with Enabled bool, Retention and CheckInterval time.Duration and RetentionMaxSize int64. AgentConfig.StorageDir() string returns the resolved child. Expose selfmon.DiskUsage(ctx, dir) as before and selfmon.AllocatedBytes(ctx context.Context, dir string) (int64, error) for the same scope.

- [x] Check the active proposal against HEAD and run make check-version to see the required target. Update VERSION once to 0.15.0 and repeat the check.
- [x] Write TestHousekeepingConfig and TestStorageDir covering literal defaults (true, 720h, 1000000000, 5m), zeros, units, overflow, null, aliases, removed keys, portable identities and isolated parents. Run go test ./internal/config to see the missing behavior.
- [x] Implement D1 in the strict loader. Remove self-only cleanup and filtering from the sampler. Leave the global cutoff to the storage layer. Test the examples by loading both agents.
- [x] Fail TestSegmentDiskUsage using sparse and linked files in two segment directories, a root catalog and a foreign sibling. Measure regular files in the owned root and its numeric segment directories, count each inode once and exclude unrelated paths. Preserve the flat scanner for existing callers. Use unsupported errors where allocations are unavailable.
- [x] Run go test ./internal/config ./internal/selfmon ./internal/monitor . and check that both disabled switches stay independent. Review the unstaged config and measurement diff.

## Task 2: Segmented store and chronological access

**Files** Add internal/store/segments.go, catalog and handle management, segment read and write helpers and package tests. Adapt internal/store/{badger,scoped,group,snapshots,logical,checkpoint,recovery,history,latest,text,self,usage_history}.go where the existing per-segment operations need a shared hook.

**Interfaces** OpenSegments(dir string, policy config.HousekeepingConfig) (*Segments, error) owns the root. Segments.ForSource(d source.Descriptor) (*SegmentSource, error) supplies the collector and reader methods. Preserve the single-store accounting and self methods on the facade. SegmentSource.VisitPoints(ctx context.Context, name string, from, to time.Time, visit func(Point) error) error is the ordered numeric reader.

- [x] Run failing TestSegmentLifecycle and TestSegmentRotation cases for exclusive ownership, links, flat and foreign contents, a crash at handoff and two open historical readers. Use go test ./internal/store -run Segment.
- [x] Implement the durable catalog and one active writer in segments.go. Validate paths and ownership at open, persist only complete generations and close idle historical handles before eviction. Verify reopen never adopts an uncommitted successor.
- [x] Fail cross-generation tests for changes_only, multi and atomic group observations, snapshot replay, two sources and changing types. Integrate existing transaction staging and source registration across rotations.
- [x] Fail restart and accounting tests, freeze committed per-owner counts at handoff and combine them with the active checkpoint. Verify abrupt restart replays only uncovered active records.
- [x] Fail TestSegmentRanges using late time 9 after 10, same-time writes, empty snapshots, a page of 25 plus one and an outage spanning rotation. Implement D3 ordered traversal using bounded pages and one active snapshot. Verify a chronological, source-checked result and existing caps across the entire read.
- [x] Run go test -race ./internal/store ./internal/collect. Review the unstaged storage diff against D2 and D3.

## Task 3: Retirement, lifecycle and diagnostics

**Files** Add internal/store/housekeeping.go and worker tests. Integrate cmd/yama/main.go, cmd/yama/{main,self,service}_test.go, internal/monitor/{monitor,usage,disk}.go and corresponding tests. Remove obsolete self sweep code and tests replaced by the global policy.

**Interfaces** Segments.Run(ctx context.Context, log *slog.Logger) owns the rotation and cleanup loop. Accept the facade in monitor.New via a small interface. Reuse the single-store self and checkpoint method signatures.

- [x] Fail TestHousekeeping with an injected clock, controlled allocation samples and real segment files. Check age first, a partially expired segment, size readings 1019, 987, 955 and 923 for a limit of 1000, disabled limits and pending removals.
- [x] Implement D4 with durable predecessor state, chronological cutoffs and one pending removal. Verify interrupted retirement, a pinned reader, changed ownership, no progress and a failed or unsupported measurement. Never sweep individual time series.
- [x] Fail tests for startup, coalesced triggers, age and size rotation, disabled sampling, worker cancellation and stale cursors. Connect the resolved path and policy to the command and monitor. Check shutdown order and recovery with go test -race ./cmd/yama ./internal/monitor ./internal/store.
- [x] Drive text and JSON tests at ERROR, INFO and DEBUG with a sensitive injected error. Implement D6 events, verify field units, immediate changed causes, minute repeat suppression and one recovery. Review the unstaged lifecycle diff.

## Task 4: Numeric history, guides and handoff

**Files** Use internal/api/api.go and api_test.go, internal/web/agent/agent.go and agent_test.go, internal/web/server/self_catalog.go and associated tests. Update README.md and docs/{agent,api,self-monitoring,logging}.md.

**Interfaces** Use VisitPoints from Task 2 in place of materializing Query on the numeric HTTP path. Keep the existing SourcePoints(ctx, sourceID, name, from, to) result and validation rules.

- [x] Benchmark the previous path. Fail tests for a late reader error, cancelled reads and truncated or trailing JSON. Add a direct visitor for the single-store adapter for tests.
- [x] Encode numeric observations into one response buffer and decode an array progressively on the dashboard. Run go test -bench . -benchmem ./internal/api ./internal/web/agent and verify equivalent original timestamps, values and source handling.
- [x] Check the self-monitoring description against the actual storage scope. Document units, layout, defaults, old keys, rollback, hidden versus retired records, overshoot and safe diagnostics. Verify the examples and dashboard browser fixtures.
- [x] Compare the same isolated workload on the starting version and the working tree. Record Linux CPU, RSS, I/O, collection and read latencies, rotation peaks and post-cleanup allocation in this change.
- [x] Run make build, make check-version, make lint, make test, affected race and browser checks, openspec schema validate superpowers-bridge, openspec validate --all --strict and whitespace checks for tracked and new files. Review the task diff and then the complete diff. Hold the work for maintainer testing. Repeat make check-version after feedback and before archival following separate approval.

## Task 5: Cleanup summary requested during review

**Files** Update internal/store/housekeeping.go, housekeeping_events.go, the related store tests and docs/logging.md.

- [x] Capture the missing INFO summary in failing tests. Implement D6 with the existing allocation scanner, preserving deletion decisions and the current DEBUG, failure and recovery events. Verify ages, sizes, mixed passes, pending files, errors, net changes and text and JSON filtering. Check a disposable Linux store against actual allocation. Document the fields and review the complete feedback diff. Rerun project checks and return to maintainer review.

## Task 6: Self status and interval contract

- [x] Test the appended series and optional live status. Wire the sampler to the store, including a failed sample retry. Verify selfmon, monitor, API and client compatibility.

## Task 7: Worker and retention observations

- [x] Exercise actual segments and injected cleanup results in internal/store. Implement D7, preserving memory and lock bounds. Check restart, partial visibility, disabled policies, simultaneous sampling and worker events under the race detector.

## Task 8: Housekeeping plots

- [x] Test high-density frames, grouped columns and dashed reference lines. Implement special modes in internal/web/chart with the existing plot budget, correct inspection and zoom and unchanged defaults.

## Task 9: Housekeeping dashboard

- [x] Test the catalog and current state, implement the new self category and live block, then check the selected agent, refresh, range, zoom and older responses. Update guides and run the related browser suites, full Go checks, race checks, strict OpenSpec validation, whitespace checks and independent reviews. Await maintainer approval before finalization.
