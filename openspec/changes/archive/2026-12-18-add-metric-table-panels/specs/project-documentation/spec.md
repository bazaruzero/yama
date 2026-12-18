## Purpose

Help operators investigate PostgreSQL state and transitions.

## ADDED Requirements

### Requirement: Table panel guidance

The guides SHALL document agent and dashboard requirements, opt-in YAML examples, annotations, time semantics, a paged HTTP example, data limits, source safety and how to distinguish errors from empty states. They SHALL keep the default chart example working.

#### Scenario: Reconstruct an incident
- **WHEN** the operator follows the role and version examples
- **THEN** they can enable a table, select a historical period, inspect stored values in both directions and understand why a timestamp can predate the period
- **AND** they can distinguish a missing history route from a period with no records

#### Scenario: Place the server state above categories
- **WHEN** an operator follows the graph configuration and upgrade guides
- **THEN** they can distinguish Boolean `category: false` from a string label or Default, predict loading and bulk actions, and remove the option before a downgrade
