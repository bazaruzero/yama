## ADDED Requirements

### Requirement: Independent graph categories

The dashboard SHALL render each populated category once as a full-width rounded disclosure with a left chevron, plain text name, visible keyboard focus and no graph count. The open row SHALL use a downward chevron, warm background and left accent. The closed row SHALL use a rightward chevron. The entire row SHALL toggle its own charts with pointer, touch, Enter or Space and expose its state to assistive technology. Collapsed controls SHALL be outside the tab order. Default SHALL appear first when populated. Other groups SHALL follow first occurrence in configuration order. Each SHALL retain the responsive two-column grid with one column on narrow screens.

The dashboard SHALL start every document with all categories collapsed. Expansion SHALL leave the URL and history unchanged. With at least one category there SHALL be exactly one bulk button immediately to the right of **Refresh**. It SHALL read **Show All** when any category is closed, and **Hide All** when every category is open. The standalone view SHALL have **Refresh** without category controls.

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

### Requirement: On-demand category history

The dashboard SHALL request history only for open categories. First expansion SHALL immediately load each of that group's graphs with its effective selection, including when polling is Off. The dashboard SHALL keep the loaded result and panel preferences for this document across collapse. Reopening with an unchanged selection and verified source SHALL reuse that result until manual or automatic refresh. A changed effective range SHALL obtain matching data when next displayed. An incomplete load SHALL remain eligible for retry. Late results SHALL NOT replace a newer selection or repopulate an invalidated source.

#### Scenario: Entry, expansion and refresh
- **WHEN** the dashboard opens and automatic or manual refresh runs with all groups closed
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

## MODIFIED Requirements

### Requirement: Dashboard page from graphs config
The system SHALL serve a single HTML dashboard page at the root path on the configured listen address, with one titled panel per configured graph inside its category, in file order within that category. A named metric graph SHALL render one line per referenced series by default. With columns selected, a named multi group SHALL render stacked columns, and other named series SHALL render side-by-side columns on a common zero baseline. Series SHALL share a common absolute Y axis. The panel SHALL use the configured series order, identify each named series in its legend with its available current value and per-series range statistics regardless of the number of visible series, and render only one panel for any size of series list. A dynamic family graph SHALL render stacked areas by default and stacked columns when selected. The configured display SHALL apply to first expansion, focused chart tab, refreshed panels, and browser-local redraws.

Each panel with a nonblank configured `description` SHALL show a circled **i** button immediately after the title on the dashboard and in the standalone chart view. The description SHALL start hidden. Omitted, empty, and whitespace-only descriptions SHALL use the same compact header without the button. The popover SHALL show the configured text and its line breaks as plain text, retain the plot position, and keep the text readable in narrow views.

Hover or keyboard focus SHALL preview the description. A user SHALL be able to move the pointer onto the preview without dismissing it. Click, tap, or keyboard activation SHALL keep the description open. Repeated activation, Escape, or an outside click or tap SHALL dismiss it until a fresh interaction. Escape SHALL preserve focus on the trigger or return it there from the description. Opening another graph's description SHALL close the previous one. The button SHALL have an accessible name identifying the graph and expose its expanded state and association with the description.

Showing or hiding the description SHALL preserve the applied chart state, URL and plotted data. A panel body refresh SHALL preserve the header and its open description. The configured text SHALL be available when chart data or the agent is unavailable.
When the trigger leaves the viewport, a pinned description SHALL become hidden and resume when the trigger returns, provided it has not been dismissed. If focus was in the description when it becomes hidden, focus SHALL return to the trigger without scrolling the page.

Each named series SHALL use its configured `color_hex` within its graph when supplied. Otherwise it SHALL use the fixed repeating palette at its position in the full configured list, including positions occupied by hidden, overridden, or empty series. Its line and translucent gradient, column, legend marker, and tooltip marker SHALL use the same base color. Different graphs MAY use different overrides for the same series. The effective color SHALL persist through refresh, visibility changes, zoom, and history navigation. Dynamic category colors SHALL continue to follow the existing automatic assignment.

The dashboard SHALL retain the light warm theme, at most two panels per row, and one panel per row on narrow screens. The frontend SHALL serve all assets itself and start even when the agent is unreachable.

#### Scenario: Dashboard renders all configured panels
- **WHEN** the graphs config defines three graphs and the browser opens the dashboard root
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

### Requirement: Server-side metric retrieval from the agent
The dashboard SHALL query the read-only agent server-side with the effective panel bounds and verified source ID. A named-series panel SHALL fetch once per required series. A dynamic panel SHALL request its full family window once and fetch smaller windows only following a verified dynamic history size refusal. The web frontend SHALL calculate display intervals from verified original readings. The dashboard SHALL discover and verify its source without reading any metric history on entry. All subsequent reads SHALL use the verified source of that document. A standalone chart SHALL request its own history on entry. The frontend SHALL verify source ownership of successful responses before using the points. Browser requests SHALL stay on the dashboard origin.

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
The dashboard SHALL refresh only panels in expanded categories and the independent source and connectivity status using the URL-selected cadence or configured default without reloading the page during ordinary refresh for an established source. Source establishment and source transitions SHALL follow the source-aware view requirements. The dashboard SHALL offer Off, 5s, 10s, 30s, 1m, 5m and custom whole minute or hour intervals from one minute to 24 hours. An absent or invalid URL cadence SHALL use the configured interval, which defaults to five seconds when omitted. Cadence changes SHALL replace URL history. Choosing **Custom period** SHALL set **Auto-refresh** to **Off** and pause panel and banner polling before Apply.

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
- **THEN** all recurring panel, banner, and source polling stop and **Refresh** triggers manual revalidation of the source and current open panels, or of the single chart on a standalone page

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

### Requirement: Visible data freshness
The dashboard SHALL derive the local update timestamp from the oldest last success among displayed panels, excluding collapsed categories. With no displayed panels it SHALL show no successful time. Opening a cached result SHALL preserve its original timestamp. Failed requests SHALL NOT advance the last successful update indicator.

#### Scenario: Paused data
- **WHEN** polling is paused
- **THEN** the last successful timestamp stays visible

### Requirement: Independent dashboard legend disclosure

With scripting enabled, each dashboard panel with legend entries SHALL start with its entries collapsed. The control SHALL span the divider below the plot and display only a centered downward chevron between two thin rules, with no visible label, count or palette, including during filtering. Activation SHALL reveal the table inline and point the chevron up. A second activation SHALL close only that panel's legend. A standalone chart SHALL always show its legend entries without the divider or control. A panel without legend entries SHALL reserve no legend space.

The control SHALL support pointer, touch, Enter and Space, provide a panel-specific accessible name and expansion state, and exclude collapsed rows from keyboard navigation. Disclosure SHALL NOT change plot data, inspection, selections, chart links, URLs or history, or request data. Each panel SHALL retain its disclosure state for the loaded dashboard through polling, manual refresh, range changes, series selection, local and fetched zoom and Reset. Panel replacement SHALL preserve keyboard focus on a surviving control or series without moving focus from elsewhere.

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

- **WHEN** the operator opens a legend with Enter and closes it with Space or activates its divider by touch
- **THEN** the control reports the correct state, closed entries cannot receive keyboard focus and plot inspection still works without opening the legend
- **AND** toggling alone creates no data request or navigation

#### Scenario: Standalone investigation

- **WHEN** a filtered panel with a collapsed legend opens in a separate tab or an operator uses a direct standalone link
- **THEN** the standalone page shows the full legend without a disclosure control, including after refresh or zoom, and leaves the dashboard unchanged

#### Scenario: Empty or unavailable series

- **WHEN** no legend entries exist or an active filter leaves no visible observations
- **THEN** no empty divider appears for an absent legend and existing messages, warnings and any Show all series action remain available outside the collapsible content
