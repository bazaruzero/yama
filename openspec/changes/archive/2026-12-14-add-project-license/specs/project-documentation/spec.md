## Purpose

Help a reader find the terms for YAMA and the notices for included software.

## ADDED Requirements

### Requirement: Project license and third-party notices

The root README SHALL identify the license for YAMA as GNU Affero General
Public License version 3 only (`AGPL-3.0-only`) and link to the unmodified
license text in `LICENSE` and the separate `THIRD_PARTY_NOTICES.md`.

#### Scenario: Check the version without network access

- **WHEN** a reader opens the README in an offline checkout
- **THEN** both links resolve locally and the license contains the full GNU AGPL v3 text
- **AND** the project grant unambiguously selects version 3 only, regardless of the example in the license appendix

#### Scenario: Distribute a binary or host a modified version

- **WHEN** an operator reads the license section
- **THEN** it points to the source obligations for binary distribution and the free source offer to remote users of modified versions
- **AND** it adds no commercial ban or requirement to contribute changes upstream

#### Scenario: Identify separately licensed components

- **WHEN** a reader follows the notices link
- **THEN** the bundled dashboard library and imported development schema have distinct credits and license texts
- **AND** the reader can identify the Go toolchain and third-party modules used by the standard builds, their versions, licenses and applicable notices without following external links

### Requirement: Branch selection for new work

The repository guidance and bridge workspace instructions SHALL direct
agents to work on `main` for new changes unless the user explicitly names
another branch in the prompt.

#### Scenario: Start a change without a branch request

- **WHEN** the user requests new work without specifying a target branch
- **THEN** the agent uses the checkout of `main` without creating a feature branch or a separate worktree by default

#### Scenario: Honor an explicit target

- **WHEN** the user names another branch for a new change
- **THEN** the agent uses that branch throughout the change, including apply

#### Scenario: Continue a change

- **WHEN** a user resumes an active change without requesting a branch switch
- **THEN** the agent continues in the matching workspace and preserves pending edits

### Requirement: License maintenance guidance

The contributor handoff SHALL explain when to review upstream terms,
preserve notices and update the inventory while keeping the project
license unchanged unless the maintainer explicitly approves a change.

#### Scenario: Change a dependency, bundled asset or tool

- **WHEN** an agent adds, updates or removes third-party material
- **THEN** the guide calls for checking applicable terms and updating the notices as needed
- **AND** it directs the agent to raise unresolved compatibility concerns before introducing a dependency

#### Scenario: Change Go inputs

- **WHEN** Go dependencies or the toolchain change
- **THEN** the guide explains how to compare both rebuilt binaries with the documented inventory
