## Purpose

Allow operators to describe the unit of an entire chart in a graphs file.

## ADDED Requirements

### Requirement: Optional chart unit

A named metric chart or a family chart SHALL accept an optional graph-level YAML string `unit`. The dashboard SHALL trim surrounding whitespace and use the remaining free text as a single label for that graph. Omission and blank strings SHALL configure no label. Explicit nulls, non-string values and units inside a metric reference or threshold SHALL fail startup. The error SHALL identify the file, graph or index and offending field without echoing the supplied unit.

#### Scenario: Independent units

- **WHEN** one chart has `unit: "%"` and a family chart has `unit: "  calls/second  "`
- **THEN** the charts have the independent labels `%` and `calls/second`

#### Scenario: Empty default

- **WHEN** a chart omits the field or uses an empty or whitespace-only string
- **THEN** its unit label is absent

#### Scenario: Invalid chart unit

- **WHEN** a chart supplies a number, Boolean, null, sequence or mapping as its unit
- **THEN** the dashboard rejects the file at startup and identifies the graph and `unit` field

#### Scenario: Misplaced unit

- **WHEN** a metric list item or a threshold contains `unit`
- **THEN** startup fails with a diagnostic identifying that field and entry in the graph

## MODIFIED Requirements

### Requirement: Table format and metric labels

A graph SHALL accept the optional YAML string `format` with values `chart` (default) or `table`. The per-graph configuration rules for `rate` and `thresholds` SHALL apply only to charts. A table SHALL use `metric` and retain category, description, name and ordered references. It SHALL reject `family`, `stack_order`, `chart`, `column_chart`, `rate`, `unit`, `transparency`, `thresholds` and `color_hex` at any applicable level even when explicitly false or empty. Only a table metric list object MAY specify `display_name`, a nonblank string trimmed for display. The original name SHALL continue to identify the metric and determine duplicates. Invalid inputs including explicit nulls SHALL fail startup with a diagnostic naming the file, offending panel or index and field.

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
