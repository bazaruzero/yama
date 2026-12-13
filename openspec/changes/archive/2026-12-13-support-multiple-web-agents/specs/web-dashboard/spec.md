## Purpose

Let an operator choose and investigate one configured agent at a time from a shared frontend.

## MODIFIED Requirements

### Requirement: Dashboard page from graphs config
The system SHALL serve an HTML dashboard for each configured agent at `/agents/{id}/` on the configured listen address, with one titled panel per configured graph inside its category, in file order within that category. A named metric graph SHALL render one line per referenced series by default. With columns selected, a named multi group SHALL render stacked columns, and other named series SHALL render side-by-side columns on a common zero baseline. Series SHALL share a common absolute Y axis. The panel SHALL use the configured series order, identify each named series in its legend with its available current value and per-series range statistics regardless of the number of visible series, and render only one panel for any size of series list. A dynamic family graph SHALL render stacked areas by default and stacked columns when selected. The configured display SHALL apply to first expansion, focused chart tab, refreshed panels, and browser-local redraws.

Each panel with a nonblank configured `description` SHALL show a circled **i** button immediately after the title on the dashboard and in the standalone chart view. The description SHALL start hidden. Omitted, empty, and whitespace-only descriptions SHALL use the same compact header without the button. The popover SHALL show the configured text and its line breaks as plain text, retain the plot position, and keep the text readable in narrow views.

Hover or keyboard focus SHALL preview the description. A user SHALL be able to move the pointer onto the preview without dismissing it. Click, tap, or keyboard activation SHALL keep the description open. Repeated activation, Escape, or an outside click or tap SHALL dismiss it until a fresh interaction. Escape SHALL preserve focus on the trigger or return it there from the description. Opening another graph's description SHALL close the previous one. The button SHALL have an accessible name identifying the graph and expose its expanded state and association with the description.

Showing or hiding the description SHALL preserve the applied chart state, URL and plotted data. A panel body refresh SHALL preserve the header and its open description. The configured text SHALL be available when chart data or the agent is unavailable.
When the trigger leaves the viewport, a pinned description SHALL become hidden and resume when the trigger returns, provided it has not been dismissed. If focus was in the description when it becomes hidden, focus SHALL return to the trigger without scrolling the page.

Each named series SHALL use its configured `color_hex` within its graph when supplied. Otherwise it SHALL use the fixed repeating palette at its position in the full configured list, including positions occupied by hidden, overridden, or empty series. Its line and translucent gradient, column, legend marker, and tooltip marker SHALL use the same base color. Different graphs MAY use different overrides for the same series. The effective color SHALL persist through refresh, visibility changes, zoom, and history navigation. Dynamic category colors SHALL continue to follow the existing automatic assignment.

The dashboard SHALL retain the light warm theme, at most two panels per row, and one panel per row on narrow screens. The frontend SHALL serve all assets itself and start even when the agent is unreachable.

#### Scenario: Dashboard renders all configured panels
- **WHEN** the graphs config defines three graphs and the browser opens that agent’s dashboard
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

### Requirement: YAMA logo in the shared page heading

The directory, each dashboard and each standalone chart SHALL display one accessible YAMA heading with a native link to `/`. Its logo SHALL show a coffee-brown ridge rising from a lower left peak to a higher right peak, a copper sun between the peaks and the words “YET ANOTHER MONITORING AGENT” on one line below. The lettering SHALL share the color and width of the ridge. The dashboard and standalone chart header SHALL use two rows of controls. The bottom row SHALL align with the bottom of the logo when both fit side by side. All artwork SHALL load from the dashboard origin without separately installed files or fonts. Existing tab titles and chart controls SHALL remain available.

#### Scenario: Dashboard and chart tab
- **WHEN** an operator views the metrics page and opens a standalone chart
- **THEN** both headings show the same logo
- **AND** each tab retains its own title

#### Scenario: Header controls fit beside the logo
- **WHEN** the dashboard controls fit beside the logo
- **THEN** Dashboard range and its category action occupy the first row and Auto-refresh and Refresh occupy the second
- **AND** selectors and buttons line up in their respective columns with the top and bottom of the group aligned to the standard logo
- **AND** the tab order follows the controls in reading order
- **AND** the deployment information starts below them with a uniform gap

#### Scenario: Chart without categories
- **WHEN** a standalone chart opens
- **THEN** Dashboard range is above Auto-refresh with Refresh to the right of Auto-refresh
- **AND** the category action is absent

#### Scenario: Agent or image unavailable
- **WHEN** the agent is offline
- **THEN** the logo is still available from the frontend
- **AND** if the image cannot load the heading still identifies YAMA

#### Scenario: Limited space
- **WHEN** the operator uses a narrow phone or a desktop chart with twelve series and an open period picker
- **THEN** the header keeps its controls accessible without horizontal page scrolling
- **AND** at 1280 by 720 desktop pixels the chart and complete legend still fit the viewport

#### Scenario: Return to the directory
- **WHEN** a viewer activates the logo on a dashboard or standalone chart by keyboard or pointer
- **THEN** the bare agent directory opens without the previous investigation query

#### Scenario: Recognizable home link
- **WHEN** the viewer hovers over the logo or reaches it by keyboard in any of the three views
- **THEN** the logo SHALL visibly respond without changing the position or dimensions of the header
- **AND** the link SHALL retain a visible keyboard focus indicator

#### Scenario: Identify a YAMA tab
- **WHEN** a directory, dashboard or chart opens, including during an agent outage
- **THEN** it SHALL advertise the same embedded, same-origin SVG tab icon with a stylized Y in the YAMA palette
- **AND** the frontend SHALL serve the icon as image/svg+xml without installed fonts or agent requests

## ADDED Requirements

### Requirement: Grouped agent directory

A bare GET / SHALL show the grouped agent directory for any positive number of agents. The frontend SHALL render configured information and usable links immediately without waiting on agent requests. It SHALL show the frontend hostname and bound port, agent names, optional descriptions, agent endpoints, health, PostgreSQL sources and environments in the existing warm theme. The table columns SHALL appear in this order — Agent, Environment, Agent endpoint, Metrics source, Status. Missing or blank group labels SHALL belong to Default. Groups SHALL open independently, support expand and collapse all and expose agent and health totals while closed. Start with all groups collapsed and sort by group and agent name. All agents SHALL remain selectable, including during checks and outages.

Search SHALL match names, descriptions, endpoints and sources without case sensitivity. Users SHALL be able to combine search with group, environment and All, UP or DOWN filters, sort within groups, clear filters and distinguish empty results. Filter edits SHALL reveal matching groups. Check results SHALL respect the current controls and disclosure choices. Keyboard, pointer and narrow displays SHALL support selection and readable addresses.

#### Scenario: One legacy deployment
- **WHEN** the only configured backend is a legacy agent
- **THEN** / shows default in the directory and a link to its dashboard

#### Scenario: A fresh directory view
- **WHEN** the directory first renders or reloads with one or more groups
- **THEN** every group starts collapsed and remains collapsed while status results arrive
- **AND** a viewer can expand a group and follow its native agent links even with scripting disabled
- **AND** clearing a search or filter restores the unfiltered disclosure choices

#### Scenario: Search a large deployment
- **WHEN** a viewer searches for a database with a production environment and DOWN filter
- **THEN** matching agents in previously closed groups become visible with updated counts
- **AND** clearing the filters restores all configured entries

#### Scenario: Independent disclosure and sorting
- **WHEN** a viewer sorts by status, closes a group and refreshes
- **THEN** the sort and closed group persist and the group header shows the new totals
- **AND** the viewer can expand or collapse every matching group at once

#### Scenario: A status change removes the focused row
- **WHEN** a viewer has focused an agent under the UP filter and that agent becomes DOWN
- **THEN** focus moves to a visible directory control
- **AND** a refresh that leaves the focused link visible preserves focus on that link

#### Scenario: Narrow display
- **WHEN** a phone displays long addresses and descriptions
- **THEN** values remain readable as text and the view requires no horizontal page scroll

### Requirement: Directory agent availability

While visible the directory SHALL initiate a bounded concurrent check of all configured agents on entry, on manual Refresh and at the independent configured interval. It SHALL display initial Checking, last check time and the next check, publish each result independently and avoid overlapping passes. It SHALL suspend periodic work when hidden. The directory SHALL have no cadence selector. Browsers SHALL contact only the frontend origin. Each check SHALL use only the agent's current source endpoint with that agent's timeout. No history or PostgreSQL queries SHALL be required.

A valid successful descriptor SHALL mean UP and identify the configured PostgreSQL host, port and database. A timeout, transport error, invalid reply or unsuccessful response SHALL mean DOWN. The frontend SHALL retain the most recent verified directory source per agent in memory until restart. During failure it SHALL label this value Last known with the success time or show Unavailable if none exists. Retained metadata SHALL NOT authorize history reads.

#### Scenario: Slow and fast agents
- **WHEN** one agent stalls and another returns its valid configured database
- **THEN** the fast result is visible before the slow request times out and no metric history is read

#### Scenario: Loss, restart and recovery
- **WHEN** an agent first succeeds and then fails
- **THEN** its last successful source and time remain labeled Last known while its status shows DOWN
- **AND** after a frontend restart it shows Unavailable until successful discovery
- **AND** a later success replaces the stale value with the current source and UP

#### Scenario: The browser loses a directory check response
- **WHEN** a page has received a verified source and cannot obtain a valid response for the next check
- **THEN** it retains the previous address and success time as Last known
- **AND** a later valid DOWN result with no remembered source clears the page's old value

#### Scenario: Agent without database connectivity
- **WHEN** an agent cannot collect samples but serves a valid source
- **THEN** the directory shows UP

#### Scenario: Periodic and manual checks
- **WHEN** a check is in progress or the directory is hidden
- **THEN** no additional periodic pass starts
- **AND** a visible page permits manual refresh after the active pass ends

### Requirement: Agent-scoped investigation and compatibility

The selected configured ID SHALL determine the client, graph file, links, panel, banner, focused chart, source checks and recovery for the entire view. Each agent dashboard and chart SHALL identify its agent and retain source verification, selection parameters, graph behavior and history navigation. The standalone URL SHALL be `/agents/{id}/chart` with the existing query. The frontend SHALL never take a destination host from browser input. Unknown IDs SHALL fail without contacting a configured agent. All previous source ownership rules SHALL apply within the selected agent even if different agents return the same source ID.

#### Scenario: Identical PostgreSQL address on two machines
- **WHEN** two tabs select agents reporting the same source ID but different readings or health
- **THEN** neither tab can change the other's destination, connectivity indication, graph list or readings
- **AND** opening, refreshing or sharing a focused chart retains the selected agent

#### Scenario: Unrecognized agent
- **WHEN** a request selects an unknown agent ID
- **THEN** the frontend returns 404 without a fallback connection

#### Scenario: Legacy bookmarks
- **WHEN** the viewer opens an old dashboard URL with parameters or an old /chart URL
- **THEN** the frontend targets the sole agent if unambiguous or offers agent selection when several exist
- **AND** the selected dashboard or chart retains the original parameters, including repeated and escaped values and source pins
