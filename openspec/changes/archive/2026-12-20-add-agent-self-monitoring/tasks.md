## 1. Sampling and storage

- [x] 1.1 Verify baseline make test and set VERSION to 0.14.0 once. Check with make check-version.
- [x] 1.2 Add tests for strict defaults and bounds in internal/config, implement settings and verify invalid configurations.
- [x] 1.3 Test then implement Linux, Go and cgroup readings in internal/selfmon. Verify fixtures, partial availability and accounting.
- [x] 1.4 Test then implement source-independent Badger samples, launch records and retention in internal/store. Verify isolated expiry and cancellation.

## 2. Collection and agent API

- [x] 2.1 Test and implement job, queue, pool and retry instrumentation in internal/collect, internal/postgres and internal/store. Verify failures, changes_only, peaks and race safety.
- [x] 2.2 Test and wire agent lifecycle, sampling, cleanup and safe logs in cmd/yama and internal/selfmon. Check disabled, retry and shutdown behavior.
- [x] 2.3 Test and implement discovery, status and range reads in internal/api. Verify bounds and legacy compatibility.

## 3. Dashboard

- [x] 3.1 Test and implement header consumption in internal/web/agent and directory icons in internal/web/server. Verify all states with browser fixtures.
- [x] 3.2 Test and build the fixed catalog in internal/web/server. Verify 29 descriptions, categories, units and thresholds.
- [x] 3.3 Test and implement live overview, failures, panels, gaps, precision and overlays in internal/web/server and internal/web/chart. Check collapsed loads, zoom, standalone and recovery in a browser.

## 4. Delivery

- [x] 4.1 Update README.md, configs/config.yaml.example and docs. Verify operator guidance and compatibility.
- [x] 4.2 Compare off, 5s and 1s sampling on Linux. Verify UI with local fixtures and record limits.
- [x] 4.3 Run make build, make check-version, make lint, make test, race, OpenSpec and whitespace checks. Resolve review findings and hold for maintainer review.

## 5. Maintainer feedback on storage

- [x] 5.1 Test and collect allocated Linux file blocks for the four Badger groups and total.
- [x] 5.2 Test and integrate the startup and 60s cache, growth and history compatibility.
- [x] 5.3 Update Storage charts, descriptions and operator guidance. Check the result against du, run the project checks and return for review without committing.

## 6. Maintainer feedback on automatic display units

- [x] 6.1 Review all 29 panels and test automatic shared units for eight byte panels and four time panels, with 17 fixed panels.
- [x] 6.2 Implement and test matching units and precision on initial load, refresh, visibility changes, standalone views and local zoom. Update descriptions and documentation.
- [x] 6.3 Run browser and project checks, review the result and return for maintainer testing.

## 7. Logical storage by source

- [x] 7.1 Test and implement paced initial accounting and incremental committed changes for self and source records.
- [x] 7.2 Test and implement minute history, cleanup, isolation, API selection and web validation.
- [x] 7.3 Add and test the thirtieth built-in panel including automatic units, descriptions and previous source visibility. Update guides.
- [x] 7.4 Run integration, browser, project and review checks. Hold for maintainer testing.

## 8. Reuse logical counters across restarts

- [x] 8.1 Test and implement strict nested configuration and update the example and sandbox.
- [x] 8.2 Test and implement conservative Badger checkpoint validation, lifecycle and recovery with no extra writes per metric.
- [x] 8.3 Bound background scans, preserve concurrent mutations and resume interrupted work after orderly shutdown.
- [x] 8.4 Surface initialization and opt-out in the API, panel and English guides. Verify parent and child settings.
- [x] 8.5 Measure write overhead, test Linux restarts and abrupt termination, run browser and project gates, perform independent reviews and hold.

## 9. Recover sizes without a full scan

- [x] 9.1 Test and implement checkpoint_interval, both YAML examples and the unavailable panel state.
- [x] 9.2 Replace the scan with always-on accounting, an atomic catalog, committed adjustments and compact checkpoints. Test crash replay and concurrent writes.
- [x] 9.3 Integrate recovery, scheduling, disabled modes, shutdown, logging and minute history. Verify behavior with both binaries.
- [x] 9.4 Rename the Agents column and narrow-screen label to Self monitor. Check directory rendering.
- [x] 9.5 Measure write and recovery costs, update guides, run project checks and independent reviews. Hold for maintainer testing.
