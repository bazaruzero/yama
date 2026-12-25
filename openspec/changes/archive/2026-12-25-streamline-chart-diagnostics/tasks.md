## 1. Chart details

- [x] 1.1 Set VERSION to 0.32.0 once from 0.31.0 and verify with make check-version.
- [x] 1.2 Exercise the internal/web/server status and coverage matrix with failing Go tests. Verify the correct title, hidden details, disabled checksum state and continued visibility of earlier samples.
- [x] 1.3 Implement the title popover and typed severity in internal/web/server, including templates and assets. Verify dashboard and standalone interactions, empty states, attention symbols, layout, refresh, recovery and isolation with browser tests in internal/web/server/testdata.
- [x] 1.4 Align README.md, docs/charts.md, docs/graphs.md, relevant dashboard guidance and configs/graphs.yaml.example with the new behavior. Verify existing settings still load.

## 2. Integration and verification

- [x] 2.1 Run make build, make check-version, make lint, make test, affected race checks, browser tests and visual checks. Review both programs' logging.
- [x] 2.2 Run strict OpenSpec and whitespace checks and confirm the complete change against the specs.
- [x] 2.3 Complete independent task and full reviews, resolve findings and verify the approved scope before archival.
