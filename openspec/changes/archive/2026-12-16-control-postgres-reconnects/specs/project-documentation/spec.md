## ADDED Requirements

### Requirement: PostgreSQL outage and service operations

The agent guide SHALL explain retry options, manual and systemd use, safe
diagnostics, status codes, startup and runtime recovery, the scope of
protection against repeated login failures and upgrade and rollback steps.
It SHALL link to detailed operator guidance by scenario, covering the
effects on collection and history, log events, retry decisions, exit
status and operator action. Include numeric examples for the default
timing, jitter on and off, changed settings and invalid values.

#### Scenario: Unattended operation

- **WHEN** an operator deploys YAMA as a service
- **THEN** a complete example unit, installation and inspection steps show automatic restart for operational failure but exclude 77 and 78
- **AND** the guide explains how to correct credentials or server access and restart manually, including the effect of reboot

#### Scenario: Investigate missing measurements

- **WHEN** an operator sees a reachable agent during a database outage
- **THEN** the guide distinguishes readable history and dashboard availability from successful collection and explains retry and recovery logs

#### Scenario: Diagnose an observed failure

- **WHEN** an operator needs to predict behavior during startup, collection or recovery
- **THEN** the guide covers password rotation, parallel workers, access rules and transport fallback, statement versus login errors, TLS and configuration failures, limited slots with or without usable sessions, network and server downtime, recovery and shutdown
- **AND** the operator can distinguish the connection budget, the query deadline and the wait before each retry

#### Scenario: Read one minute reminder

- **WHEN** an operator sees connection_unavailable
- **THEN** the guide explains the per-window repeats, cumulative failure count, elapsed duration, absolute UTC times and the retry_in_ms field found only on connection_lost

#### Scenario: Check elapsed retry delays

- **WHEN** an operator wants to confirm that the agent waited between attempts
- **THEN** the guide shows how to read the retry number, planned wait and elapsed wait in the INFO reconnecting event and how it relates to failures, reminders, recovery and the selected log level
