## Purpose

Define the default API address independently of the monitored database.

## ADDED Requirements

### Requirement: Agent API listen default

The agent SHALL use `:19260` when `api.listen` is omitted or an empty
string. It SHALL honor explicit valid listen addresses, including ports
outside 19260–19269. It SHALL bind only the selected address and fail
startup if it cannot bind.

#### Scenario: Minimal configuration
- **WHEN** an operator omits the API address and PostgreSQL port
- **THEN** the agent uses `:19260` for the API and 5432 for PostgreSQL

#### Scenario: Explicit previous port
- **WHEN** the operator sets `api.listen` to `127.0.0.1:8080`
- **THEN** the API uses only that loopback address and port

#### Scenario: Conflicting listener
- **WHEN** the selected API port is already in use on the selected address
- **THEN** startup fails without trying a neighboring port
