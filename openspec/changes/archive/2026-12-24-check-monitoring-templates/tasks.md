## 1. Plan and implementation

- [x] 1.1 Update VERSION once from 0.30.0 to 0.31.0 and run make check-version.
- [x] 1.2 Drive explicit flags, YAML, file input and offline output validation with tests in cmd/yama and the relevant configuration packages. Reject unsafe combinations and confirm no side effects.
- [x] 1.3 Cross-check all PostgreSQL graph inputs, families, tables, records, derived types, units and companions using enabled declarations. Exercise valid, missing and incompatible inputs.
- [x] 1.4 Test and implement a bounded same-session fixture execution in internal/postgres and cmd/yama with result validation, role, version, extension and read-only controls. Verify safe reporting and rollback.

## 2. Integration and verification

- [x] 2.1 Update README.md, docs/agent.md, docs/metrics.md, docs/graphs.md, docs/logging.md and applicable operator guides and configuration examples. Verify the example and affected behavior with targeted Go tests, example configurations, offline process tests and a multi-version PostgreSQL fixture including an attempted write.
- [x] 2.2 Run make build, make check-version, make lint, make test, affected race checks, whitespace and strict OpenSpec validation. Review both programs' diagnostics.
- [x] 2.3 Complete independent task and full reviews, resolve findings and verify the approved scope before archival.
