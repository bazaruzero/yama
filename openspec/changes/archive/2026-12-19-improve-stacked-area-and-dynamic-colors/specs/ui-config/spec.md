## MODIFIED Requirements

### Requirement: Graphs configuration file
The system SHALL load a separate graphs YAML file defining dashboard panels. Each graph SHALL declare a unique nonempty display `name` and MAY declare a `description` (default empty). A graph SHALL use either `metric` or `family`. The `metric` field SHALL accept a single series name or a nonempty ordered list of entries. Each entry SHALL be either a string naming the series or an object with a nonblank string `name` and an optional `color_hex` for charts or an optional `display_name` for tables. The list SHALL accept any mixture of these forms, including plain metric names and multi children, and each series name SHALL occur at most once. A family graph SHALL declare one nonempty dynamic family name. In chart format either graph form MAY set the Boolean field `column_chart`, which defaults to `false`. On a named chart, the only explicit `chart` setting SHALL be `stacked_area`, valid for a scalar or list with or without `rate`. The frontend SHALL reject it with any explicit `column_chart` value. On a family chart, `chart` SHALL accept `line`, `stacked_area` and `stacked_bar`. When `column_chart` is omitted, these values select independent lines, stacked areas and stacked columns respectively. An explicit `column_chart` value takes precedence over `stacked_area` or `stacked_bar`. The frontend SHALL reject `chart: line` combined with either explicit Boolean value for `column_chart`, naming the file, graph and conflicting fields. The system SHALL reject malformed references, mixed definitions, invalid Boolean values, duplicate graph names, and unknown fields at startup with an error naming the file and offending graph or field.

A graph-level `color_hex` SHALL be accepted only with a scalar string `metric`. In a list, each override SHALL occur in the object naming its series. A family graph SHALL reject `color_hex`. A supplied color SHALL be a YAML string consisting of a hash followed by exactly six hexadecimal digits, allowing either case. A null or malformed value SHALL cause startup to fail with an error identifying the file, graph, and color field. A missing name or a malformed, unknown, or duplicate object field SHALL be reported with the file, graph, and affected entry.

The frontend SHALL validate local graph definitions without validating metric names or family names against the agent at startup.

In chart format either graph form MAY specify the graph-level field `transparency` as a YAML integer from 0 through 100 inclusive. Omission SHALL select full opacity on stacked areas and the existing appearance on other chart types. The field SHALL apply to the whole graph. A value outside the accepted range, a value of another YAML type including explicit null, or a `transparency` field inside a metric list entry SHALL cause startup to fail with an error identifying the file, graph, and field.

#### Scenario: Graph with all fields
- **WHEN** the graphs config defines a graph with name, metric, and description
- **THEN** the dashboard renders one panel titled with that name, showing the configured metric and offering the description from the button beside the title

#### Scenario: Duplicate graph names rejected
- **WHEN** two graph definitions share the same name
- **THEN** the frontend exits with a non-zero status and an error naming the duplicate

#### Scenario: Missing metric rejected
- **WHEN** a graph definition omits both the metric and family references
- **THEN** the frontend exits with a non-zero status and an error naming the graph and the missing field

#### Scenario: Unknown graph field rejected
- **WHEN** a graph definition contains a field outside the supported graph configuration fields
- **THEN** the frontend exits with a non-zero status and a parse error identifying the unknown field

#### Scenario: Empty graphs list accepted
- **WHEN** the graphs config defines an empty list of graphs
- **THEN** the frontend starts and serves a dashboard with no panels

#### Scenario: Metric list accepted
- **WHEN** a graph definition sets `metric` to a list of two or more series names
- **THEN** the frontend starts and the graph is registered with those series, rendered as one panel

#### Scenario: Metric list with one entry accepted
- **WHEN** a graph definition sets `metric` to a list containing exactly one series name
- **THEN** the frontend starts and the graph behaves identically to the scalar form for that series

#### Scenario: Empty metric list rejected
- **WHEN** a graph definition sets `metric` to an empty list
- **THEN** the frontend exits with a non-zero status and an error naming the graph and the empty metric field

#### Scenario: Duplicate metric names in one graph rejected
- **WHEN** a graph definition's `metric` list contains the same series name twice, including once as a string and once as an object
- **THEN** the frontend exits with a non-zero status and an error naming the graph and the duplicate series name

#### Scenario: Non-scalar non-list metric rejected
- **WHEN** a graph definition sets `metric` to a YAML mapping
- **THEN** the frontend exits with a non-zero status and an error naming the graph and the invalid metric field

#### Scenario: Mixed series in one graph accepted
- **WHEN** a graph definition's `metric` list mixes a multi-metric sub-series name with an unrelated plain metric name
- **THEN** the frontend starts and the graph is registered with all listed series

#### Scenario: Scalar color accepted
- **WHEN** a graph sets `metric: active_sessions` and `color_hex: "#3EA31C"`
- **THEN** the frontend registers that color for the scalar series

#### Scenario: Color and name can share a list entry
- **WHEN** a metric list contains the object `{name: db_stats.commits, color_hex: "#3ea31c"}` and the string `db_stats.rollbacks`
- **THEN** the frontend registers the two names in the same order with an override for commits only

#### Scenario: Misplaced color rejected
- **WHEN** a family graph or a graph with a metric list of any length has a graph-level `color_hex`
- **THEN** the frontend exits with an error identifying the file, graph, and color field

#### Scenario: Malformed color rejected
- **WHEN** a graph supplies `color_hex` as null, a value of another YAML type, or a string outside six-digit hex syntax
- **THEN** the frontend exits with an error identifying the file, graph, and color field

#### Scenario: Invalid metric object rejected
- **WHEN** a metric object has a missing or malformed name, an unknown field, or duplicate fields
- **THEN** the frontend exits with an error identifying the file, graph, and entry

#### Scenario: Dynamic family graph accepted
- **WHEN** a graph names one `family` and omits both display settings
- **THEN** the frontend registers a stacked area panel without requiring category declarations or an agent startup request

#### Scenario: Independent lines and stacks for one family
- **WHEN** two graphs reference the same family, one with `chart: line` and the other with `column_chart: true`
- **THEN** the frontend registers the first panel for independent lines and the second for stacked columns

#### Scenario: Conflicting explicit settings fail startup
- **WHEN** a family graph combines `chart: line` with `column_chart: false` or `column_chart: true`
- **THEN** startup fails with an error identifying the file, graph and both fields before querying the agent

#### Scenario: Columns are selected per graph
- **WHEN** one graph sets `column_chart: true` and another sets `column_chart: false` or omits the setting
- **THEN** the frontend uses columns for the first graph and the standard display for the other graph

#### Scenario: Preview graph setting compatibility
- **WHEN** a family graph sets `chart: stacked_bar` and also sets `column_chart: false`
- **THEN** the frontend uses stacked areas

#### Scenario: Malformed column chart option rejected
- **WHEN** a graph supplies `column_chart` as a string, number, collection, or explicit null
- **THEN** the frontend reports the invalid graph and field before serving

#### Scenario: Conflicting graph forms rejected
- **WHEN** a graph mixes `metric` and `family` or supplies an unsupported or inapplicable chart mode
- **THEN** the frontend reports the invalid graph and configuration field before serving

#### Scenario: Graph transparency accepted for named and dynamic graphs
- **WHEN** one graph with `metric` sets `transparency: 0` and another with `family` sets `transparency: 100`
- **THEN** the frontend registers both values at graph level and uses full opacity for areas and the existing defaults for other charts when omitted

#### Scenario: Invalid graph transparency rejected
- **WHEN** `transparency` is out of range, a non-integer YAML value, explicit null, or supplied inside a metric list entry
- **THEN** frontend startup fails with an error identifying the file, graph, and field

#### Scenario: Named area and rate
- **WHEN** a scalar or ordered list uses `chart: stacked_area` with `rate: true`
- **THEN** the dashboard registers an area graph of named rates

#### Scenario: Invalid named mode
- **WHEN** a named area also supplies `column_chart: false` or a named graph sets `chart: line` or `chart: stacked_bar`
- **THEN** startup fails with a graph and field diagnostic

### Requirement: Table format and metric labels

A graph SHALL accept the optional YAML string `format` with values `chart` (default) or `table`. The per-graph configuration rules for `rate` and `thresholds` SHALL apply only to charts. A table SHALL use `metric` and retain category, description, name and ordered references. It SHALL reject `family`, `stack_order`, `chart`, `column_chart`, `rate`, `transparency`, `thresholds` and `color_hex` at any applicable level even when explicitly false or empty. Only a table metric list object MAY specify `display_name`, a nonblank string trimmed for display. The original name SHALL continue to identify the metric and determine duplicates. Invalid inputs including explicit nulls SHALL fail startup with a diagnostic naming the file, offending panel or index and field.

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

## ADDED Requirements

### Requirement: Family area priorities

Only an effective family area SHALL accept `stack_order`, an ordered sequence of unique nonblank strings. Category identities SHALL be exact, case-sensitive and untrimmed. Entries refer to category names when stack_groups is enabled and full keys otherwise. Omission and an empty sequence SHALL mean no priorities. This field SHALL NOT filter observations. Null, wrong types, repeats and inapplicable modes SHALL fail startup with file, graph and field context.

#### Scenario: Optional priorities
- **WHEN** a family uses `chart: stacked_bar`, `column_chart: false` and `stack_order: [CPU, "IO:WALSync"]`
- **THEN** it accepts both priorities even if the agent is unavailable

#### Scenario: Wrong effective mode
- **WHEN** a table, named graph, family line or family column defines `stack_order`, including an empty list
- **THEN** the dashboard rejects that setting before serving

#### Scenario: Invalid priority entry
- **WHEN** a family area supplies `stack_order: [CPU, CPU]` or includes a blank, null, numeric or nested entry
- **THEN** the dashboard rejects the graph and identifies `stack_order`

### Requirement: Area smoothing width

Only an effective named or family stacked area SHALL accept smoothing_px after resolving column_chart. It SHALL be a nonnegative YAML integer in CSS pixels, defaulting to 11. Explicit zero SHALL disable smoothing. Invalid types, negative values and use on a table, column or line SHALL fail startup with file, graph and field context.

#### Scenario: Default and explicit zero
- **WHEN** a named area omits smoothing_px and a default family area uses smoothing_px: 0
- **THEN** the former uses 11 and the latter keeps unsmoothed display data

#### Scenario: Effective mode and strict value
- **WHEN** a family stacked_bar with column_chart: false supplies smoothing_px: 7
- **THEN** the effective area uses 7
- **AND** a column, table or line specifying this field, or an area supplying a string, null, fraction, negative or Boolean fails validation

### Requirement: Family group and missing-member options

An effective family area MAY set smoothing_missing to break (default) or zero. It MAY set stack_groups with required nonblank string inherit_from and metric_prefix, optional nonblank string separator (default colon) and optional shades (contrast). The loader SHALL resolve the named non-table source in the same file independent of declaration order. Strip the literal prefix from each matching full metric name to obtain distinct nonblank categories without the separator. Retain the source's original positions and color overrides. Require at least one match. Reject invalid types, nulls, unsupported settings, unknown or duplicate keys, invalid references and inapplicable modes with safe file, graph and field context. No agent access is required.

#### Scenario: Inherit configured groups
- **WHEN** a family area refers to a later named chart containing wet.CPU and wet.IO by metric_prefix wet. with smoothing_missing zero
- **THEN** its categories are CPU and IO in the named chart's order and zero mode is enabled

#### Scenario: Invalid options
- **WHEN** a graph sets an unsupported missing policy, refers to a family, table or missing source, supplies a prefix with no matches or uses either option outside a family area
- **THEN** startup fails with safe configuration context

#### Scenario: Legacy settings
- **WHEN** a family area omits these settings
- **THEN** exact priority rules apply and a missing series ends its own averaging run
