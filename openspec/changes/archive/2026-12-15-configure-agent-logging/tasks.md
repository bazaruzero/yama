## 1. Settings and record format

- [x] 1.1 Set VERSION from the tested baseline and verify with make check-version.
- [x] 1.2 Test defaults, explicit choices, overflow and strict failures in internal/config/logging_test.go, then implement agent and log settings in internal/config. Verify go test ./internal/config.
- [x] 1.3 Test structured records and filtering in internal/logging/logger_test.go, then add the synchronous logger factory in internal/logging/logger.go. Verify go test ./internal/logging.

## 2. Output and archives

- [x] 2.1 Test file creation, append, dual writes, failure signaling and rotation in internal/logging/output_test.go, then implement internal/logging/output.go. Verify go test ./internal/logging.
- [x] 2.2 Test restart, age, collision, gzip and cleanup isolation in internal/logging/archive_test.go, then implement bounded background maintenance in internal/logging/archive.go. Verify go test -race ./internal/logging.

## 3. Collection and diagnostics

- [x] 3.1 Test query and job timing, window accounting, thresholds, shutdown and skip counts in internal/collect. Instrument collector.go, scheduler.go and the report logic. Verify go test ./internal/collect.
- [x] 3.2 Test grouping, recurrence, recovery and safe errors in internal/collect and internal/postgres. Implement incident tracking and structured diagnostics. Verify go test -race ./internal/collect ./internal/postgres.

## 4. Agent integration

- [x] 4.1 Test and wire startup, SQL metadata, lifecycle, API diagnostics and fatal file errors in cmd/yama, cmd/internal/cmdtest, internal/config/startup.go and internal/api. Verify focused Go tests and --version.
- [x] 4.2 Exercise the agent with isolated configuration, temporary storage and a fixture. Verify filtering, reports, exit and archive behavior.

## 5. Documentation and acceptance

- [x] 5.1 Update .gitignore, configs/config.yaml.example, README.md, docs/README.md, docs/agent.md, docs/metrics.md, docs/api.md and docs/logging.md. Verify the example loads and links resolve.
- [x] 5.2 Extend AGENTS.md and openspec/config.yaml with contributor requirements. Verify openspec schema validate superpowers-bridge and openspec validate --all --strict.
- [x] 5.3 Review the full change, run make build, make check-version, make lint, make test and whitespace checks, and hold for maintainer review with the active change unstaged.

## 6. Operator feedback on competing log writers

- [x] 6.1 Test and enforce nonblocking ownership for regular file and both outputs across startup, rotation, failure and process exit. Verify the stderr diagnostic, status 1, reader compatibility and isolation of other destinations.
- [x] 6.2 Document the lock lifecycle and limits. Check the revised binary with separate processes, rerun project and OpenSpec checks, review the revised diff and pause for maintainer review.

## 7. Incomplete SQL input discovery

- [x] 7.1 Test failure to load metric definitions with sql_dir and a file destination. Verify the agent leaves inputs and logs untouched and reports the validation error on stderr. Review and rerun acceptance checks.

## 8. Dot-prefixed log support files

- [x] 8.1 Test and implement dot-prefixed lock and rotation marker paths. Check nested paths, existing neighbors, restart, rotation, contention and append-only mode.
- [x] 8.2 Update the configuration example, operator guide and contributor rules. Check the binaries, rerun project and OpenSpec checks and review the change before returning it to the maintainer.
- [x] 8.3 Preserve the supplied sandbox configurations and launcher. Check launcher syntax, independent log destinations, the development guide and Git exclusions for generated log files.

## 9. Dynamic filename policy

- [x] 9.1 Test and implement portable template validation, agent identity, UTC rendering, exact parsing, numeric ordering, daily sequence selection and restart discovery in internal/logname. Review the naming contract.

## 10. Active files, archives and configuration

- [x] 10.1 Test and replace log.file with log.dir and log.file_mask across configuration, example and command startup. Keep stderr and logging identity behavior.
- [x] 10.2 Test and implement stable per-agent locking, atomic age tracking, active numbered file rotation, independent archive maintenance, crash recovery, input isolation and append-only operation.

## 11. Operator examples and acceptance

- [x] 11.1 Update both sandbox agent destinations, the guides, README and contributor instructions. Check the supplied launcher and other sandbox settings remain unchanged.
- [x] 11.2 Exercise real processes and isolated configs. Run the project suite, race tests, strict validation and independent review, then hold after apply.
