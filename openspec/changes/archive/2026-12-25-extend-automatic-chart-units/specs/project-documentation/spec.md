## Purpose

Help operators configure and check automatic units.

## MODIFIED Requirements

### Requirement: Derived calculations guidance

Operator guidance SHALL include the percentage, byte, duration and gauge change examples, input types and units, precision, zero and gap handling, time tolerance, history limits, required versions and migration. It SHALL describe automatic scale selection on named comparisons and stacks, common input units, visibility and the existing rules for grouping columns.

#### Scenario: Choose a display
- **WHEN** one byte input supplies multiple charts
- **THEN** the guide explains one conversion per presentation and how to preserve old MB history

#### Scenario: Plot checkpoint time
- **WHEN** an operator enables the optional duration example
- **THEN** the guide identifies the millisecond source, the automatic ladder, result period, threshold units, compatible versions and rollback settings

#### Scenario: Inspect a stack
- **WHEN** an operator wants to compare PostgreSQL series and then stack them
- **THEN** the guides explain supported settings, concurrent totals and threshold units
- **AND** both public configuration sets demonstrate automatic units on additional chart forms without adding default collection
