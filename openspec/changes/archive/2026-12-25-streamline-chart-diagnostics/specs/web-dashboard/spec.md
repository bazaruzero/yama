## MODIFIED Requirements

### Requirement: Dashboard page from graphs config
The system SHALL serve an HTML dashboard for each configured agent at `/agents/{id}/` on the configured listen address, with one titled panel per configured graph in the ungrouped grid or its category, in file order within each grid. A table SHALL display one ordered scalar snapshot with optional on-demand history. In chart format a named metric graph SHALL render one line per referenced series by default and one stack in configuration order for an explicit area. With columns selected, a named multi group SHALL render stacked columns, and other named series SHALL render side-by-side columns on a common zero baseline. Chart series SHALL share a common absolute Y axis. A chart panel SHALL use the configured series order, identify each named series in its legend with its available current value and per-series range statistics regardless of the number of visible series, and render only one panel for any size of series list. A dynamic family graph SHALL render stacked areas by default and stacked columns when selected. The configured display SHALL apply to first display, focused chart tab, refreshed panels, and browser-local redraws.

Each panel with a nonblank configured `description` SHALL show an information button immediately after the title on the dashboard and in the standalone chart view. The description SHALL start hidden. Charts SHALL use this same button for configured diagnostics, aggregate limitations or ranking details, including with a blank description. Only charts without any of these details and with an omitted, empty or whitespace-only description SHALL leave the header without this button. Tables SHALL use the same button and interactions for snapshot details, including when the description is blank. The popover SHALL show the configured text and its line breaks as plain text, retain the plot position, and keep the text readable in narrow views.

Hover or keyboard focus SHALL preview the description. A user SHALL be able to move the pointer onto the preview without dismissing it. Click, tap, or keyboard activation SHALL keep the description open. Repeated activation, Escape, or an outside click or tap SHALL dismiss it until a fresh interaction. Escape SHALL preserve focus on the trigger or return it there from the description. Opening another graph's description SHALL close the previous one. The button SHALL have an accessible name identifying the graph and expose its expanded state and association with the description.

Showing or hiding the description SHALL preserve the applied chart state, URL and plotted data. A panel body refresh SHALL preserve the header and its open description. The configured text SHALL be available when chart data or the agent is unavailable.
When the trigger leaves the viewport, a pinned description SHALL become hidden and resume when the trigger returns, provided it has not been dismissed. If focus was in the description when it becomes hidden, focus SHALL return to the trigger without scrolling the page.

Each named chart series SHALL use its configured `color_hex` within its graph when supplied. Otherwise it SHALL use the fixed repeating palette at its position in the full configured list, including positions occupied by hidden, overridden, or empty series. Its line and translucent gradient, area, column, legend marker, and tooltip marker SHALL use the same base color. Different graphs MAY use different overrides for the same series. The effective color SHALL persist through refresh, visibility changes, zoom, and history navigation. Dynamic category colors SHALL use automatic contrasting assignment unless a family area inherits group shades.

The dashboard SHALL use a graphite header with a compact YAMA mark, neutral controls, white panels, flat warm gray category rows and fine dividers. The grid SHALL contain at most two panels per row and one on narrow screens. The frontend SHALL serve all assets itself and start even when the agent is unreachable.

#### Scenario: Dashboard renders all configured panels
- **WHEN** the graphs config defines three grouped graphs and the browser opens that agent’s dashboard
- **THEN** the page shows collapsed categories and opening them exposes all three panels, each with its configured title and a description control if it has description text

#### Scenario: Preview and keep a graph description open
- **WHEN** the operator hovers over the circled i next to the graph title and moves the pointer onto the description
- **THEN** the text stays visible until the operator moves away or dismisses it
- **AND** activating the button first keeps the description available after moving the pointer away

#### Scenario: Keyboard and touch controls
- **WHEN** the operator focuses the button with the keyboard or taps it
- **THEN** keyboard focus previews the text and Enter or Space keeps it open, while the first tap directly keeps it open
- **AND** a repeat activation, Escape, or an outside tap or click dismisses it without reopening from the same pointer or focus position

#### Scenario: Descriptions belong to individual panels
- **WHEN** two charts provide different descriptions and a third chart without other details omits the field or supplies it blank
- **THEN** opening either description displays only that graph's text and the third graph has no button or reserved description row

#### Scenario: Description in a narrow standalone view
- **WHEN** a standalone chart has a long multiline description with characters such as `<` and `&`
- **THEN** its popup wraps and scrolls as needed and displays those characters and line breaks as configured
- **AND** the open description survives a body refresh and using it preserves the applied URL and chart data

#### Scenario: Description while the agent is unreachable
- **WHEN** the frontend renders a panel with a description and cannot reach the agent
- **THEN** the operator can open the configured description from the panel header

#### Scenario: Scrolling away from a pinned description
- **WHEN** the operator pins a graph description and scrolls until its button is outside the viewport
- **THEN** the popover becomes hidden until the graph's button returns to view or the operator dismisses the description

#### Scenario: Multi-series graph renders one panel
- **WHEN** a graph references three series without overrides and data exists for all of them
- **THEN** the dashboard renders one panel containing three differently colored lines with the name, current value, minimum, maximum and mean for each series

#### Scenario: Partial no-data series in a multi-series panel
- **WHEN** a graph references two series and only one has data points in the display window
- **THEN** the panel renders the line for the series with data, the per-series legend names both series, and other panels are unaffected

#### Scenario: Named readings in a column panel
- **WHEN** a column panel outside a named multi group contains two named readings at the same timestamp
- **THEN** it draws two adjacent columns at that timestamp, each extending from zero to its own value
- **AND** a timestamp containing just one of the series shows only that observed value

#### Scenario: Colors follow their named entries
- **WHEN** commits are configured as green and rollbacks as red and their list entries are reordered
- **THEN** the commits and rollbacks elements and markers retain their configured colors

#### Scenario: Uncolored series keeps its palette position
- **WHEN** the first of two configured series has a custom color and the second has no override
- **THEN** the second uses the second palette color even when the first is hidden or has no data

#### Scenario: Colors persist in chart views
- **WHEN** a viewer zooms locally, zooms using fetched data, refreshes, restores chart history, or opens the focused chart tab
- **THEN** each visible series uses the same color for its plot geometry and markers

#### Scenario: Assets served locally
- **WHEN** the dashboard page is loaded in a browser
- **THEN** all styles and scripts are fetched from the frontend's own origin and no external host is contacted

#### Scenario: Frontend starts with agent down
- **WHEN** the frontend is started while the agent is unreachable
- **THEN** the frontend starts, serves the dashboard page, and shows the backend-unreachable state instead of failing to start

#### Scenario: Listen port already in use
- **WHEN** the configured listen address is already bound by another process at startup
- **THEN** the frontend exits with a non-zero status and an error naming the address

### Requirement: Compatible member totals

A `sum_members` graph SHALL sum only valid changes or rates for the same adjacent snapshot times before display reduction. It SHALL expose partial coverage when members enter, leave or lose continuity. An interval without valid pairs SHALL leave a gap. A measured zero SHALL remain inspectable. Inspection SHALL preserve partial coverage through dense reduction and range changes. Covered local zoom, fresh requests, refresh, Reset and standalone views SHALL agree for the same selection. Graphs marked `aggregate_only` SHALL explain in title details that stored totals can hide membership changes and individual resets. This static caveat SHALL NOT imply a detected incident.

#### Scenario: Reset with a valid peer
- **WHEN** a reported reset affects A while B contributes two events
- **THEN** the total shows two with partial coverage

#### Scenario: Missing members and zero
- **WHEN** a member disappears while a valid peer reports zero change
- **THEN** the total is a partial zero
- **AND** if the peer were absent too the total would be unknown

### Requirement: Timestamped family availability

A bound family panel SHALL read verified status through the selected cutoff under bounded admission and deadlines. It SHALL provide the last confirmed reason and timestamp in title details on dashboard and standalone including empty ranges. Present the date and time to seconds with the browser UTC offset. The timestamp dates the report. When disabled checksums are confirmed and there are no measurements, show that reason in the empty plot. Retain valid historical readings and filter recovery. Successful empty, zero, absent member, partial privileges, disabled checksums, unsupported version, excluded role, missing required PostgreSQL extension and failed poll SHALL be distinguishable when known. Never infer a cause from missing history or show arbitrary status text. Failed optional reads SHALL preserve verified observations. A source conflict SHALL invalidate the view. Zoom, Reset and refresh SHALL use the correct cutoff.

#### Scenario: Partial size reporting
- **WHEN** a successful size result contains a readable subset and partial_privileges
- **THEN** the readings remain visible with a dated partial-coverage explanation

#### Scenario: Earlier range
- **WHEN** a failed poll follows an earlier empty result
- **THEN** a range ending before the failure does not report the later failure

#### Scenario: Unconfirmed reason
- **WHEN** the status is absent, unknown or unreadable
- **THEN** the chart leaves the cause unknown and keeps valid observations

### Requirement: Selected range omission notice

A graph bound to an omission gauge SHALL report in title details the maximum confirmed number excluded per snapshot over its visible range, including the opening state. A positive peak SHALL raise at least a warning. A recorded zero with missing opening evidence SHALL remain informational and identify the incomplete interval in details. Distinguish known zero, missing opening evidence, absent or invalid evidence and access limitations. Share the sampled gauge and panel budgets. Keep the count out of plots, ranks and sums. A source conflict SHALL invalidate the panel. A failed optional read SHALL leave measurements visible with unknown coverage. Use the same verified range semantics on both views, zoom, Reset and refresh.

#### Scenario: Later recovery
- **WHEN** an opening omission of one changes to zero inside the range
- **THEN** the maximum remains one
- **AND** zooming wholly into the later period reports zero

#### Scenario: Incomplete evidence
- **WHEN** the first known gauge appears after the range starts
- **THEN** the panel identifies the missing opening evidence and avoids claiming full coverage

### Requirement: One ranked set over the verified window

A ranked family graph SHALL select up to its limit, ordered by descending maximum or arithmetic mean over each identity's valid calculated readings in the inclusive range, with ties broken by ascending canonical UTF-8 key. Match any contains literal case-sensitively on the latest nonempty raw label or key fallback. Use the original calculated series before reduction, smoothing, rounding or stacking. Zeros SHALL count. Unknown values, missing pairs and thresholds SHALL NOT count. Expose the ranking rule in title details and the ranked order in the legend. Preserve source, color, gaps, per-member history and original plot ordering. Visibility and inspection SHALL NOT promote replacements.

#### Scenario: New contender
- **WHEN** a different identity wins in a narrower range
- **THEN** its graph follows only its own available observations and gaps
- **AND** the former winner supplies no baseline

#### Scenario: Equal scores
- **WHEN** two renamed series with equal maxima match a filter
- **THEN** the canonical keys determine the order regardless of row order and labels

#### Scenario: Hidden winner
- **WHEN** an operator hides the first result
- **THEN** the original winners retain their rank until the data or range changes

## ADDED Requirements

### Requirement: Compact chart diagnostics

Dashboard and standalone charts SHALL keep descriptions, availability, omission counts, aggregate limitations and ranking rules in one accessible title popover. These details SHALL occupy no rows between header, plot and legend. Use the description interactions even without a configured description. Distinguish neutral information, warnings and failed polls by shape and accessible name as well as color, without moving the plot or legend. A failed poll SHALL take precedence over warnings and all applicable details SHALL remain readable.

Warn on positive omissions, insufficient or partial privileges, missing extensions, unavailable measurements and unknown or unreadable status or coverage. Keep normal measurements, successful empty results, disabled checksums, excluded roles and unsupported versions informational. Never raise an incident solely for a missing opening count with a recorded zero. Keep pinned details current for the accepted range and source on refresh, zoom, Reset and navigation. Discard obsolete observations with the panel data. Preserve static context and the existing network and logging behavior.

#### Scenario: Healthy dashboard
- **WHEN** a family reports available measurements and a first known zero after the range began
- **THEN** its neutral title control exposes the dated state, zero and unknown opening count without a status row or warning

#### Scenario: Waiting for a new selection
- **WHEN** a panel is waiting for its first result or a newly selected range
- **THEN** the title stays neutral until a result or failure establishes a reason for attention
- **AND** the new range does not carry a report from the previous selection

#### Scenario: Concurrent failure and omission
- **WHEN** a failed poll follows valid measurements in a range with seven omitted objects
- **THEN** the header signals an error and the same control exposes both the report and the peak
- **AND** the verified measurements remain visible

#### Scenario: Recovery and change of range
- **WHEN** open details are refreshed with a healthy state and a verified zero peak
- **THEN** the button returns to neutral and the popup reflects the new evidence without a stale warning

#### Scenario: Missing configuration text
- **WHEN** a chart has an aggregate caveat or ranking rule and no description
- **THEN** its details are accessible by pointer, touch and keyboard even when the agent is unavailable
