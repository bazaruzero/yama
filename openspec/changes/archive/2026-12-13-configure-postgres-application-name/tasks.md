## 1. Resolve the application name

- [x] 1.1 Add table-driven tests in `internal/config/config_test.go` for precedence, blank values, exact names and invalid NUL input. Verify the new tests fail before implementation.
- [x] 1.2 Add the field and startup resolution in `internal/config/config.go`. Verify `go test ./internal/config` and review the diff.

## 2. Name every pool connection

- [x] 2.1 Test the startup parameters used by `Open` in `internal/postgres/postgres_test.go`, including an environment conflict and punctuation. Verify the tests detect the missing name.
- [x] 2.2 Set the resolved startup parameter in `internal/postgres/postgres.go` before creating the pool. Verify `go test ./internal/postgres` and review the diff.

## 3. Document and check the agent

- [x] 3.1 Update `README.md` and `configs/config.yaml.example`. Verify the sample works with defaults and the documented query identifies sessions.
- [x] 3.2 Exercise the built `cmd/yama` agent with multiple connections and a replacement. Verify configuration precedence and unchanged source history after a rename.
- [x] 3.3 Run `make lint`, `make test`, `make build` and `openspec validate --all --strict`. Review the complete working diff and confirm Apply progress.
