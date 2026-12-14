## Purpose

Help a development assistant take over YAMA work without prior conversation
history or a particular editor.

## ADDED Requirements

### Requirement: Portable guidance for development agents

The repository SHALL provide a single English `AGENTS.md` at its root.
The development guide SHALL link to it for tools that need an explicit
instruction to read it.

#### Scenario: Find the code for a metric and a chart

- **WHEN** an assistant starts with only the checkout
- **THEN** it can trace the path from PostgreSQL to a dashboard panel and locate the relevant examples, specifications, tests and setup instructions

#### Scenario: Resume unfinished work

- **WHEN** a matching change and local edits already exist
- **THEN** the guide explains how to identify the branch, inspect pending work and continue the correct OpenSpec step while preserving other edits
- **AND** it requires English for all repository content and commit messages

#### Scenario: A required tool is missing

- **WHEN** an assistant lacks an integration or a required bridge capability
- **THEN** the guide distinguishes the portable command-line workflow from steps that need additional support and explains how to report the gap

#### Scenario: Prepare an isolated smoke test

- **WHEN** existing services, configuration or data may share the host
- **THEN** the guide identifies how to avoid interrupting those services, changing existing data or exposing credentials

#### Scenario: Await review and finish one change

- **WHEN** apply is complete and the maintainer has yet to approve finalization
- **THEN** the guide calls for reporting the result and checks, leaving the work available for review and handling feedback within that change
- **AND** it reserves verification, retrospective, spec synchronization, archive and one local commit for explicit approval
- **AND** it distinguishes permission to commit from permission to publish
