# product-versioning Specification

## Purpose
Allow operators to identify a standalone YAMA executable and contributors
to check one shared version per change.

## Requirements

### Requirement: Shared build identity

Both programs SHALL carry the same numeric product version from the root
`VERSION` file when built from the same sources. The first stable release SHALL
be `1.0.0`. The HTTP API generation SHALL remain independently identified
as `v1` for the existing contract.

#### Scenario: Clean checkout

- **WHEN** both binaries are built at a clean Git revision
- **THEN** each reports the product version, the first seven characters of that revision and API generation v1
- **AND** neither includes a development suffix or a dirty marker

#### Scenario: Local edits

- **WHEN** a build records uncommitted changes
- **THEN** the displayed version ends in `-dev` and the identity marks the base revision as `dirty`
- **AND** the stored product version remains numeric

#### Scenario: Missing revision information

- **WHEN** revision metadata is unavailable
- **THEN** the program still reports its product version and API generation with `unknown` for the commit
- **AND** any recorded local changes still produce the development suffix and dirty marker

### Requirement: Offline version command and startup log

Each executable SHALL accept `--version`, write one line to standard
output and exit successfully before logging, reading configuration,
opening storage or using the network. Each executable SHALL honor the effective level and destination, include the same identity at startup when INFO is enabled and report identity on startup failure even at ERROR.

#### Scenario: Inspect a copied binary

- **WHEN** an operator runs either program with `--version` from an empty directory without Go or Git
- **THEN** it exits with status 0 and empty standard error
- **AND** the output follows `yama 1.0.0 (commit: 4f8a2bc, api: v1)` or `yama-web 1.0.0-dev (commit: a076fec, dirty, api: v1)` with the actual program name and build values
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

### Requirement: One version decision per change

The repository check SHALL accept a single numeric `MAJOR.MINOR.PATCH`
without leading zeroes in any multi-digit field. It SHALL check the
active proposal's single declared impact against the committed baseline
and reject a missing, invalid or ambiguous decision, an unreadable
baseline or an incorrect target. It SHALL run in the regular test suite.

#### Scenario: Introduce versioning

- **WHEN** the committed baseline has no version file
- **THEN** only `initial` with target `0.1.0` passes for an active proposal
- **AND** later changes cannot reuse `initial`

#### Scenario: Fix or feature

- **WHEN** a proposal declares `patch` or `minor`
- **THEN** a fix increments patch once and a feature increments minor once and resets patch
- **AND** the check rejects a missed or repeated increment during review

#### Scenario: Incompatible change

- **WHEN** the proposal declares `breaking`
- **THEN** a 0.x version increments minor and resets patch, while a stable version increments major and resets minor and patch

#### Scenario: First stable version

- **WHEN** the proposal declares `stable`
- **THEN** only a transition from 0.x to 1.0.0 passes

#### Scenario: No behavior change

- **WHEN** the proposal declares `none`
- **THEN** the target must equal the committed version

#### Scenario: No active proposal

- **WHEN** a contributor runs the check after archival
- **THEN** it validates the root version format without requiring proposal history
