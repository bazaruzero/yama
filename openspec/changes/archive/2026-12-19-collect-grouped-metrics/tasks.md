## 1. Group definitions and query results

- [x] 1.1 Confirm the baseline and change VERSION once to 0.11.0 during apply. Check make check-version.
- [x] 1.2 Add failing group validation cases in internal/config/group_test.go and implement strict YAML, timing and namespace checks in internal/config. Run go test ./internal/config.
- [x] 1.3 Test grouped rows in internal/postgres/group_test.go and implement one-query decoding in internal/postgres/group.go. Run go test ./internal/postgres.

## 2. Atomic storage and scheduled publication

- [x] 2.1 Add rollback, filtering and persistence tests in internal/store/group_test.go. Reuse internal/store/scoped.go and snapshots.go in one transaction. Run go test ./internal/store.
- [x] 2.2 Exercise mixed outputs, retries, timeouts, concurrency and safe reporting in internal/collect/group_test.go. Wire group handling in internal/collect. Run go test ./internal/collect ./cmd/yama.

## 3. Activity examples and guidance

- [x] 3.1 Test the shipped configuration, SQL aliases and both graph files in an example test. Update sandbox/metrics.yaml, sandbox/sql, sandbox/graphs.yaml and sandbox/graphs_uat.yaml and check both agent configurations.
- [x] 3.2 Update README.md, docs and configs/*.example with working examples, naming, operational impact and migration. Check references and run the example tests.

## 4. Review handoff

- [x] 4.1 Run make build, make check-version, make lint, make test, OpenSpec schema and strict validation, and whitespace checks including new files. Exercise the activity query and series with an isolated fixture.
- [x] 4.2 Complete independent task and full-diff reviews, address findings and report checks and limitations. Leave this change active and unstaged pending maintainer approval.
