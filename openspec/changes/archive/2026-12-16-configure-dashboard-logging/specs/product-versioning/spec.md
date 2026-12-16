## Purpose

Keep both commands identifiable at startup and configurable at error level.

## MODIFIED Requirements

### Requirement: Offline version command and startup log

Each executable SHALL accept `--version`, write one line to standard
output and exit successfully before logging, reading configuration,
opening storage or using the network. Each executable SHALL honor the effective level and destination, include the same identity at startup when INFO is enabled and report identity on startup failure even at ERROR.

#### Scenario: Inspect a copied binary

- **WHEN** an operator runs either program with `--version` from an empty directory without Go or Git
- **THEN** it exits with status 0 and empty standard error
- **AND** the output follows `yama 0.1.0 (commit: 4f8a2bc, api: v1)` or `yama-web 0.1.0-dev (commit: a076fec, dirty, api: v1)` with the actual program name and build values
- **AND** it creates no files

#### Scenario: Invalid configuration path

- **WHEN** an operator supplies `--version` with paths to missing files
- **THEN** the command still prints the version successfully

#### Scenario: Normal startup fails

- **WHEN** either program starts without the version flag and its configuration is missing
- **THEN** the startup diagnostics identify the program, version, commit, dirty status and API generation
- **AND** startup still fails with the configuration error

#### Scenario: Quiet agent

- **WHEN** either executable starts successfully at error
- **THEN** it emits no INFO startup identity and --version still works offline

#### Scenario: Managed dashboard startup

- **WHEN** the dashboard starts successfully with file output at info
- **THEN** its build identity appears once in the log without an earlier message on stderr
