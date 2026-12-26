## Purpose

Document direct HTTPS and a reproducible sandbox deployment.

## ADDED Requirements

### Requirement: Dashboard HTTPS deployment guidance

The README, web configuration example and guides SHALL explain how to
enable HTTPS, supply the server chain and key, use the optional CA check,
verify trust and names, diagnose failures, renew certificates and roll
back. The sandbox guide SHALL explain the launcher scope, certificate-only
mode, public CA distribution, private key protection and listener defaults.

#### Scenario: Deploy on a server
- **WHEN** a DBA follows the guide
- **THEN** the DBA can verify the HTTPS URL without bypassing certificate checks and distinguish browser trust from server configuration and agent transport

#### Scenario: Try the sandbox
- **WHEN** a contributor follows the certificate-only instructions
- **THEN** they can identify the public CA, verify the signed certificate and find the matching dashboard configuration without stopping any process

## MODIFIED Requirements

### Requirement: Durable guidance for agent diagnostics

The operator guides SHALL cover defaults and example differences, failure
handling, log fields, rotation, exclusive ownership, limitations for
uncooperative writers, SQL disclosure, statistics and migration.
The contributor handoff and OpenSpec instructions SHALL require future
changes to assess events, levels, safe fields, repeat policy and tests.
Guidance for operators and contributors SHALL describe the leading dot
convention for log support files and stable agent-based ownership. Guides
SHALL cover filename variables, finding the current log, daily numbering,
disabled rotation and replacing the development-only log.file key.

#### Scenario: Investigate a missing sample

- **WHEN** an operator follows the documentation
- **THEN** they can distinguish failures, skips and slow successes and enable detail safely

#### Scenario: Add another collector

- **WHEN** a contributor checks guidance for a feature unrelated to logging
- **THEN** it points to the logging contract and explains how to test new diagnostics

#### Scenario: Run the shared sandbox

- **WHEN** an operator uses the sandbox launcher
- **THEN** the example agent and HTTPS dashboard manage their own log files in the shared directory
- **AND** the development guide explains the shared process scope and where to look for startup failures

### Requirement: Network ports and migration

The README SHALL include a Network ports table. The guides and supplied
configurations SHALL agree on TCP 19260 for the first agent, 19261–19268
as suggestions for additional agents and 19269 for the dashboard. The
guides SHALL explain how to select explicit ports outside this block,
upgrade one component at a time and roll back.

#### Scenario: First installation
- **WHEN** a reader follows the Quick Start with the example configurations
- **THEN** API requests and the dashboard's local agent use 19260 and the browser uses 19269

#### Scenario: Sandbox agent and HTTPS dashboard
- **WHEN** a contributor checks the sandbox settings against the guide
- **THEN** agent-example matches the API listener on 19260 and the dashboard serves HTTPS at 127.0.0.1:19269

#### Scenario: Two sandbox agents
- **WHEN** a contributor extends the sandbox with a second agent on the first suggested additional port
- **THEN** the directory entries match the API listeners on 19260 and 19261 and the dashboard listens on 19269

#### Scenario: Avoid a failed connection after an upgrade
- **WHEN** an installation relies on the previous implicit ports
- **THEN** the guides show how to pin the previous ports or change listeners and clients together
- **AND** they cover access rules, proxies and the log identity of a dashboard with no explicit name
