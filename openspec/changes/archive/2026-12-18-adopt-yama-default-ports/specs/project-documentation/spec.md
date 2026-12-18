## Purpose

Help operators choose, upgrade and verify YAMA endpoints.

## ADDED Requirements

### Requirement: Network ports and migration

The README SHALL include a Network ports table. The guides and supplied
configurations SHALL agree on TCP 19260 for the first agent, 19261–19268
as suggestions for additional agents and 19269 for the dashboard. The
guides SHALL explain how to select explicit ports outside this block,
upgrade one component at a time and roll back.

#### Scenario: First installation
- **WHEN** a reader follows the Quick Start with the example configurations
- **THEN** API requests and the dashboard's local agent use 19260 and the browser uses 19269

#### Scenario: Two sandbox agents
- **WHEN** a contributor checks the sandbox settings against the guide
- **THEN** the directory entries match the API listeners on 19260 and 19261 and the dashboard listens on 19269

#### Scenario: Avoid a failed connection after an upgrade
- **WHEN** an installation relies on the previous implicit ports
- **THEN** the guides show how to pin the previous ports or change listeners and clients together
- **AND** they cover access rules, proxies and the log identity of a dashboard with no explicit name
