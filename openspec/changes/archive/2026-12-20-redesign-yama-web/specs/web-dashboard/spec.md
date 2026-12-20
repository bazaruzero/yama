## Purpose

Define the compact Fleet layout for the Agents directory, agent dashboards
and focused views while retaining investigation and source behavior.

## MODIFIED Requirements

### Requirement: Dashboard page from graphs config
The system SHALL serve an HTML dashboard for each configured agent at `/agents/{id}/` on the configured listen address, with one titled panel per configured graph in the ungrouped grid or its category, in file order within each grid. A table SHALL display one ordered scalar snapshot with optional on-demand history. In chart format a named metric graph SHALL render one line per referenced series by default and one stack in configuration order for an explicit area. With columns selected, a named multi group SHALL render stacked columns, and other named series SHALL render side-by-side columns on a common zero baseline. Chart series SHALL share a common absolute Y axis. A chart panel SHALL use the configured series order, identify each named series in its legend with its available current value and per-series range statistics regardless of the number of visible series, and render only one panel for any size of series list. A dynamic family graph SHALL render stacked areas by default and stacked columns when selected. The configured display SHALL apply to first display, focused chart tab, refreshed panels, and browser-local redraws.

Each panel with a nonblank configured `description` SHALL show a circled **i** button immediately after the title on the dashboard and in the standalone chart view. The description SHALL start hidden. For charts, omitted, empty and whitespace-only descriptions SHALL leave the header without a button. Tables SHALL use the same button and interactions for snapshot details, including when the description is blank. The popover SHALL show the configured text and its line breaks as plain text, retain the plot position, and keep the text readable in narrow views.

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
- **WHEN** two charts provide different descriptions and a third chart omits the field or supplies it blank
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

The directory, agent dashboard and standalone panel SHALL each show one accessible YAMA heading with a native link to `/`. The heading SHALL show the compact A5 area chart with a light upper band and a copper lower band beside the YAMA wordmark. Preserve the accessible full name, tab titles and existing artwork URL. All artwork SHALL load from the dashboard origin without separately installed files or fonts.

The graphite bar SHALL aim for 54 CSS pixels at normal desktop text size with ordinary content. Keep the compact controls in reading order and on one line where they fit. The header SHALL grow or reflow for long values, increased text size and narrow screens. A pinned header SHALL leave the focused control and data visible.

#### Scenario: Dashboard and chart tab
- **WHEN** an operator views the metrics page and opens a standalone chart
- **THEN** both headings show the same logo
- **AND** each tab retains its own title

#### Scenario: Header controls fit beside the logo
- **WHEN** a dashboard with categories fits in one header row
- **THEN** the home link and agent identity precede the range and cadence selectors, Last updated and the two icon actions
- **AND** the icon to show or hide all categories immediately precedes Refresh
- **AND** the tab order follows the controls in reading order
- **AND** custom editors and validation messages have space below the bar

#### Scenario: Chart without categories
- **WHEN** a standalone chart opens
- **THEN** Dashboard range, Auto-refresh, Last updated and Refresh remain available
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
- **WHEN** a directory, dashboard, standalone chart or standalone table opens, including during an agent outage
- **THEN** it SHALL advertise the same embedded, same-origin SVG tab icon showing the two chart bands on a graphite tile without lettering
- **AND** the frontend SHALL serve the icon as image/svg+xml without installed fonts or agent requests

### Requirement: Independent graph categories

The dashboard SHALL render each populated category once as a full-width flat warm gray disclosure row with fine horizontal rules, a left chevron, plain text name, visible keyboard focus and no graph count or accent stripe. The open row SHALL use a downward chevron. The closed row SHALL use a rightward chevron. The entire row SHALL toggle its own panels with pointer, touch, Enter or Space and expose its state to assistive technology. Collapsed controls SHALL be outside the tab order. Default SHALL appear first among categories when populated. Other groups SHALL follow first occurrence in configuration order. Each SHALL retain the responsive two-column grid with one column on narrow screens.

Panels configured with `category: false` SHALL appear once in file order in a responsive grid above Default and all other categories, without a category name, disclosure or extra heading. This grid SHALL share the dashboard layout for charts and full-width tables. It SHALL be absent when empty. Category toggles and **Show All** or **Hide All** SHALL leave these panels visible. With no populated categories the dashboard SHALL omit the bulk control.

The dashboard SHALL start every document with all categories collapsed. Expansion SHALL leave the URL and history unchanged. With at least one category there SHALL be one icon button directly before Refresh. Its accessible name and hint SHALL indicate Show All when any category is closed and Hide All when every category is open. The chevrons SHALL reflect the available action. The standalone view SHALL have Refresh without category controls.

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

### Requirement: Automatic refresh without reload
The dashboard SHALL refresh ungrouped panels, panels in expanded categories and the independent source and connectivity status using the URL-selected cadence or configured default without reloading the page during ordinary refresh for an established source. Source establishment and source transitions SHALL follow the source-aware view requirements. The dashboard SHALL offer Off, 5s, 10s, 30s, 1m, 5m and custom whole minute or hour intervals from one minute to 24 hours. An absent or invalid URL cadence SHALL use the configured interval, which defaults to five seconds when omitted. Cadence changes SHALL replace URL history. Choosing **Custom** in Dashboard range SHALL set **Auto-refresh** to **Off** and pause panel and banner polling before Apply.

The cadence selector SHALL show a repeat icon and the selected duration or Off. Both the cadence and clock selectors SHALL label their custom menu entry **Custom**. Use distinct accessible names and center the value between the icon and arrow. Center the options across the menu width wherever the platform exposes menu alignment. Control widths SHALL accommodate the complete choice without moving an icon over the text.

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
- **WHEN** the operator chooses **Custom** in Dashboard range with polling enabled
- **THEN** **Auto-refresh** switches to **Off** and the current history entry records `refresh=off` while retaining the other URL parameters
- **AND** opening issues no request, and scheduled panel and banner polling stop
- **AND** applying the period or selecting a standard preset keeps Off in effect unless the operator explicitly selects a cadence

#### Scenario: Loading a shared fixed link retains its cadence
- **WHEN** a viewer loads a fixed period URL with an explicit refresh cadence and a verified source
- **THEN** the calendar opens and the dashboard refreshes at the URL-selected cadence

#### Scenario: Distinct custom controls
- **WHEN** the viewer chooses Custom in Auto-refresh
- **THEN** the interval editor opens and leaves the applied range unchanged
- **AND** a valid interval shows its duration and an invalid submission restores the configured default and displays a validation message with the applied interval

### Requirement: Shareable time range selection
The dashboard SHALL offer 1m, 5m, 15m, 30m, 1h, 3h, 6h, 12h and 24h presets globally and per panel, applying user changes immediately without a full-page reload. Outside dashboard zoom each valid panel selection SHALL override the global selection. A valid dashboard zoom SHALL temporarily override both. Each scope SHALL accept a rolling preset or fixed increasing timestamp pair. Absent or invalid dashboard selections SHALL use the rolling fifteen-minute default. Absent or invalid panel overrides SHALL inherit the dashboard selection. The dashboard SHALL also offer an absolute calendar form that applies both fixed bounds in one action. Invalid form submissions SHALL preserve the last applied range and URL. The URL SHALL reproduce the current selections across navigation, sharing and reload.

The global range selector SHALL display a clock and the selected preset duration without a Last prefix. Panel selectors SHALL distinguish an inherited dashboard period from an explicit override. An inherited rolling range SHALL include the effective duration, such as `Dashboard · 15m`. A fixed inherited period SHALL be identified as fixed. Retain the existing Fixed period and disabled states during zoom.

#### Scenario: Default range
- **WHEN** a dashboard or standalone chart opens without a valid dashboard range
- **THEN** **Dashboard range** shows **15m** and any inheriting panel uses that rolling window

#### Scenario: Explicit one-hour range
- **WHEN** the viewer opens a dashboard with `range=1h` or sets a panel override to `1h`
- **THEN** the affected panels use a rolling one-hour window on initial display, refresh, reload, and in links to standalone charts

#### Scenario: Rolling override
- **WHEN** the dashboard uses three hours and one panel overrides it with fifteen minutes
- **THEN** that panel polls for the last fifteen minutes and clearing its override restores three hours

#### Scenario: Browser history
- **WHEN** the viewer navigates back after changing the selected window
- **THEN** the previous selection and its panels are restored

#### Scenario: Fixed period and refresh
- **WHEN** the operator applies an absolute dashboard period and an automatic or manual refresh occurs
- **THEN** inheriting panels fetch the same fixed bounds and panels with overrides retain their own effective ranges

#### Scenario: Return to a rolling period
- **WHEN** the operator chooses the 1h preset after applying a fixed dashboard period
- **THEN** the global fixed bounds are removed from the URL and inheriting panels fetch a rolling one-hour window on subsequent refreshes

#### Scenario: Standard preset hides the custom period calendar
- **WHEN** the operator switches to any predefined **Dashboard range** preset while the calendar is open
- **THEN** the dashboard applies that preset and hides the custom period calendar while retaining its draft
- **AND** selecting **Custom** again reopens the calendar with those draft values

#### Scenario: Choosing the already applied preset hides the calendar
- **WHEN** the operator selects the already applied standard preset while the calendar is open without dashboard zoom
- **THEN** the calendar closes without changing the applied range, charts, URL, or history or issuing a request

#### Scenario: Open the custom period form from Dashboard range
- **WHEN** the operator chooses the enabled **Custom** entry immediately after **24h** in **Dashboard range**
- **THEN** the dashboard opens or keeps open the form and shows **Custom** in the menu while retaining the applied range and charts
- **AND** if polling was enabled, entering it replaces only the refresh cadence in the current URL with `refresh=off`. If already Off, the URL remains unchanged
- **AND** entering it adds no history entry and issues no request
- **AND** the entry remains available in the same position after Apply and preset changes, and panel range selectors retain their existing options

### Requirement: Standalone chart view
Each panel SHALL provide an accessible native link that opens its chart in a new tab. The link SHALL identify the panel and reproduce its effective range, visible series, cadence and zoom-reset context without access to the source tab. It SHALL follow the existing dashboard/panel range precedence, invalid-selection fallback, precision and series-selection rules. Rolling ranges SHALL remain rolling. Fixed bounds SHALL retain their exact instants.

The link SHALL be an icon-only new-tab control immediately after Reset, with matching button styling, a descriptive accessible name and a tooltip. The standalone page SHALL render only the selected panel in the available viewport width and height with the existing controls. On ordinary desktop viewports, the whole chart and visible legend SHALL fit without page scrolling. Axis labels SHALL retain a readable screen font size and plot strokes SHALL retain their weight as the plot geometry adapts. Very short viewports or expanded controls MAY require page scrolling to preserve usable controls and a readable minimum plot. Content SHALL NOT be clipped to force a fit.

Its requests SHALL retrieve only that panel's visible series. Range, series, zoom, Reset and cadence changes SHALL update that page's URL and chart under the existing rules without altering the source tab's URL or selections. Link addresses SHALL reflect applied state changes before activation or copying, including local zoom without a fetch. Unapplied drafts SHALL NOT alter the linked range. Initial server-rendered links SHALL also be usable before JavaScript initialization. Resizing SHALL NOT fetch metrics or change the applied URL, bounds, samples or series. Hover and zoom SHALL use the adapted plot coordinates for fetched and locally rendered charts.

A focused panel SHALL provide an accessible Dashboard link back to the same agent without a tree or agent switcher. Preserve the current source pin and applicable panel investigation state. The Agents and YAMA home links SHALL lead to the bare directory.

#### Scenario: Rolling override and inheritance
- **WHEN** the dashboard selects 3h, one panel overrides it with 15m, and another inherits
- **THEN** their links open rolling 15m and 3h windows respectively, each showing only its selected panel

#### Scenario: Zoomed selected series
- **WHEN** the operator zooms to fixed fractional-second bounds and selects one series before copying its link
- **THEN** opening and reloading the link restores those exact instants and that series, and refreshing retains the fixed window

#### Scenario: Updated link without activation
- **WHEN** the applied period, series, zoom, Reset or cadence changes, including an eligible local zoom
- **THEN** the native link already contains the current selected view and can be copied without a preceding click or additional fetch

#### Scenario: Unapplied calendar draft
- **WHEN** the operator edits calendar fields without applying them
- **THEN** the link retains the applied range, while any explicitly changed cadence remains reflected normally

#### Scenario: Independent investigation
- **WHEN** the operator opens a chart tab and changes its panel range, series or cadence
- **THEN** only that tab's selections and URL change, and returning to the original tab shows its original panel and range selections

#### Scenario: Larger chart and existing interactions
- **WHEN** the chart opens on a wide screen
- **THEN** it occupies the available one-column viewport area, its browser title identifies the chart, and the existing calendar, refresh, legend, hover, zoom and Reset controls remain usable
- **AND** the page remains usable on a narrow screen

#### Scenario: Icon beside Reset
- **WHEN** the operator views panel controls with Reset visible
- **THEN** an icon-only new-tab link appears immediately to its right with matching button styling, a descriptive accessible name and tooltip, and no visible Open chart text
- **AND** native keyboard activation, copying and new-tab behavior remain available

#### Scenario: Viewport fit and readable axes
- **WHEN** a selected chart is viewed at 1280x720 or 1920x900 with ordinary controls and its visible legend
- **THEN** the full chart and legend fit the page height, axis labels remain at a stable readable screen size, and plot paths use the available area with stable stroke weights
- **AND** narrow layouts or expanded calendar controls retain usable content without horizontal overflow or hidden controls
- **AND** very long decimal axis values retain a usable plot and drag zoom. Compact axis display text may be used without changing sample values, tooltips or summaries

#### Scenario: Resize without changing the investigation
- **WHEN** a focused chart is resized, including after a local zoom or a fetched refresh
- **THEN** its geometry, hover hit targets and crosshair remain aligned, and a later drag zoom selects the corresponding instants
- **AND** resizing itself makes no metric request or URL/history/selection change, including for a dense response without reusable samples
- **AND** a drag interrupted by a changed viewport is cancelled rather than applying bounds from mismatched coordinates

#### Scenario: Direct link before JavaScript
- **WHEN** the browser has received the dashboard HTML but its scripts have not initialized
- **THEN** each native chart link still opens the selected view, including configured names containing spaces, Unicode or path punctuation

#### Scenario: Invalid chart identifier
- **WHEN** a direct request has a missing, empty, ambiguous or unknown panel identifier
- **THEN** it returns an appropriate client error without fetching metric data or displaying unrelated panels

#### Scenario: Selected chart without data or backend connectivity
- **WHEN** the selected panel has no data or the agent is unreachable
- **THEN** the standalone page shows the existing corresponding state while retaining its chart identity and controls

#### Scenario: Return from a focused view
- **WHEN** an operator follows Dashboard from an individual panel
- **THEN** the same agent's dashboard opens with the applicable source and investigation parameters, without the single-panel selector
- **AND** a fixed panel override and its reset destination remain local to that panel, without imposing its zoom on the rest of the dashboard
- **AND** the shared range, refresh cadence, source pin and panel display choices survive while other open tabs remain unchanged

### Requirement: Per-panel compact Y-axis view
Each dashboard and standalone chart panel SHALL have a default-off square compact-label toggle with a centered inward-arrow icon before the Reset/new-tab pair. It SHALL use the neutral pressed background and visible outline when enabled, without a checkmark or reserved checkmark space, and provide an accessible pressed state, English name/tooltip and keyboard operation. Each panel SHALL be independent. The compact toggle SHALL have no graph configuration field. It SHALL preserve any configured unit label and SHALL NOT convert values or supply a unit.

Exactly one `p.<graph name>.compact=1` value SHALL enable the mode. Absence, invalid or repeated values SHALL disable it. Toggling Off SHALL remove that parameter. The selected mode SHALL survive reload, history and copied/new-tab URLs, with unrelated panel state excluded from the selected chart's link. Existing raw-query and exact-name behavior SHALL remain intact.

Changing mode SHALL update the current captions and view history without a metric request or change to cadence, selected period, series, source coverage, samples or legend values. The domain and paths SHALL remain unchanged unless the new plot width selects a different smoothing window for a stacked area. In that case the browser SHALL recalculate the area profile from the original values and adjust the vertical scale only as needed to fit the new profile. Existing interrupted-request recovery remains valid when cancelling an invalidated drag. The choice SHALL persist through no-data/error states, successful refreshes, pending responses and local zoom. Exact raw tick values SHALL remain available independently of visible captions and accessible when abbreviated.

Compact captions SHALL use decimal K/M/B/T suffixes at 10^3/10^6/10^9/10^12, with fractions below 1000 retained in decimal form and zero normalized to 0. Signs SHALL be preserved. Initial scaled precision SHALL be at most two fractional digits, with half-away-from-zero rounding, trimmed zeroes and suffix promotion. Common precision SHALL increase as needed to distinguish neighboring distinct ticks. Round-trip fallback SHALL prevent unresolved collisions. Values at 10^15 and above SHALL use canonical scientific captions. Go and browser renderers SHALL agree, including threshold and negative cases. Caption fitting in standalone pages SHALL use raw values and preserve usable hover/zoom geometry.

#### Scenario: Independent default-off controls
- **WHEN** two graphs display identical data and only one toggle is activated
- **THEN** only that graph has the neutral pressed treatment and compact captions, and the other retains its current display and state

#### Scenario: Zero, fractions, signs and thresholds
- **WHEN** ticks include 0, 0.25, 999.5, 1000, 12000 and -12000
- **THEN** compact captions include 0, 0.25, 999.5, 1K, 12K and -12K respectively

#### Scenario: Rounding and distinguishable neighbors
- **WHEN** scaled captions round across a suffix boundary or large neighboring ticks initially collide
- **THEN** suffix promotion and additional precision retain meaningful distinct labels. 1125 displays 1.13K and 1000000/1000001 remain distinguishable

#### Scenario: Immediate display-only action
- **WHEN** an operator toggles a paused chart, including a dense chart without reusable sample arrays
- **THEN** captions, active styling and its URL update without browser/agent metric requests, while original readings, selection, cadence and summaries remain unchanged
- **AND** the chart keeps its paths and domain unless the plot width changes the smoothing window

#### Scenario: Compact labels widen a smoothed area plot
- **WHEN** compact labels widen a standalone stacked area plot from 770 to 840 CSS pixels with five-second readings over 30 minutes and default smoothing
- **THEN** the smoothing window changes from 30 to 20 seconds and the browser redraws the area from the original readings
- **AND** the vertical scale adjusts if needed while the selected range and legend summaries remain unchanged

#### Scenario: Reload, history and native chart links
- **WHEN** compact state is selected and the view is reloaded, restored through history, copied or opened using the native chart link
- **THEN** that URL restores its selected mode and exact panel identity, with no mode inherited from unrelated panels

#### Scenario: Pending response and local zoom
- **WHEN** mode changes while a response is pending, or a local/fetched zoom redraws the panel
- **THEN** the current URL's mode is applied to the replacement and the button remains consistent without losing reusable source coverage

#### Scenario: Narrow standalone layout and held drag
- **WHEN** a standalone chart is resized or compact mode changes during a held drag
- **THEN** labels retain the selected display, raw values and usable plot width, hover remains aligned, and an invalidated gesture is cancelled rather than committing mismatched bounds

#### Scenario: Recovery and invalid selections
- **WHEN** a no-data/unavailable panel recovers, or its URL contains invalid/duplicate compact values
- **THEN** recovery uses the retained valid mode and invalid selections fall back to Off without altering other view state

#### Scenario: Existing configuration stays strict
- **WHEN** a graphs file omits the unit, sets a chart unit or supplies an unsupported field such as `compact_y_axis` or `units`
- **THEN** charts with or without a unit are valid and unsupported fields remain rejected

### Requirement: Deployment context in chart headers
The agent dashboard and focused panel SHALL show Agents, the selected agent ID, a vertical divider, the verified PostgreSQL host, port and database, then an information control. The address SHALL have no database icon. The header SHALL have no tree or agent switcher. Agents SHALL link to the directory.

The connection details control SHALL expose the full agent ID, configured agent API host and port, verified Metrics source, Web UI process hostname and bound TCP port, and last update information with unambiguous labels. The details SHALL be selectable and reachable by pointer, keyboard and touch. Dismissal SHALL be possible by repeated activation, outside click or Escape. Escape SHALL restore focus to the control. Inspecting details SHALL NOT trigger a request, alter the URL or change the source.

On both pages, **Last updated** SHALL be visible in the control bar after the cadence selector. It SHALL retain its existing meaning and placeholder states. It SHALL remain readable and selectable as the source changes or the view narrows. Keep status banners distinct from the header and data.

#### Scenario: Three distinct hosts
- **WHEN** the frontend, agent, and PostgreSQL run on separate hosts
- **THEN** the dashboard and focused panel identify the same database inline and provide all three labeled endpoints in connection details

#### Scenario: Two columns of dashboard charts
- **WHEN** the dashboard displays two chart columns, including after a resize
- **THEN** the compact heading spans both columns with a single divider between agent ID and database address
- **AND** the details control remains next to the address independently of chart column widths

#### Scenario: One column with a side-by-side header
- **WHEN** the source and agent ID fit side by side above a single column or a standalone panel
- **THEN** a vertical divider separates them and the address is available in full

#### Scenario: Inspect deployment information
- **WHEN** an operator activates the information control after the address and dismisses the details with Escape
- **THEN** focus returns to the control and the same values are available on reopening
- **AND** chart data, filters, history and network activity are unaffected by disclosure

#### Scenario: Reduced width
- **WHEN** the inline ID and source exceed the space between navigation and controls
- **THEN** the address and ID can shrink from 14 and 15 CSS pixels to 12 and 13 respectively at default text size before wrapping
- **AND** both stay readable, complete and copyable when wrapping is necessary

#### Scenario: Web UI behind a reverse proxy
- **WHEN** users reach the Web UI through a proxy on port `443` while `yama-web` listens on port `9081`
- **THEN** Web UI shows the frontend process hostname with port `9081`

#### Scenario: Automatically assigned Web UI port
- **WHEN** `yama-web` starts with `ui.listen` set to `:0`
- **THEN** Web UI shows the port assigned by the operating system

#### Scenario: Agent unavailable before source discovery
- **WHEN** the frontend starts but the agent cannot supply a verified source
- **THEN** connection details still include Web UI and Agent, the inline source reads Unavailable, and no unscoped history appears

#### Scenario: Long and literal addresses
- **WHEN** a narrow page displays a long hostname, an IPv6 endpoint, or a database name containing punctuation
- **THEN** the source can take a full row and each endpoint wraps as needed, remains copyable in full and fits without horizontal page overflow

#### Scenario: Standalone desktop chart
- **WHEN** an operator opens a chart on its own at a supported desktop viewport size
- **THEN** the compact header, chart and complete legend fit in the viewport

#### Scenario: Desktop header with the usual controls
- **WHEN** the agent dashboard or a standalone chart opens at 1280 or 1920 CSS pixels with ordinary endpoints and the standard refresh choices
- **THEN** the identity, verified database, controls and update time share one row without overlaps
- **AND** the address has no leading database symbol or repeated label
- **AND** the information control follows the source and precedes the time controls
- **AND** with no editor or banner open, the first panel or category follows the header directly

#### Scenario: A change in displayed panels
- **WHEN** a dashboard has only grouped panels and the operator expands a category, receives data and closes all categories again
- **THEN** Last updated goes from a dash to the displayed panels' last update time and back to a dash
- **AND** a standalone chart awaiting its first successful update shows its initial placeholder in the same location

#### Scenario: A change in source availability
- **WHEN** the source becomes unavailable or its address changes
- **THEN** Last updated keeps its position in the control bar independently of the source text
- **AND** any status banner remains visible between the header and the data

#### Scenario: Expanded control groups
- **WHEN** the operator edits the refresh interval, triggers a validation error or opens a custom period
- **THEN** the information and controls remain readable without clipping or horizontal page scrolling
- **AND** the period editor uses a separate row below the header controls

#### Scenario: Resizing a narrow view
- **WHEN** a narrow view with a wrapped source grows to a desktop width that can fit the bar on one line
- **THEN** the same source and agent appear between the logo and controls without reloading or losing the selected range

### Requirement: Independent dashboard legend disclosure

With scripting enabled, each dashboard chart with legend entries SHALL start with its detailed statistics collapsed. A single control below the plot SHALL show a compact single line of colored series keys and names in legend order and a trailing downward chevron. Omit the visible word Legend. Fit whole keys in the available space, reserving room for the chevron and a +N count of remaining keys when necessary. Retain their displayed names and colors. The preview SHALL follow the plotted selection and resize without changing the selection.

Activating the row SHALL reveal the full statistics table inline and point the chevron up. A second activation SHALL close only that chart's legend. Selection and isolation SHALL remain in the detailed table. A standalone chart SHALL always show its legend entries without the summary or control. A dashboard panel without entries SHALL keep the height of a closed legend control without showing a divider or adding a focus target. A standalone chart without entries SHALL have no legend gap.

The control SHALL support pointer, touch, Enter and Space, provide a panel-specific accessible name and expansion state, and exclude collapsed rows from keyboard navigation. Disclosure SHALL NOT change plot data, inspection, selections, chart links, URLs or history, or request data. Each panel SHALL retain its disclosure state for the loaded dashboard through polling, manual refresh, range changes, series selection, local and fetched zoom and Reset. Panel replacement SHALL preserve keyboard focus on a surviving control or series without moving focus from elsewhere.

#### Scenario: More series than available space
- **WHEN** the plotted series do not all fit the legend row, including when a single name is wider than the available space
- **THEN** the row reserves room for the hidden count and chevron without clipping an individual key
- **AND** widening the panel shows more complete keys without a new request
- **AND** pointer activation on a key opens the full legend without isolating a series

#### Scenario: Independent controls and reload

- **WHEN** a dashboard contains a single metric, a named multi-series panel and a dynamic family
- **THEN** all nonempty legends start closed, opening two and closing one leaves only the other open, and reloading the dashboard starts them closed again

#### Scenario: Initial rendering and script availability

- **WHEN** the dashboard renders before its deferred scripts finish loading
- **THEN** no history or legend is fetched for a closed category and each loaded dashboard legend starts collapsed
- **AND** with scripting disabled a viewer can expand a category and use a native chart link to read its server-rendered labeled summaries

#### Scenario: Refresh and navigation

- **WHEN** an operator opens a legend, selects a series, waits for a poll, manually refreshes, changes range, zooms locally or through a request and resets the range
- **THEN** the legend remains open through each redraw, a surviving focused control retains focus, and a separate collapsed legend stays closed
- **AND** the series filter and chart link keep their established behavior regardless of disclosure

#### Scenario: Accessible inspection

- **WHEN** the operator opens a legend with Enter and closes it with Space or activates its summary row by touch
- **THEN** the control reports the correct state, closed entries cannot receive keyboard focus and plot inspection still works without opening the legend
- **AND** toggling alone creates no data request or navigation

#### Scenario: Standalone investigation

- **WHEN** a filtered panel with a collapsed legend opens in a separate tab or an operator uses a direct standalone link
- **THEN** the standalone page shows the full legend without a disclosure control, including after refresh or zoom, and leaves the dashboard unchanged

#### Scenario: Empty or unavailable series

- **WHEN** no legend entries exist or an active filter leaves no visible observations
- **THEN** a dashboard panel without entries retains the space of the closed control without an empty divider, and existing messages, warnings and any Show all series action remain available outside the collapsible content

### Requirement: Grouped agent directory

A bare GET / SHALL show the grouped agent directory for any positive number of agents. The frontend SHALL render configured information and usable links immediately without waiting on agent requests. Show the frontend hostname and bound port, agent names, optional descriptions, agent endpoints, health, PostgreSQL sources and environments. Use a full-width white table with fine rules. The columns SHALL appear in this order — Agent, Environment, Agent endpoint, Agent status, Metrics source. Each row SHALL match the column order. Agent status SHALL describe the result of the agent API check. Missing or blank group labels SHALL belong to Default. Start with all groups collapsed and sort by group and agent name. All agents SHALL remain selectable, including during checks and outages.

Groups SHALL open independently and support expand and collapse all. Each flat group header SHALL display the group name and matching agent count in parentheses, without UP or DOWN subtotals. With scripting and space for columns, one shared sortable heading SHALL align with all groups. Show the arrow only for the active sort. Keep the main controls and headings visible while scrolling where height permits. Desktop agent rows SHALL be at least 35 CSS pixels high at default text size. Place short descriptions beside the ID when space permits and wrap otherwise.

Search SHALL match every entered term without case sensitivity across agent names, descriptions, environments, groups, endpoints and sources. Users SHALL be able to combine search with group and environment, sort within groups by any of the five columns, clear filters and distinguish empty results. Filter edits SHALL reveal matching groups. Check results SHALL respect the current controls and disclosure choices. Retain the keyboard search shortcut outside editable controls. Keyboard, pointer and narrow displays SHALL support selection and readable addresses.

The directory SHALL group the YAMA logo, Agents title, search, environment and group selectors, Web UI address, Last check and actions in a compact graphite header. On wide desktops these SHALL share one horizontal row. The expand or collapse action SHALL be an icon button immediately before the Refresh icon with a name and hint reflecting its current action. Omit the overall agent and group summary, All, UP and DOWN presets and separate status counters. At smaller sizes the controls SHALL reflow without overlap or horizontal page scrolling.

#### Scenario: One legacy deployment
- **WHEN** the only configured backend is a legacy agent
- **THEN** / shows default in the directory and a link to its dashboard

#### Scenario: A fresh directory view
- **WHEN** the directory first renders or reloads with one or more groups
- **THEN** every group starts collapsed and remains collapsed while status results arrive
- **AND** a viewer can expand a group and follow its native agent links even with scripting disabled
- **AND** clearing a search or filter restores the unfiltered disclosure choices

#### Scenario: Search a large deployment
- **WHEN** a viewer searches for a database and selects a production environment and a group
- **THEN** matching agents in previously closed groups become visible with their matching count
- **AND** clearing the filters restores all configured entries

#### Scenario: Independent disclosure and sorting
- **WHEN** a viewer sorts by status, closes a group and refreshes
- **THEN** the sort and closed group persist and the group header keeps the matching count without health totals
- **AND** the viewer can expand or collapse every matching group at once

#### Scenario: A status change removes the focused row
- **WHEN** a viewer focuses an agent found by database address and a new status result removes that address from the search results
- **THEN** focus moves to a visible directory control
- **AND** a refresh that leaves the focused link visible preserves focus on that link

#### Scenario: Narrow display
- **WHEN** a phone displays long addresses and descriptions
- **THEN** the status icon accompanies the agent name and each remaining field has an identifiable label and readable text without horizontal page scrolling

#### Scenario: A wide directory
- **WHEN** the directory opens at 1500 or 1920 CSS pixels with a typical frontend hostname and up to 100 configured agents
- **THEN** all primary controls align in one row next to the logo and identification
- **AND** Last check appears directly below Web UI
- **AND** the shared table headings follow the header directly with no totals or secondary filter bar

#### Scenario: Working with limited space
- **WHEN** an operator resizes the directory, applies filters, expands groups or encounters no results
- **THEN** the available controls and full frontend address remain readable and accessible
- **AND** clearing the search and clearing all filters remain distinct actions
- **AND** a phone user retains access to sorting when results exist

#### Scenario: Compare an agent check with its database address
- **WHEN** the operator expands a group on the Agents page
- **THEN** the fourth column is Agent status and the last data column is Metrics source
- **AND** each header sorts its corresponding values and remains aligned with its cells as check results arrive

#### Scenario: Consistent row highlighting
- **WHEN** a viewer moves the pointer over a data row in Agents, a scalar table, reading history or a chart legend
- **THEN** the entire row SHALL use the same light gray background (`#faf8f4`) as Server State while status and series colors remain unchanged
- **AND** keyboard focus within a row SHALL use the same background and retain a visible focus indicator
- **AND** the original background SHALL return when both the pointer and focus leave the row

#### Scenario: Read many groups
- **WHEN** an operator expands groups in a large directory and scrolls through the results
- **THEN** a single row of column controls remains available on a desktop with sufficient height
- **AND** the active sort direction, group disclosures and keyboard focus survive incoming results

### Requirement: Directory agent availability

While visible the directory SHALL initiate a bounded concurrent check of all configured agents on entry, on manual Refresh and at the independent configured interval. It SHALL display initial Checking, publish each result independently and avoid overlapping passes. Last check SHALL show a dash until the first pass completes and then the local completion time of the most recent finished pass. There SHALL be no countdown, countdown graphic or next-check readout. It SHALL suspend periodic work when hidden. The directory SHALL have no cadence selector. Browsers SHALL contact only the frontend origin. Each check SHALL use only the agent's current source endpoint with that agent's timeout. No history or PostgreSQL queries SHALL be required.

A valid successful descriptor SHALL mean UP and identify the configured PostgreSQL host, port and database. A timeout, transport error, invalid reply or unsuccessful response SHALL mean DOWN. The frontend SHALL retain the most recent verified directory source per agent in memory until restart. During failure it SHALL show a muted remembered address and history control for the verification time, or Unavailable if none exists. Omit the separate Last known line. Retained metadata SHALL NOT authorize history reads.

Use a centered green circled check for UP, a red circled cross for DOWN and a gray dashed circle for Checking. Omit permanent UP and DOWN text. Expose the status names to assistive technology and in an on-demand hint. The source history control SHALL identify the remembered value and its last successful verification time on hover, keyboard focus or touch activation, separate from opening the dashboard.

#### Scenario: Inspect a remembered address
- **WHEN** the viewer focuses or taps the history icon next to a failed agent's remembered source
- **THEN** its local verification date and time become readable without navigation, checking the agent or requesting data
- **AND** Escape or an outside action dismisses the information while the agent link stays usable

#### Scenario: Slow and fast agents
- **WHEN** one agent stalls and another returns its valid configured database
- **THEN** the fast result is visible before the slow request times out and no metric history is read

#### Scenario: Loss, restart and recovery
- **WHEN** an agent first succeeds and then fails
- **THEN** the last verified address remains muted and its success time remains accessible while its status shows the DOWN icon
- **AND** after a frontend restart it shows Unavailable until successful discovery
- **AND** a later success replaces the stale value with the current source and UP

#### Scenario: The browser loses a directory check response
- **WHEN** a page has received a verified source and cannot obtain a valid response for the next check
- **THEN** it retains the previous address and success time as remembered metadata
- **AND** a later valid DOWN result with no remembered source clears the page's old value

#### Scenario: Agent without database connectivity
- **WHEN** an agent cannot collect samples but serves a valid source
- **THEN** the directory shows UP

#### Scenario: Periodic and manual checks
- **WHEN** a check is in progress or the directory is hidden
- **THEN** no additional periodic pass starts
- **AND** a visible page permits manual refresh after the active pass ends

#### Scenario: Completion time without a countdown
- **WHEN** an operator requests a refresh while the directory is idle
- **THEN** Refresh indicates that the check is in progress and Last check keeps the previous completed time until the pass finishes
- **AND** the configured interval for the next automatic pass starts at completion
- **AND** the header shows no next-check indicator before, during or after a check

### Requirement: Manual load feedback

Refresh on Agents, the dashboard and a standalone panel SHALL use an
icon with an accessible name and hint. The custom range Apply button
SHALL retain its centered text at rest. While a manual action has
outstanding work, its button SHALL show the centered rotating arrows
and expose a busy state while retaining its accessible name. Preserve
the dimensions and position throughout. With reduced motion enabled
the arrows SHALL remain still and busy feedback SHALL remain discernible.

Each action SHALL track its own work through the final success, failure,
timeout, cancellation or replacement. Background work SHALL neither
activate nor prolong the indicator. The resting appearance SHALL return
as soon as the button has no outstanding work.

#### Scenario: Manual directory check

- **WHEN** an operator presses Refresh and one agent finishes before another
- **THEN** the busy state remains visible until the check finishes or is canceled
- **AND** a failed check also restores Refresh

#### Scenario: Background activity

- **WHEN** the directory opens, a scheduled check runs, a category opens or the dashboard polls
- **THEN** that activity leaves Refresh and Apply in their resting states when no manual action is pending

#### Scenario: Manual refresh across chart views

- **WHEN** Refresh requests connectivity and the displayed panels or standalone chart, even with polling off
- **THEN** the busy state remains until the last associated request ends, including any queued by the action
- **AND** with all categories closed and no ungrouped panels the indicator follows the connectivity check alone

#### Scenario: Apply a period

- **WHEN** a valid custom range loads data for visible charts inheriting the dashboard range
- **THEN** Apply shows the arrows until those loads end and Refresh stays unchanged
- **AND** a rejected period, a period with no eligible charts or editing the auto-refresh interval starts no indicator

#### Scenario: Concurrent or interrupted actions

- **WHEN** another action starts before a manual request finishes or a panel is closed during a load
- **THEN** an earlier completion cannot clear newer work and canceled work cannot leave a button busy
- **AND** unrelated requests do not prevent a completed action from returning to its resting state

### Requirement: Full-width scalar tables

A table SHALL start a new row spanning the available columns in order and size itself to the rendered rows, including wrapped content. Normally cap dashboard panels at the height of one responsive chart with its legend closed and standalone panels at the available viewport. Leave room for the column headings and a readable row even when the controls wrap in a small window. Scroll excess rows under fixed headings and preserve the scroll position through refresh. Tables SHALL retain normal panel navigation, descriptions, loading rules for their placement, separate tabs, shared and individual ranges, refresh controls, status and source ownership. They SHALL omit chart-only controls, plots, gestures, statistics and legends. Adjacent charts SHALL continue to align within each actual row.

Use one row per configured metric. When the columns fit, the table SHALL allocate 27% of its width to Metric, 50% to Value and 23% to Last updated in both dashboard and standalone views. Align names and values to the left and stored timestamps to the right. At narrow widths the timestamp column SHALL allow a date above a time and all fields SHALL remain readable without horizontal page scrolling. Show the local period selector with the panel actions and a history glyph next to each actionable metric name. Rows SHALL follow configuration order. Show the display name where set and otherwise the full name. The configured identifier SHALL remain discoverable in a hint for labeled rows. Values SHALL use black text, including in history. Render strings as inert text and make shortened values available in full. Distinguish empty strings, zero, absent data and failures. Use local times consistent with the dashboard and distinguish the selected cutoff, observation time and successful refresh.

The dashboard and standalone views SHALL use one circled i immediately after the table title for its details. A closed header SHALL show no separate cutoff or clock. For a displayed snapshot the first line of the popover SHALL show bold `As of` followed by the selected upper bound in local time with its UTC offset. Preserve the exact timestamp in the time element and its hint. Show any configured description below it as plain text. If only one of these details is available, show just that detail. Without either, hide the button and popover. Changing the displayed snapshot SHALL update the details without extra requests. The cutoff of a server-rendered snapshot SHALL remain accessible without scripting.

The empty plot grid and time axis for loading, errors and missing data SHALL apply only to charts. A table SHALL show a status message while awaiting its first result or if the whole panel fails. Each row SHALL show a dash for a confirmed missing reading or `Unavailable` for a failed read.

#### Scenario: Inspect a table snapshot with a description
- **WHEN** the operator opens the information button next to a table title for a live or fixed period
- **THEN** the snapshot cutoff appears above the description and the row timestamps stay unchanged
- **AND** closing the popover leaves the table and its controls in place

#### Scenario: Table without description text
- **WHEN** a table with no description receives a snapshot in a standalone view or a dashboard category
- **THEN** the operator can inspect the cutoff using the same information button
- **AND** clearing the snapshot hides the button and any open cutoff until a new snapshot arrives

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
- **THEN** Metric, Value and Last updated keep their 27%, 50% and 23% shares at desktop widths and wrap as necessary on narrow screens
- **AND** a single-line version string that fits the Value cell is fully visible without interaction

#### Scenario: Historical snapshot
- **WHEN** a displayed panel requests text, gauges, counters and named multi children
- **THEN** the server uses one source and end instant and one latest-through-end request per metric, including when the last reading predates the start
- **AND** the row shows that stored timestamp, with no later sample or inferred value substituted

#### Scenario: No data or row failure
- **WHEN** one source-confirmed reading does not yet exist and another read fails
- **THEN** the former shows missing data, the latter indicates unavailability and successful rows stay visible
- **AND** an incomplete update cannot advance the last successful refresh

### Requirement: Synchronized dashboard zoom

The dashboard SHALL apply one fixed inclusive interval to every chart and
table in the current dashboard on a valid mouse release. It SHALL use the
same exact instants from the originating chart regardless of panel width,
original period, category, series, chart type or data availability. It SHALL
update the displayed panels immediately, leave category disclosure unchanged
and load closed panels for the effective interval only when opened. A cached
result for a different period SHALL NOT appear as the selected one. An
individual failed load SHALL NOT undo other panels' selection. The existing
source checks, series visibility, legend state, compact labels and cadence
SHALL be preserved. Manual and scheduled refresh SHALL retain the bounds.

During zoom, **Dashboard range** SHALL show **Fixed period** and remain
usable. Every **Panel range** SHALL be disabled and display **Fixed period**.
The header and every dashboard chart SHALL offer an accessible **Reset**
for the entire dashboard. A table SHALL retain the shared selection without
a chart gesture or panel Reset. Reset SHALL remove the temporary selection,
restore all prior range choices and re-enable the individual selectors.
A newly chosen dashboard preset or an accepted calendar period SHALL end
zoom and replace only the underlying dashboard selection. Each chart's
independent controls SHALL resume their usual behavior on exit.

A dashboard zoom SHALL be shareable as one increasing fixed pair
`zoom.from` and `zoom.to` under the normal fixed range validity rules.
The URL SHALL retain the original dashboard and panel choices. Invalid,
duplicate, incomplete or conflicting zoom fields SHALL have no effect.
Each completed drag or shared Reset SHALL add one history entry. A standalone
link SHALL reproduce its effective range, source, display choices and
individual reset destination independently of the dashboard.

#### Scenario: Compare sessions and vacuum
- **WHEN** two of three sections are open and the operator selects 14:05 to 14:12 in Sessions
- **THEN** all charts and tables in both open sections and above the categories show the selected period despite any overrides
- **AND** a table shows the last recorded value through 14:12 and opening its history uses both selected boundaries

#### Scenario: Open more panels after zoom
- **WHEN** an operator with polling off opens previously hidden sections after one or more selections
- **THEN** no request for a closed section preceded its opening and every newly displayed panel uses the latest exact period
- **AND** opening all or closing and reopening a section preserves the selection and permits reuse of unchanged matching results

#### Scenario: Different data coverage
- **WHEN** one chart has complete originals, another only interval means and a third fails to load
- **THEN** the first redraws locally, the second requests the selected bounds and the third remains recoverable without misrepresenting the old window
- **AND** late responses cannot replace the selection and a covered empty chart retains the selected axis and shared Reset

#### Scenario: Nested investigation and reset from either location
- **WHEN** the original dashboard uses 3h, individual panels use 15m and an absolute range, and the operator makes two drags on different charts
- **THEN** all panels use the second period and individual range changes are unavailable
- **AND** activating Reset on any chart or in the header restores the original three choices at once, reevaluating rolling periods at request time

#### Scenario: Choose another period
- **WHEN** the operator selects a preset, including the original preset, or applies a valid calendar period while zoomed
- **THEN** the shared selection ends and inheriting panels use the new period while overridden panels recover their original choices
- **AND** merely editing or submitting an invalid period leaves the shared selection and reset destinations intact

#### Scenario: Return to an unfinished calendar entry
- **WHEN** the operator opens Custom over 3h, enters a draft, zooms twice and selects Reset in the same document
- **THEN** during zoom the calendar stays visible and shows the most recent selection
- **AND** after Reset the charts return to their original ranges and the open calendar shows the draft that preceded the first zoom
- **AND** the menu shows Custom, polling stays paused and the draft remains unapplied

#### Scenario: Reopen a draft after choosing a preset
- **WHEN** the operator edits one calendar bound during zoom, chooses 1h and opens Custom again
- **THEN** the calendar retains the edited value and the exact untouched instant, including fractional seconds
- **AND** the inherited range remains 1h until the operator applies a different period

#### Scenario: Inspect a row in a long table
- **WHEN** the operator scrolls down a table, zooms on a chart and later resets the dashboard
- **THEN** each table replacement keeps the scroll position from before that action within the available rows
- **AND** the previous cutoff is hidden while the replacement is pending

#### Scenario: Revisit an investigation
- **WHEN** the operator uses Back or Forward, reloads or shares the zoomed dashboard
- **THEN** the exact selected instants and reset destinations are available on the restored page with the usual initially closed categories
- **AND** opening a standalone chart from the zoomed dashboard permits independent changes and Reset without altering the original tab

#### Scenario: Malformed shared link
- **WHEN** zoom bounds are missing, duplicated, malformed, non-increasing, too far apart or combined with a zoom preset
- **THEN** ordinary dashboard and panel choices apply with independent selectors available
