## 1. Runtime defaults and compatibility

- [x] 1.1 Derive 0.8.0 from `git show HEAD:VERSION` and the active proposal. Update `VERSION` once before full-suite testing and verify with `make check-version`.
- [x] 1.2 Extend the loader and log identity tests in `internal/config/config_test.go` and `internal/web/config/{config,agents,logging}_test.go`. Verify new defaults fail on the old code and explicit ports remain valid.
- [x] 1.3 Update only the listener and destination defaults in `internal/config/config.go` and `internal/web/config/config.go`. Verify with `go test -count=1 ./internal/config ./internal/web/config` and check startup conflict handling.

## 2. Shipped configurations and operating instructions

- [x] 2.1 Test the supplied API addresses, matching agent destinations and dashboard log names in `cmd/yama-web/logging_test.go` or alongside its example coverage. Verify the old files fail the new assertions.
- [x] 2.2 Align `configs/config.yaml.example`, `configs/webui.yaml.example` and `sandbox/{config,config_uat,webui}.yaml`. Verify the example tests pass without starting the shared sandbox.
- [x] 2.3 Update `README.md` and `docs/{agent,api,dashboard,development,logging,metrics}.md`. Verify Quick Start, migration, rollback, sandbox and log examples against the configurations.
- [x] 2.4 Run `make build`, `make check-version`, `make lint`, `make test`, dashboard checks, OpenSpec schema and strict validation, and diff checks. Resolve review findings and leave the work unstaged for maintainer review. Repeat `make check-version` after feedback and before archival once approved.
