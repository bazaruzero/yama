## Purpose

Provide runnable byte-based monitoring examples and a migration path.

## ADDED Requirements

### Requirement: Portable byte monitoring template and guidance

The project SHALL ship a password-free example agent configuration, dashboard, graphs, metrics and matching SQL in `template/`. Templates and optional examples SHALL use numeric byte inputs and select IEC for automatic size and throughput graphs. Operator documentation SHALL cover SI and IEC, threshold units, precision, visibility, version requirements, offline checking, migration and rollback.

#### Scenario: Start from the template
- **WHEN** an operator follows the documented setup in a fresh checkout
- **THEN** the definitions and SQL pass the offline check without private settings or a live database
- **AND** size and temporary volume inputs use raw bytes with their original polling and coverage rules

#### Scenario: Preserve old histories
- **WHEN** an operator replaces decimal megabyte inputs
- **THEN** the guide gives distinct names for byte inputs and explains how to keep old histories and revert
