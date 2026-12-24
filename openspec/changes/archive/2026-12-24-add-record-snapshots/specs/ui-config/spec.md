## MODIFIED Requirements

### Requirement: Table format and metric labels

A graph SHALL accept the optional YAML string `format` with values `chart` (default), `table` or `records`. The per-graph configuration rules for `rate` and `thresholds` SHALL apply only to charts. A table SHALL use `metric` and retain category, description, name and ordered references. It SHALL reject `family`, `stack_order`, `chart`, `column_chart`, `rate`, `unit`, `transparency`, `thresholds` and `color_hex` at any applicable level even when explicitly false or empty. Only a scalar table metric list object MAY specify `display_name`, a nonblank string trimmed for display. The original name SHALL continue to identify the metric and determine duplicates. Invalid inputs including explicit nulls SHALL fail startup with a diagnostic naming the file, offending panel or index and field.

#### Scenario: Backward compatibility
- **WHEN** format is omitted or set to chart
- **THEN** existing chart settings and validation remain in effect

#### Scenario: Labeled entries
- **WHEN** a table combines a plain metric name with an object naming server_role and labeling it Role
- **THEN** the references retain file order and only the labeled entry receives a display override in this table
- **AND** a single name or one-item list is also valid

#### Scenario: Incompatible settings
- **WHEN** a table includes a family or plot setting, a chart uses a display name, or a format or label is invalid
- **THEN** the dashboard rejects the definition locally and identifies the invalid field

#### Scenario: Unit on a table
- **WHEN** a table declares `unit` even as an empty string
- **THEN** the dashboard rejects it as a chart setting and names the file, panel and field

## ADDED Requirements

### Requirement: Single records reference

A records panel SHALL take a single PostgreSQL metric name and normal panel metadata. Reject lists, OS source and chart-specific options including explicit false and null values.

#### Scenario: Unsupported graph
- **WHEN** a records panel requests rates or more than one series
- **THEN** startup fails with safe field context
