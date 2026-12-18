## Purpose

Show scalar state and allow a DBA to inspect the historical window without modifying it.

## MODIFIED Requirements

### Requirement: Dashboard page from graphs config
The system SHALL serve an HTML dashboard for each configured agent at `/agents/{id}/` on the configured listen address, with one titled panel per configured graph in the ungrouped grid or its category, in file order within each grid. A table SHALL display one ordered scalar snapshot with optional on-demand history. In chart format a named metric graph SHALL render one line per referenced series by default. With columns selected, a named multi group SHALL render stacked columns, and other named series SHALL render side-by-side columns on a common zero baseline. Chart series SHALL share a common absolute Y axis. A chart panel SHALL use the configured series order, identify each named series in its legend with its available current value and per-series range statistics regardless of the number of visible series, and render only one panel for any size of series list. A dynamic family graph SHALL render stacked areas by default and stacked columns when selected. The configured display SHALL apply to first display, focused chart tab, refreshed panels, and browser-local redraws.

Each panel with a nonblank configured `description` SHALL show a circled **i** button immediately after the title on the dashboard and in the standalone chart view. The description SHALL start hidden. Omitted, empty, and whitespace-only descriptions SHALL use the same compact header without the button. The popover SHALL show the configured text and its line breaks as plain text, retain the plot position, and keep the text readable in narrow views.

Hover or keyboard focus SHALL preview the description. A user SHALL be able to move the pointer onto the preview without dismissing it. Click, tap, or keyboard activation SHALL keep the description open. Repeated activation, Escape, or an outside click or tap SHALL dismiss it until a fresh interaction. Escape SHALL preserve focus on the trigger or return it there from the description. Opening another graph's description SHALL close the previous one. The button SHALL have an accessible name identifying the graph and expose its expanded state and association with the description.

Showing or hiding the description SHALL preserve the applied chart state, URL and plotted data. A panel body refresh SHALL preserve the header and its open description. The configured text SHALL be available when chart data or the agent is unavailable.
When the trigger leaves the viewport, a pinned description SHALL become hidden and resume when the trigger returns, provided it has not been dismissed. If focus was in the description when it becomes hidden, focus SHALL return to the trigger without scrolling the page.

Each named chart series SHALL use its configured `color_hex` within its graph when supplied. Otherwise it SHALL use the fixed repeating palette at its position in the full configured list, including positions occupied by hidden, overridden, or empty series. Its line and translucent gradient, column, legend marker, and tooltip marker SHALL use the same base color. Different graphs MAY use different overrides for the same series. The effective color SHALL persist through refresh, visibility changes, zoom, and history navigation. Dynamic category colors SHALL continue to follow the existing automatic assignment.

The dashboard SHALL retain the light warm theme, at most two panels per row, and one panel per row on narrow screens. The frontend SHALL serve all assets itself and start even when the agent is unreachable.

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
- **WHEN** two graphs provide different descriptions and a third omits the field or supplies it blank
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

### Requirement: Independent graph categories

The dashboard SHALL render each populated category once as a full-width rounded disclosure with a left chevron, plain text name, visible keyboard focus and no graph count. The open row SHALL use a downward chevron, warm background and left accent. The closed row SHALL use a rightward chevron. The entire row SHALL toggle its own charts with pointer, touch, Enter or Space and expose its state to assistive technology. Collapsed controls SHALL be outside the tab order. Default SHALL appear first among categories when populated. Other groups SHALL follow first occurrence in configuration order. Each SHALL retain the responsive two-column grid with one column on narrow screens.

Panels configured with `category: false` SHALL appear once in file order in a responsive grid above Default and all other categories, without a category name, disclosure or extra heading. This grid SHALL share the dashboard layout for charts and full-width tables. It SHALL be absent when empty. Category toggles and **Show All** or **Hide All** SHALL leave these panels visible. With no populated categories the dashboard SHALL omit the bulk control.

The dashboard SHALL start every document with all categories collapsed. Expansion SHALL leave the URL and history unchanged. With at least one category there SHALL be exactly one bulk button to the right of **Dashboard range** in the first row, above **Refresh** in the second row. It SHALL read **Show All** when any category is closed, and **Hide All** when every category is open. The standalone view SHALL have **Refresh** without category controls.

#### Scenario: Nonadjacent categories
- **WHEN** file entries in order are A in Sessions, B in Waits, C without a category and D in Sessions
- **THEN** Default, Sessions and Waits appear in that order, all closed
- **AND** opening Sessions shows A followed by D

#### Scenario: All assigned or no graphs
- **WHEN** all graphs belong to named categories other than Default
- **THEN** Default is absent
- **AND** when no graphs are configured there are neither category rows nor a bulk control

#### Scenario: Legacy file
- **WHEN** all graphs in a nonempty file omit category
- **THEN** only Default appears and it starts collapsed

#### Scenario: Bulk control and manual operation
- **WHEN** the viewer opens several groups independently and uses Show All
- **THEN** all remaining groups open and the button changes to Hide All
- **AND** closing one manually leaves the others open and restores Show All
- **AND** reopening it manually restores Hide All, which closes every group

#### Scenario: Keyboard and reload
- **WHEN** the viewer opens a row with Enter and closes it with Space
- **THEN** its state and chevron follow the actions and the next Tab skips the hidden chart controls
- **AND** a fresh page load restores the URL selections with all categories closed

#### Scenario: Mixed placement
- **WHEN** the file lists a Sessions chart, a table with `category: false`, a chart without a category field and a family chart with `category: false`
- **THEN** the table and family chart appear above the closed Default and Sessions sections in that order
- **AND** after Show All and Hide All the two ungrouped panels remain visible with their selections intact

#### Scenario: Only ungrouped panels
- **WHEN** every panel specifies `category: false`
- **THEN** the dashboard displays all panels without a section row or bulk control

### Requirement: On-demand category history

The dashboard SHALL load ungrouped panels on initialization after source verification, even with polling Off. For grouped panels it SHALL request data only for open categories. A table SHALL request only its snapshot until the user opens a row. Opening a category for the first time SHALL immediately load its panels with its effective selection, including when polling is Off. The dashboard SHALL keep the loaded result and panel preferences for this document across collapse. Reopening with an unchanged selection and verified source SHALL reuse that result until manual or automatic refresh. A changed effective range SHALL obtain matching data when next displayed. An incomplete load SHALL remain eligible for retry. Late results SHALL NOT replace a newer selection or repopulate an invalidated source.

#### Scenario: Entry, expansion and refresh
- **WHEN** the dashboard opens and automatic or manual refresh runs with all groups closed and no ungrouped panels
- **THEN** no named readings or dynamic snapshots are requested and the existing source and status checks still work
- **AND** expanding a group with a named series and a family fetches those histories only
- **AND** Show All makes all graphs available without duplicating requests for already loaded matching data

#### Scenario: Cached investigation
- **WHEN** the operator hides an already loaded group, refreshes another and reopens the original group
- **THEN** the original result, timestamp, range, selected series, legend and display preferences remain available without a new history request
- **AND** the next manual or scheduled refresh includes the reopened group

#### Scenario: Changed selection while hidden
- **WHEN** the dashboard range changes while a group with inheriting and overridden panels is closed
- **THEN** no history is requested for that group until expanded
- **AND** expansion loads the new inherited window and preserves a still-valid independent override

#### Scenario: Interrupted load and source replacement
- **WHEN** a category closes during a request and later reopens
- **THEN** a missing result can load again and an obsolete response cannot overwrite a newer view
- **AND** a verified source switch invalidates cached results even for closed categories

#### Scenario: Visible panels load independently
- **WHEN** a dashboard with a verified source opens with polling Off, two ungrouped panels and a closed section
- **THEN** both visible panels load once with their effective bounds and the section requests no data
- **AND** opening and closing the section does not reload the ungrouped panels
- **AND** range changes and manual refresh still update eligible visible panels

### Requirement: Server-side metric retrieval from the agent
The dashboard SHALL query the read-only agent server-side with the effective panel bounds and verified source ID. A named-series panel SHALL fetch once per required series. A dynamic panel SHALL request its full family window once and fetch smaller windows only following a verified dynamic history size refusal. The web frontend SHALL calculate display intervals from verified original readings. The dashboard SHALL discover and verify its source without reading any metric history while serving the initial dashboard HTML. After successful source verification the browser SHALL request the ungrouped panels from the frontend on initialization. All subsequent reads SHALL use the verified source of that document. A standalone chart SHALL request its own history on entry. The frontend SHALL verify source ownership of successful responses before using the points. Browser requests SHALL stay on the dashboard origin.

#### Scenario: Browser-origin-only data flow
- **WHEN** the viewer selects a range
- **THEN** the frontend retrieves source-bound data and serves the chart from the dashboard origin

#### Scenario: Agent queried with the default fifteen-minute range
- **WHEN** an inheriting category panel first opens without a valid time range selection and source discovery succeeds
- **THEN** the frontend queries open inheriting panels for the last fifteen minutes with the verified source ID
- **AND** a subsequent refresh advances both rolling bounds while keeping the same duration

#### Scenario: Agent queried with the one-hour range
- **WHEN** a category opens with `range=1h` and source discovery succeeds
- **THEN** the frontend queries open inheriting panels for the last hour with the verified source ID

#### Scenario: Fixed period
- **WHEN** a panel with fixed bounds polls twice with the same current source
- **THEN** both requests use the same inclusive timestamps and source

#### Scenario: Agent cannot establish provenance
- **WHEN** the agent lacks discovery support, returns an invalid descriptor, or cannot prove the expected source for a data response
- **THEN** the affected view shows unavailable data and displays no unverified readings

### Requirement: Automatic refresh without reload
The dashboard SHALL refresh ungrouped panels, panels in expanded categories and the independent source and connectivity status using the URL-selected cadence or configured default without reloading the page during ordinary refresh for an established source. Source establishment and source transitions SHALL follow the source-aware view requirements. The dashboard SHALL offer Off, 5s, 10s, 30s, 1m, 5m and custom whole minute or hour intervals from one minute to 24 hours. An absent or invalid URL cadence SHALL use the configured interval, which defaults to five seconds when omitted. Cadence changes SHALL replace URL history. Choosing **Custom period** SHALL set **Auto-refresh** to **Off** and pause panel and banner polling before Apply.

#### Scenario: Default cadence
- **WHEN** the viewer opens the dashboard without a valid URL cadence and `refresh.interval` is omitted
- **THEN** **Auto-refresh** shows **5s** and the dashboard polls at that cadence

#### Scenario: Configured cadence
- **WHEN** the config specifies a ten-second interval and the URL cadence is absent or invalid
- **THEN** **Auto-refresh** shows **10s** and the dashboard polls at that cadence

#### Scenario: New point appears automatically
- **WHEN** automatic refresh is enabled and the established source has a new point
- **THEN** it appears within roughly one selected interval without reloading the page

#### Scenario: Pause and manual refresh
- **WHEN** Off is selected
- **THEN** all recurring panel, banner, and source polling stop and **Refresh** triggers manual revalidation of the source and currently displayed panels, or of the single chart on a standalone page

#### Scenario: Fixed period
- **WHEN** a fixed period refreshes
- **THEN** the original bounds are reused

#### Scenario: Choosing Custom period pauses polling
- **WHEN** the operator chooses **Custom period** with polling enabled
- **THEN** **Auto-refresh** switches to **Off** and the current history entry records `refresh=off` while retaining the other URL parameters
- **AND** opening issues no request, and scheduled panel and banner polling stop
- **AND** applying the period or selecting a standard preset keeps Off in effect unless the operator explicitly selects a cadence

#### Scenario: Loading a shared fixed link retains its cadence
- **WHEN** a viewer loads a fixed period URL with an explicit refresh cadence and a verified source
- **THEN** the calendar opens and the dashboard refreshes at the URL-selected cadence

### Requirement: Deployment context in chart headers
The dashboard and standalone chart SHALL show a compact deployment panel. **Metrics source** SHALL show the verified PostgreSQL host, port, and database behind the readings. **Web UI** SHALL show the frontend process hostname and bound TCP port. **Agent** SHALL show the configured API host, port and agent ID. When the panel displays the fields side by side, the source and service sections SHALL have equal width. At desktop widths with sufficient space, the panel SHALL fill the space between the logo and the controls, and its divider SHALL bisect the panel. When the controls require additional room, the panel MAY occupy a full row below them. A full-width panel above two columns of charts SHALL keep its divider aligned with the center of their gap. On narrow pages the fields SHALL stack in that order. Labels and full values SHALL be readable and selectable without hover. Standalone desktop charts SHALL retain their viewport fit.

On both pages, **Last updated** SHALL appear directly below the database address inside **Metrics source**. It SHALL retain its existing meaning and placeholder states. It SHALL remain readable and selectable as the source changes or the view narrows. The timestamp SHALL NOT occupy a separate row between the header and the data.

#### Scenario: Three distinct hosts
- **WHEN** the frontend, agent, and PostgreSQL run on separate hosts
- **THEN** both the dashboard and standalone chart show the same three labeled endpoints, with the Metrics source icon and emphasized address on the left and Web UI above Agent in aligned rows on the right at widths that allow side-by-side sections

#### Scenario: Two columns of dashboard charts
- **WHEN** the dashboard displays two columns of chart cards, including after a resize
- **THEN** the panel stays continuous and its divider remains centered in the panel
- **AND** when the panel spans the full dashboard width its divider aligns with the chart gutter

#### Scenario: One column with a side-by-side header
- **WHEN** a standalone chart or a one-column dashboard displays the header sections side by side
- **THEN** the divider bisects the panel

#### Scenario: Web UI behind a reverse proxy
- **WHEN** users reach the Web UI through a proxy on port `443` while `yama-web` listens on port `9081`
- **THEN** Web UI shows the frontend process hostname with port `9081`

#### Scenario: Automatically assigned Web UI port
- **WHEN** `yama-web` starts with `ui.listen` set to `:0`
- **THEN** Web UI shows the port assigned by the operating system

#### Scenario: Agent unavailable before source discovery
- **WHEN** the frontend starts but the agent cannot supply a verified source
- **THEN** Web UI and Agent remain visible, Metrics source reads `Unavailable`, and no unscoped history appears

#### Scenario: Long and literal addresses
- **WHEN** a narrow page displays a long hostname, an IPv6 endpoint, or a database name containing punctuation
- **THEN** the panel stacks source, Web UI, and Agent in that order and each value wraps as needed, remains copyable in full, and fits without horizontal page overflow

#### Scenario: Standalone desktop chart
- **WHEN** an operator opens a chart on its own at a supported desktop viewport size
- **THEN** the deployment panel, chart, and complete legend fit in the viewport

#### Scenario: Desktop header with the usual controls
- **WHEN** the agent dashboard or a standalone chart opens at 1280 or 1920 CSS pixels with ordinary endpoints and the standard refresh choices
- **THEN** one deployment panel fits beside the logo and the controls without overlaps
- **AND** the logo, panel and controls share a row with no extra deployment row
- **AND** the timestamp fits within the standard header height and aligns with the left edge of the database address
- **AND** in the absence of a banner the first visible category or panel starts 12 CSS pixels below the header at default font size

#### Scenario: A change in displayed panels
- **WHEN** a dashboard has only grouped panels and the operator expands a category, receives data and closes all categories again
- **THEN** the same line under the address goes from a dash to the displayed panels' last update time and back to a dash
- **AND** a standalone chart awaiting its first successful update shows its initial placeholder in the same location

#### Scenario: A change in source availability
- **WHEN** the source becomes unavailable or its address changes
- **THEN** the timestamp line remains under the source, independent of the endpoint text
- **AND** any status banner remains visible between the header and the data

#### Scenario: Expanded control groups
- **WHEN** the operator edits the refresh interval, triggers a validation error or opens a custom period
- **THEN** the information and controls remain readable without clipping or horizontal page scrolling
- **AND** the period editor uses a separate row below the logo, controls and deployment details

#### Scenario: Resizing a narrow view
- **WHEN** a narrow view with the deployment panel below the logo and controls grows to a desktop width that can fit them together
- **THEN** the same source and agent appear between the logo and controls without reloading or losing the selected range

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

- **WHEN** Refresh requests connectivity and the displayed panels or standalone chart, even with polling off
- **THEN** the arrows remain until the last associated request ends, including any queued by the action
- **AND** with all categories closed and no ungrouped panels the indicator follows the connectivity check alone

#### Scenario: Apply a period

- **WHEN** a valid Custom period loads data for visible charts inheriting the dashboard range
- **THEN** Apply shows the arrows until those loads end and Refresh stays unchanged
- **AND** a rejected period, a period with no eligible charts or editing the auto-refresh interval starts no indicator

#### Scenario: Concurrent or interrupted actions

- **WHEN** another action starts before a manual request finishes or a panel is closed during a load
- **THEN** an earlier completion cannot clear newer work and canceled work cannot leave arrows on the button
- **AND** unrelated requests do not prevent a completed action from showing its label

## ADDED Requirements

### Requirement: Full-width scalar tables

A table SHALL start a new row spanning the available columns in order and size itself to the rendered rows, including wrapped content. Normally cap dashboard panels at the height of one responsive chart with its legend closed and standalone panels at the available viewport. Leave room for the column headings and a readable row even when the controls wrap in a small window. Scroll excess rows under fixed headings and preserve the scroll position through refresh. Tables SHALL retain normal panel navigation, descriptions, loading rules for their placement, separate tabs, shared and individual ranges, refresh controls, status and source ownership. They SHALL omit chart-only controls, plots, gestures, statistics and legends. Adjacent charts SHALL continue to align within each actual row.

The table SHALL allocate 27% of its width to Metric, 50% to Value and 23% to Last Updated in both the dashboard and standalone views. Rows SHALL follow configuration order. Show the display name where set and otherwise the full name. The configured identifier SHALL remain discoverable in a hint for labeled rows. Values SHALL use black text, including in history. Render strings as inert text and make shortened values available in full. Distinguish empty strings, zero, absent data and failures. Use local times consistent with the dashboard and distinguish the selected cutoff, observation time and successful refresh.

The empty plot grid and time axis for loading, errors and missing data SHALL apply only to charts. A table SHALL show a status message while awaiting its first result or if the whole panel fails. Each row SHALL show a dash for a confirmed missing reading or `Unavailable` for a failed read.

#### Scenario: Compare table to adjacent charts
- **WHEN** a table is placed before, between or after ordinary panels and the viewport changes
- **THEN** it occupies a whole row, charts retain their order and opening a chart legend does not grow the table
- **AND** long entries remain inspectable and additional rows scroll within the panel

#### Scenario: A short table
- **WHEN** the dashboard or standalone view shows a table whose rows fit within the available height
- **THEN** the panel ends after the last visible row with normal bottom padding and no unused scroll area
- **AND** if an entry wraps or expands the panel follows its height up to the limit

#### Scenario: Read a server version
- **WHEN** the available table width changes or the table opens in a separate tab
- **THEN** Metric, Value and Last Updated keep their 27%, 50% and 23% shares
- **AND** a single-line version string that fits the Value cell is fully visible without interaction

#### Scenario: Historical snapshot
- **WHEN** a displayed panel requests text, gauges, counters and named multi children
- **THEN** the server uses one source and end instant and one latest-through-end request per metric, including when the last reading predates the start
- **AND** the row shows that stored timestamp, with no later sample or inferred value substituted

#### Scenario: No data or row failure
- **WHEN** one source-confirmed reading does not yet exist and another read fails
- **THEN** the former shows missing data, the latter indicates unavailability and successful rows stay visible
- **AND** an incomplete update cannot advance the last successful refresh

### Requirement: Frozen history drawer

Activating a metric by mouse, touch or keyboard SHALL open a dismissible right-hand drawer showing its label, selected bounds, At start and At end with their stored timestamps. Only opening or navigating history SHALL request corresponding history pages. The browser SHALL use the dashboard origin and the server SHALL restrict the request to the configured table, metric, current agent and verified source. The drawer SHALL use the exact bounds shown at opening, independent of later rolling refreshes. It SHALL show all recorded readings after the start through the end in descending order, including repetitions, in scrollable pages of 25 with Newer and Older controls and no total count. Include a reading at the start once as opening state. Preserve exact timestamps across pages. Closing by button, Escape or outside click SHALL restore access to the originating table and discard pending history. A source switch SHALL invalidate the drawer and prevent delayed responses from populating another view.

#### Scenario: A temporary promotion
- **WHEN** a replica is promoted and becomes a replica again within the selection
- **THEN** both endpoint states show Replica and the drawer includes both recorded transitions

#### Scenario: Page through rolling data
- **WHEN** the DBA requests an older page and the dashboard refreshes
- **THEN** the table can advance while the open drawer retains its bounds and page
- **AND** Newer retraces the earlier pages and reopening selects the refreshed bounds

#### Scenario: Incomplete history
- **WHEN** the source returns no records, fails, exceeds limits or lacks the history endpoint
- **THEN** the drawer distinguishes empty results from unavailability without unbounded fallback or replacing verified table readings

#### Scenario: A late response
- **WHEN** a drawer closes, another metric opens or a verified source conflict occurs during a request
- **THEN** the obsolete response cannot display its data

### Requirement: Table request diagnostics

The dashboard SHALL report latest and history operations through its existing agent incident, repeat, recovery and redaction rules. Only safe configured identifiers may appear. Values, aliases, cursors, URLs and raw errors SHALL remain private.

#### Scenario: Missing or failed rows
- **WHEN** the source confirms missing data, a read fails repeatedly, or an operation later succeeds
- **THEN** expected absence creates no failure, repeats are limited to once a minute and a later complete success recovers only the relevant incident
