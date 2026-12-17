## Purpose

Identify a manual refresh or custom period load while it is in progress.

## ADDED Requirements

### Requirement: Manual load feedback

Refresh on Agents, the dashboard and a standalone chart, and Apply for
Custom period on both chart views, SHALL show only their centered text
at rest. While a manual action has outstanding work, its button SHALL
show only the existing centered rotating arrows and retain its accessible
name. The button SHALL preserve its dimensions, styling and position
throughout. With reduced motion enabled the arrows SHALL remain still.

Each action SHALL track its own work through the final success, failure,
timeout, cancellation or replacement. Background work SHALL neither
activate nor prolong the indicator. The original label SHALL return
as soon as the button has no outstanding work.

#### Scenario: Manual directory check

- **WHEN** an operator presses Refresh and one agent finishes before another
- **THEN** the arrows remain visible until the check finishes or is canceled
- **AND** a failed check also restores Refresh

#### Scenario: Background activity

- **WHEN** the directory opens, a scheduled check runs, a category opens or the dashboard polls
- **THEN** that activity leaves Refresh and Apply showing their labels when no manual action is pending

#### Scenario: Manual refresh across chart views

- **WHEN** Refresh requests connectivity and the open panels or standalone chart, even with polling off
- **THEN** the arrows remain until the last associated request ends, including any queued by the action
- **AND** with all categories closed the indicator follows the connectivity check alone

#### Scenario: Apply a period

- **WHEN** a valid Custom period loads data for visible charts inheriting the dashboard range
- **THEN** Apply shows the arrows until those loads end and Refresh stays unchanged
- **AND** a rejected period, a period with no eligible charts or editing the auto-refresh interval starts no indicator

#### Scenario: Concurrent or interrupted actions

- **WHEN** another action starts before a manual request finishes or a panel is closed during a load
- **THEN** an earlier completion cannot clear newer work and canceled work cannot leave arrows on the button
- **AND** unrelated requests do not prevent a completed action from showing its label
