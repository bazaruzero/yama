## Purpose

Defines how the frontend validates system settings, agent endpoints and shared or per-agent graph files at startup.

## Requirements

### Requirement: Frontend system configuration file
The system SHALL load a frontend system configuration file in YAML format containing the legacy agent backend address (`agent.host` defaults to `localhost`, `agent.port` defaults to `19260`), the HTTP timeout for calls to the agent (`agent.timeout`, a positive duration defaulting to `5s`), the dashboard listen address (`ui.listen`, defaulting to `:19269`), and the polling interval for automatic refresh (`refresh.interval`, a positive duration defaulting to `5s`). The system SHALL apply documented defaults for every optional field. Any duration field set to zero or a negative value, and any field that cannot be parsed, SHALL cause exit with a non-zero status and an error naming the file and field. Unknown and duplicate fields SHALL be rejected. The frontend SHALL accept either the legacy `agent` section or a nonempty `agents` map, rejecting simultaneous sections. With legacy settings or no section, the sole ID SHALL be `default`. The independent positive duration `refresh.agent_healthcheck_interval` SHALL default to 30s. These durations SHALL accept duration strings and integer seconds.

#### Scenario: Minimal config applies defaults
- **WHEN** the frontend is started with a system config containing only the agent address fields
- **THEN** the frontend listens on `:19269`, polls every 5 seconds, and bounds agent calls at 5 seconds

#### Scenario: Fully specified config honored
- **WHEN** the system config sets the agent host/port to a remote agent, `ui.listen` to a custom address, and a 30-second polling interval
- **THEN** the frontend uses that remote agent on selection and serves the dashboard on the custom address with 30-second refresh

#### Scenario: Non-positive duration rejected
- **WHEN** the system config sets `refresh.interval` to `0s` or a negative duration
- **THEN** the frontend exits with a non-zero status and an error naming `refresh.interval` and its file

#### Scenario: Unknown field rejected
- **WHEN** the system config contains a field other than the documented system fields
- **THEN** the frontend exits with a non-zero status and a parse error identifying the unknown field

#### Scenario: Malformed YAML
- **WHEN** the system config file is not valid YAML
- **THEN** the frontend exits with a non-zero status and an error message identifying the file and parse problem

#### Scenario: Old and new settings mixed
- **WHEN** a file contains both agent and agents or explicitly defines an empty agents map
- **THEN** startup fails with the file and offending settings identified

#### Scenario: Legacy configuration and independent directory interval
- **WHEN** a legacy deployment sets a 15-second chart refresh and no health interval
- **THEN** it has one agent named default and the directory checks every 30 seconds
- **AND** an explicit positive health interval in integer seconds changes only directory checks

#### Scenario: Preserve listener and agent port during an upgrade
- **WHEN** the operator sets `agent.port` to 8080 and `ui.listen` to `127.0.0.1:8081`
- **THEN** the dashboard connects to port 8080 and listens only on `127.0.0.1:8081`

#### Scenario: Dashboard address unavailable
- **WHEN** the selected dashboard address is already in use
- **THEN** startup fails without trying a neighboring port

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

### Requirement: Optional graph category

Each `metric` or `family` graph in `graphs.yaml` MAY declare `category` at graph level as a string or Boolean `false`. The frontend SHALL trim surrounding whitespace, preserve internal spelling and case, and use `Default` for missing or blank strings. An explicit `Default` SHALL address the same category. Boolean `false` SHALL place any chart or table outside all categories. Strings such as `"false"` and `no` SHALL remain ordinary labels. The frontend SHALL reject Boolean `true`, explicit null and all other unsupported types at startup with the file, graph and field identified. Graph names SHALL remain unique across the file.

#### Scenario: Mixed configuration
- **WHEN** one graph omits the field, one uses a whitespace string and one uses `Default`
- **THEN** all three belong to the same Default category

#### Scenario: Shared names and case
- **WHEN** a named graph specifies `" Sessions "`, a family graph specifies `Sessions` and another graph specifies `sessions`
- **THEN** the first two share Sessions and the last belongs to a separate lowercase category
- **AND** the category has no effect on dynamic series identities

#### Scenario: Invalid category
- **WHEN** a graph uses a number, Boolean `true`, null, sequence or mapping for category
- **THEN** startup fails with the file, graph name and category field in the diagnostic

#### Scenario: Duplicate graph across categories
- **WHEN** graphs in two categories use the same graph name
- **THEN** startup fails with a duplicate graph diagnostic

#### Scenario: Opt out of grouping
- **WHEN** a named chart, a family chart and a table use `category: false`
- **THEN** each appears outside the category disclosures
- **AND** graphs using `category: "false"` and `category: no` belong to sections named false and no respectively

### Requirement: Configured agent endpoint for display
The frontend SHALL use each agent's effective host and port as the displayed agent endpoint. These fields identify the API destination. The frontend SHALL obtain the monitored PostgreSQL source via that API without requiring access to the agent's configuration file.

#### Scenario: Agent on a different machine
- **WHEN** `webui.yaml` selects a remote agent endpoint
- **THEN** the displayed agent endpoint uses that host and port, and source discovery is performed against that endpoint

#### Scenario: Default agent endpoint
- **WHEN** neither an `agent` nor an `agents` section is provided
- **THEN** the frontend displays `localhost:19260` as the agent endpoint

### Requirement: Named multi group in column charts
A named graph with `column_chart: true` and at least two series SHALL select stacked columns when each series name has nonempty parent and child parts separated by the last dot, and all parents are identical. The frontend SHALL check the full configured list, including hidden and empty series, without contacting the agent. This convention applies to both string and object metric entries. The list's configured order SHALL define the bottom-to-top order. Other named column graphs SHALL use adjacent columns.

#### Scenario: Dotted parent names
- **WHEN** a column graph lists `database.stats.commits` and `database.stats.rollbacks`
- **THEN** it stacks those series as the `database.stats` group

#### Scenario: Mixed or unrelated series
- **WHEN** the graph also includes an undotted series or a child of another parent
- **THEN** the graph keeps adjacent columns

### Requirement: Per-graph threshold configuration
Either graph form SHALL accept an optional graph-level `thresholds` sequence in `graphs.yaml`. Each entry SHALL be a mapping with exactly one source, either a finite YAML number `value` or a nonempty string `metric` naming a sampled gauge or multi child on a PostgreSQL chart. Both sources SHALL use bytes or bytes per result period for automatic byte conversions, the declared duration input unit per result period for automatic durations and the configured Y-axis units otherwise. The dashboard SHALL scale both threshold sources alongside automatic byte and duration readings and leave other configured PostgreSQL levels unchanged. Signed, zero and fractional values SHALL be accepted. An entry MAY set a string `label`, a string `color_hex` consisting of a hash and six hexadecimal digits, and a string `line_style` with value `dashed` or `solid`. A missing or blank label SHALL select the numeric display. Omitted color and style SHALL select a neutral gray dashed line. Omission of the list and an empty sequence SHALL configure zero thresholds.

Malformed values, null fields, missing values, and unknown or duplicate entry fields SHALL cause startup to fail. An invalid list SHALL identify the config file, graph and `thresholds` field. An invalid entry SHALL also identify its position and the affected field where applicable. Thresholds SHALL be scoped to the graph and its common Y axis.

#### Scenario: Multiple configured levels
- **WHEN** one graph defines `value: 80` with a label, color and dashed style and `value: 95` with a different color and solid style
- **THEN** it uses the two configured lines and another graph for the same series can have its own threshold list

#### Scenario: Minimal threshold on a fraction
- **WHEN** a graph of fractional values sets only `value: 0.8`
- **THEN** the configuration selects a gray dashed line at 0.8 with a numeric display

#### Scenario: Strict validation
- **WHEN** a graph contains `thresholds: null`, an entry without a source or with both sources, a quoted number, a non-finite value, an invalid color, `line_style: dotted`, or an unexpected entry field
- **THEN** startup fails and identifies the invalid location

#### Scenario: A fixed physical limit
- **WHEN** an automatic throughput graph specifies a threshold of 1048576
- **THEN** the threshold represents 1048576 B/s throughout all selections

### Requirement: Per-graph rate configuration

A chart MAY declare `rate` as a graph-level YAML Boolean, defaulting to `false`. For a named chart `true` SHALL declare counter semantics for every series including a multi child without consulting the agent for types. For a dynamic PostgreSQL family chart `true` SHALL request an independent rate for each counter key. A disabled rate SHALL preserve recorded values unless another transformation is enabled. Tables SHALL reject the field and OS graphs SHALL reject `true`.

Only a dynamic PostgreSQL family chart with `rate: true`, `delta: true` or a counter ratio MAY specify `reset_family`. It SHALL be a nonblank YAML string naming a different family. Invalid configuration SHALL fail at startup with the file, graph and field identified. Validation SHALL require no network access.

#### Scenario: Configured counter rate
- **WHEN** the DBA sets `rate: true` on a graph referencing `db_stats.commits` and `db_stats.rollbacks`
- **THEN** both series use rates and the frontend can start while the agent is unavailable

#### Scenario: Default display
- **WHEN** a chart omits `rate` or sets it to `false` without a reset reference or another transformation
- **THEN** the chart displays the recorded readings

#### Scenario: Rates with or without a companion
- **WHEN** a family line, stacked area or stacked bar requests rates with or without a distinct `reset_family`
- **THEN** startup accepts it offline and retains the requested display and rate settings

#### Scenario: Invalid configuration
- **WHEN** `rate` is a quoted Boolean, number, null or metric entry field, or `reset_family` is null, blank, non-string, self-referential or set outside a family rate, delta or counter ratio chart
- **THEN** startup fails with an error identifying the file, graph and field

### Requirement: Named agent registry

Each named agent SHALL have a unique case-sensitive ID made of ASCII letters, digits, hyphens, underscores and dots excluding empty, dot and double dot. The frontend SHALL require a nonblank host, accept ports 1 through 65535 with 19260 as the omitted value, and apply a positive timeout defaulting to 5s. It SHALL accept optional string fields `description`, `environment`, `group` and `graphs`. The frontend SHALL reject malformed entries, invalid values and unknown fields at startup with the configuration file and offending setting identified. Configuration validation SHALL require no network access.

#### Scenario: Several endpoints
- **WHEN** the operator defines two named hosts and overrides port and timeout for only the second
- **THEN** the first uses port 19260 and a five-second timeout and the second uses its overrides
- **AND** either endpoint can be unavailable when the frontend starts

#### Scenario: Invalid settings
- **WHEN** an entry repeats an ID, has an unsafe path segment, omits its host, uses an invalid port or timeout, or supplies an unknown field
- **THEN** the frontend rejects the configuration before listening

#### Scenario: Agents upgraded separately
- **WHEN** a dashboard lists one host with no port and a second host with port 8080
- **THEN** it connects to the first host on 19260 and the second on 8080

### Requirement: Graph files per agent

The frontend SHALL use the common `--graphs` file for every agent without an override and the specified `graphs` file alone for an agent with an override. It SHALL resolve a relative override from the web configuration directory and preserve absolute paths. It SHALL validate each referenced file using the existing graph rules before serving. Graph names SHALL be unique within each file independently.

#### Scenario: Shared and custom files
- **WHEN** two agents inherit the same file and another selects a relative file containing a graph of the same name with different metrics
- **THEN** each dashboard uses only the definitions from its effective file even when the working directory differs from the configuration directory

#### Scenario: Broken override
- **WHEN** one agent references a missing or invalid graph file
- **THEN** startup fails with the file and affected agent or setting identified

### Requirement: Dashboard identity and logging settings

The dashboard SHALL accept an optional string ui.name and a strict log
mapping. Blank or absent names SHALL use the local hostname and the port
from ui.listen, with a hyphen for filenames and a colon for instance.
log.level SHALL accept error, info (default) or debug. A nonempty
YAMA_WEB_LOG_LEVEL SHALL override the configured level. Both values MUST be
valid. log.output SHALL accept stderr (default), file or both. log.format
SHALL accept text (default) or json. File and both SHALL require a nonblank
log.dir relative to the working directory or absolute. Unknown fields,
duplicate fields, nulls and incorrect types SHALL fail startup naming
the file and field. Collector statistics and SQL options MUST be rejected.

#### Scenario: Existing configuration

- **WHEN** the operator omits log and ui.name and sets no override
- **THEN** the dashboard runs with INFO text on stderr without creating files

#### Scenario: Independent debug override

- **WHEN** YAMA_WEB_LOG_LEVEL is debug and log.level is error
- **THEN** the dashboard enables debug without modifying the collector level

#### Scenario: Invalid dashboard setting

- **WHEN** log.stats, log.include_sql or log.slow_query_threshold_pct is supplied
- **THEN** startup fails with the dashboard config path and offending key

### Requirement: Dashboard log names and rotation settings

The dashboard SHALL default log.file_mask to
`yama-web-{ui.name}-{date}-{seq}.log`. A supplied mask SHALL be validated
even for stderr. Use {ui.name}, {date} and {seq} exactly once each in any
order. Apply the agent's portable filename, length, reserved name, suffix
and unambiguous sequence rules to the dashboard identity and mask.
log.rotation SHALL accept enabled (true), interval (24h), max_size
(100MB), retention (7d), max_total_size (1GB) and compress (true).
Require booleans, positive durations or integer seconds, optional whole
days for retention and positive whole decimal B, KB, MB or GB sizes.
Invalid or overflow values SHALL fail before opening output.

#### Scenario: Automatic identity

- **WHEN** ui.listen is :8089 on host lab with file output and no ui.name
- **THEN** the first filename on 2026-12-15 UTC is yama-web-lab-8089-2026-12-15-1.log

#### Scenario: Custom mask

- **WHEN** ui.name is ops and the mask is {date}_{ui.name}_{seq}.log
- **THEN** the first filename on 2026-12-15 UTC is 2026-12-15_ops_1.log

#### Scenario: Collector mask supplied

- **WHEN** the configured mask uses {agent.name} in place of {ui.name}
- **THEN** startup fails identifying log.file_mask and {ui.name}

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

### Requirement: Explicit OS graph source

A graph SHALL accept an optional `source: os` to select the host running
the agent. Omission SHALL retain existing PostgreSQL interpretation.
Validate references and compatible fields at startup without contacting
the agent. A single OS graph SHALL contain a named list with compatible
units from one group, a single dynamic line family, or a host information
table using the existing display labels. Preserve category, description
and applicable chart settings.

| Panel kind | Supported references |
| --- | --- |
| Host table | host.fqdn, host.ip_addresses, host.os, host.kernel, host.boot_time, host.cpu, host.memory |
| CPU percent | cpu.total, cpu.user, cpu.nice, cpu.system, cpu.iowait, cpu.irq, cpu.softirq, cpu.steal |
| Load | load.avg1, load.avg5, load.avg15, load.cpu_count |
| Memory percent | memory.utilization |
| Memory size | memory.total, memory.used, memory.available, memory.free, memory.cached, memory.buffers, memory.dirty, memory.writeback |
| Swap | swap.total, swap.used, swap.free for sizes, swap.in and swap.out for byte rates |
| Interface families | network.traffic, network.packets, network.errors_drops |
| Device families | io.latency, io.iops, io.traffic, io.utilization |

#### Scenario: Independent names
- **WHEN** two uniquely named panels refer to cpu.user and only one sets source to os
- **THEN** only that panel reads OS CPU time and the other still uses the configured SQL name

#### Scenario: Compatible graphs
- **WHEN** a file defines an OS host table, CPU lines including Total, named memory lines and line families
- **THEN** they load in file order while the agent is offline without SQL definitions for OS values

#### Scenario: Incompatible graph
- **WHEN** an OS graph uses unknown references, mixes units, mixes tables and charts, stacks a device family or CPU Total, converts a rate again or supplies a conflicting unit
- **THEN** the dashboard rejects the file identifying the graph and field
- **AND** an unknown, duplicate or null source also fails at startup

### Requirement: Counter delta configuration

A PostgreSQL chart MAY enable `delta` as a strict graph-level YAML Boolean, default false. A named metric or multi child then declares counter semantics. Dynamic counters MAY come from standalone or grouped metrics. Tables SHALL reject the field, OS charts SHALL reject enabled deltas, and enabling both `rate` and `delta` SHALL fail at startup with the offending file, graph and option. Validation SHALL work offline.

#### Scenario: Choose event counts
- **WHEN** a named column or family chart enables delta without a rate
- **THEN** the dashboard accepts it offline, including a distinct reset gauge on a family chart

#### Scenario: Incompatible settings
- **WHEN** a graph enables both transforms or quotes the delta flag
- **THEN** startup rejects the configuration

### Requirement: Member identity and aggregation options

The dashboard SHALL accept strict opt-in Boolean settings `identity_keys` for PostgreSQL families, `sum_members` for PostgreSQL family rates, deltas or ratios and `aggregate_only` for named PostgreSQL counter rates or deltas. It SHALL reject invalid combinations and types at startup without requiring an agent.

#### Scenario: Totals from counter observations
- **WHEN** a PostgreSQL family delta uses identity keys, reset_family and sum_members
- **THEN** the graph can load offline

#### Scenario: Incompatible input
- **WHEN** a named graph requests family reduction or a raw family requests sum_members
- **THEN** graph validation rejects the option

### Requirement: Sampled threshold validation

A sampled threshold SHALL use the same styling and validation as a literal. It SHALL be available on named and family PostgreSQL charts. Tables and OS graphs SHALL reject sampled thresholds. Startup SHALL validate the declaration offline.

#### Scenario: Gauge child
- **WHEN** a PostgreSQL family threshold names a nonempty gauge child with a label and solid style
- **THEN** the graph loads without an agent

#### Scenario: Invalid source
- **WHEN** a threshold metric is blank or numeric, or has a literal value too
- **THEN** the error identifies the affected graph and threshold

### Requirement: Typed derived graph settings

The dashboard SHALL support strict opt-in PostgreSQL graph declarations for counter percentages, signed gauge changes with a positive lookback, optional nonnegative age tolerance and optional time basis, byte conversion into fixed decimal MB or GB or automatic byte units, automatic duration conversion and presentation precision. A percentage SHALL declare matching nonempty input units and a second operand. Calculated display units SHALL agree with explicit labels. The loader SHALL reject unsupported shapes, invalid types, ambiguous transformations, incompatible units and out-of-range settings. Legacy graph defaults SHALL be preserved.

PostgreSQL numeric charts with one or more named series or a family SHALL accept `convert.from: bytes` and `convert.to` set to `auto_iec` or `auto_si` for levels, rates, deltas and signed gauge changes. The same charts and calculations SHALL accept `convert.to: auto_duration` with `convert.from` set to `nanoseconds`, `microseconds`, `milliseconds` or `seconds`. Automatic targets SHALL reject any explicit `unit`, ratios, unsupported inputs and chart shapes, and invalid precision. One source unit SHALL apply to every series. These targets SHALL work with the existing selection rules for lines, adjacent columns, stacked columns and stacked areas. Other typed settings without an automatic conversion SHALL retain their existing chart restrictions. Dashboard startup and template validation SHALL identify invalid settings offline.

#### Scenario: Incompatible units
- **WHEN** a ratio declares transactions for one input and bytes for its denominator
- **THEN** offline validation rejects the ratio

#### Scenario: Incompatible transformations
- **WHEN** a gauge change also requests a counter rate
- **THEN** startup fails with a graph-specific error

#### Scenario: Automatic presentation
- **WHEN** a byte gauge line uses `auto_iec` or a counter line family uses `auto_si` with a rate and a member total
- **THEN** both load without a fixed unit

#### Scenario: Ambiguous presentation
- **WHEN** an automatic line specifies a unit even if blank, an unsupported target, a different input unit or a ratio
- **THEN** the loader rejects the configuration with file, graph and field context

#### Scenario: Duration sources
- **WHEN** a line declares a millisecond counter with a rate and automatic duration conversion
- **THEN** the graph loads with an implicit time basis of one second
- **AND** using bytes as its input unit or supplying an explicit unit fails offline and at startup

#### Scenario: One unit across several series
- **WHEN** a list of named metrics uses automatic duration units on lines, columns or an area
- **THEN** it loads with the existing column grouping, color and ordering rules
- **AND** an explicit unit, a ratio or a nonnumeric panel is rejected

#### Scenario: Automatic bytes on a family stack
- **WHEN** a numeric PostgreSQL family chooses automatic bytes on a default area or stacked columns
- **THEN** the graph loads with the normal stack and selection rules
- **AND** fixed MB conversion or precision alone on that stack still fails validation

### Requirement: Family availability binding

A PostgreSQL family graph MAY declare a nonempty `status_metric` string naming a separate status history. The loader SHALL reject inappropriate graph shapes, empty, non-string or conflicting references at startup without an agent connection.

#### Scenario: Missing name
- **WHEN** a graph sets a blank status reference
- **THEN** the dashboard rejects the graph with the affected option

### Requirement: Coverage gauge on family graphs

A PostgreSQL family chart MAY reference an omission gauge via omitted_metric. The loader SHALL reject invalid shapes, empty strings and conflicts with other graph inputs.

#### Scenario: Ambiguous evidence
- **WHEN** one name is used for both a status and omission count
- **THEN** the graph is rejected offline

### Requirement: PostgreSQL family ranking declaration

A PostgreSQL family chart without sum_members MAY provide a rank mapping with required integer limit in 1 through 256, required by of max or mean and optional nonblank string contains. The loader SHALL reject unsupported chart kinds, nulls, incorrect types, unknown fields and duplicate options with safe graph and field context.

#### Scenario: Ranked member totals
- **WHEN** rank appears on a combined member total
- **THEN** the graph fails offline validation

#### Scenario: Invalid count
- **WHEN** the limit is zero, fractional, quoted or above 256
- **THEN** the graph fails before agent access

### Requirement: Single records reference

A records panel SHALL take a single PostgreSQL metric name and normal panel metadata. Reject lists, OS source and chart-specific options including explicit false and null values.

#### Scenario: Unsupported graph
- **WHEN** a records panel requests rates or more than one series
- **THEN** startup fails with safe field context

### Requirement: Cross-check PostgreSQL graph inputs offline

Template checking SHALL resolve all PostgreSQL graph inputs against enabled published names, including group outputs and multi children. Distinguish numeric, text, records and dynamic inputs. Require counters for rates, deltas and both ratio inputs, gauges for signed changes, numeric gauge references for sampled thresholds, and a gauge family for resets. Check that bound status and omission references match their family's declarations. Apply the dashboard's supported option, transformation, unit and format validation. Preserve separate OS graph validation and normal dashboard loading.

#### Scenario: Wrong type
- **WHEN** a family graph requests a counter rate for a dynamic gauge or a ratio references a text denominator
- **THEN** the check rejects the incompatible input

#### Scenario: No matching history declaration
- **WHEN** a chart names a disabled output or a group-only label
- **THEN** the check fails with graph and field context

#### Scenario: Incompatible units
- **WHEN** a declared ratio has incompatible units or a byte conversion specifies the wrong display unit
- **THEN** the check reports the failed unit contract

#### Scenario: Valid siblings
- **WHEN** a records panel, a scalar table and a rate chart use compatible outputs from one group
- **THEN** all three pass without any stored observations

### Requirement: Dashboard HTTPS settings

The frontend SHALL accept an optional top-level `https` mapping. Omission
SHALL preserve HTTP on `ui.listen`. Presence SHALL require `server_cert`
and `server_key` and allow `ca_cert`. All supplied paths MUST be nonblank
YAML strings. The frontend SHALL resolve relative paths from the directory
containing the system YAML and preserve absolute paths. It SHALL protect
all three files from log creation, rotation and maintenance.

#### Scenario: Load a private deployment from another directory
- **WHEN** the dashboard receives a relative chain path and CA path and an absolute key path with a custom config path
- **THEN** it uses the two files relative to the config and the key at its absolute path

#### Scenario: Reject ambiguous configuration
- **WHEN** the mapping is empty, incomplete, null or malformed, contains an unknown or duplicate field, or has an empty, null or non-string path
- **THEN** startup fails with a nonzero status naming the system file and offending setting before serving any requests

#### Scenario: Protect TLS inputs at startup
- **WHEN** the selected active dashboard log or a support file would collide with a TLS input
- **THEN** the dashboard refuses to start and leaves that input intact

#### Scenario: Keep TLS inputs out of archive maintenance
- **WHEN** a TLS input matches the name of an older closed archive or a compression target
- **THEN** maintenance skips that file without modifying it or interrupting service

### Requirement: Validate the server identity before serving

The frontend SHALL require a readable PEM server certificate followed by
any supplied intermediates, a matching unencrypted PEM private key and
a currently valid non-CA leaf whose extended key usage, if present,
permits server authentication. With `https.ca_cert` it SHALL verify the chain for
server use against the supplied PEM trust anchors. Without it the frontend
SHALL allow a matching pair without requiring local issuer trust.

#### Scenario: Serve an externally managed chain
- **WHEN** a valid pair is configured without a CA file
- **THEN** startup succeeds without installing any trust anchor on the server

#### Scenario: Use a private issuer
- **WHEN** a server chain includes an intermediate issued by the configured private CA
- **THEN** startup accepts the chain

#### Scenario: Protect the signing identity
- **WHEN** the configured pair belongs to a CA or a certificate restricted to client authentication
- **THEN** startup rejects it even if no CA verification file is provided

#### Scenario: Invalid TLS material
- **WHEN** an input is unreadable or malformed, the key does not match, the leaf is outside its validity period or the configured CA cannot verify it
- **THEN** the process exits nonzero before binding or reporting readiness with a safe diagnostic identifying the system file and relevant fields

### Requirement: Optional category declarations in graph files

The dashboard and template checker SHALL accept an optional top-level `categories` sequence in each graph file. Each entry SHALL be a nonblank string. Names SHALL be unique after trimming surrounding whitespace, preserving case and internal spaces. An absent or empty list SHALL retain graph-based grouping. Declarations SHALL be scoped to the selected graph file and SHALL add no graphs or metric references.

#### Scenario: Ordered names
- **WHEN** a graph file declares `categories: [" WAL ", I/O, wal]` and `graphs: []`
- **THEN** the names are WAL, I/O and wal in that order and the graph count is zero

#### Scenario: Shared and overridden configuration
- **WHEN** two agents share graph definitions and a third selects its own file
- **THEN** the first two receive the same declarations and the third receives only those from its own file

#### Scenario: Invalid declarations
- **WHEN** categories is null or another non-sequence, or contains a non-string, blank or duplicate name after trimming
- **THEN** loading fails before serving requests with the file and categories field identified
- **AND** an invalid list item is identified by position without printing its value

### Requirement: Dashboard export settings

The dashboard SHALL accept an optional strict `export` mapping in the
system YAML for all agents. `max_size` SHALL default to `1GB` of final HTML
and accept positive whole decimal sizes in B, KB, MB or GB. `timeout`
SHALL default to `30m` of preparation and accept a positive duration or
integer seconds. Reject invalid types, nulls, duplicates, unknown keys,
non-positive values and overflow at startup with the file and field.
The same byte setting SHALL separately bound the compressed provisional
inputs for any one chart before filtering. These temporary bytes SHALL
NOT reduce the remaining allowance for the finished attachment.

#### Scenario: Upgrade
- **WHEN** an existing configuration omits export settings
- **THEN** both defaults apply without changing agent timeouts

#### Scenario: Set capacity
- **WHEN** the operator sets `export.max_size: 750MB` and `export.timeout: 900`
- **THEN** every configured agent has a 750000000 byte attachment limit and a 15-minute preparation deadline

#### Scenario: Invalid export settings
- **WHEN** the operator supplies a zero, overflowing or malformed limit
- **THEN** startup fails with the configuration path and offending field
