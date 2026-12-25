## Purpose

Help operators configure and check automatic units.

## MODIFIED Requirements

### Requirement: Derived calculations guidance

Operator guidance SHALL include the percentage, byte, duration and gauge change examples, input types and units, precision, zero and gap handling, time tolerance, history limits, required versions and migration.

#### Scenario: Choose a display
- **WHEN** one byte input supplies multiple charts
- **THEN** the guide explains one conversion per presentation and how to preserve old MB history

#### Scenario: Plot checkpoint time
- **WHEN** an operator enables the optional duration example
- **THEN** the guide identifies the millisecond source, the automatic ladder, result period, threshold units, compatible versions and rollback settings
