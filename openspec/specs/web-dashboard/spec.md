## Purpose

Defines how a standalone web frontend lists configured agents and uses their read-only APIs to show live dashboards and charts, including refresh behavior and degraded states.

## Requirements

### Requirement: Chart peak headroom
The vertical chart domain SHALL reserve at least eight percent of the observed value span above the highest visible reading before rounding its upper bound to a human-friendly tick. A flat series SHALL retain a readable expanded domain. Summary values SHALL reflect the observations.

#### Scenario: Peak coincides with a rounded tick
- **WHEN** a chart contains values from 1 to 2
- **THEN** its upper tick is above 2 and its reported maximum remains 2

### Requirement: Decimal chart summaries and range mean
Tooltip and legend values SHALL display large numbers in full decimal notation. For recorded metric values, the current, minimum, maximum and tooltip displays SHALL retain their existing precision unless an explicit presentation precision applies. Y-axis captions SHALL use the existing display by default and MAY use the explicitly selected per-panel compact view. Caption formatting SHALL NOT alter metric values, axis domains or summary arithmetic. Each visible named series or dynamic category with readings SHALL show its minimum, maximum and arithmetic mean over its own observations within the effective panel range, before display averaging. A named rate series SHALL use valid unrounded rates from pairs inside that range. A stacked series SHALL use its individual values, independent of the other layers. A measured zero SHALL count. A named series with no usable observations SHALL have no numeric range statistics. The effective range SHALL use the active dashboard zoom first, then a valid panel override, then the dashboard selection. Means SHALL display two decimal places by default. An explicit presentation precision SHALL apply to readings, means and threshold captions. Halfway values SHALL round away from zero. Out-of-range readings and missing observations SHALL NOT contribute.

#### Scenario: Large current value
- **WHEN** a visible series has a current value of 1809010
- **THEN** the legend shows 1809010 in decimal notation

#### Scenario: Mean across a selected period
- **WHEN** the selected window contains readings 1, 1 and 2 for a series or category
- **THEN** its legend shows mean 1.33 on the initial render and after browser-local redraws covering the same readings

#### Scenario: Compact captions preserve full readings
- **WHEN** compact mode displays a tick for 12000 as 12K
- **THEN** a sample of 12000 retains its existing full decimal tooltip and legend formatting, with unchanged numeric domain and original sample positions

#### Scenario: Named wait counts in one stack
- **WHEN** a selected range contains CPU readings of 0, 2 and 1 and Lock readings of 8 and 4 with one missing observation
- **THEN** CPU shows a minimum of 0, a maximum of 2 and a mean of 1.00
- **AND** Lock shows a minimum of 4, a maximum of 8 and a mean of 6.00

#### Scenario: Rates with a reset and a constant counter
- **WHEN** over the selected period a transaction series has valid rates of 20, 5 and 0 per second followed by a reset and a second series has only valid rates of zero
- **THEN** the first series has no current rate and shows a minimum of 0.00/s, a maximum of 20.00/s and a mean of 8.33/s
- **AND** the second series shows 0.00/s for its current value and all three statistics

#### Scenario: Zoom and refresh with several selected series
- **WHEN** an operator narrows a chart with multiple named series to exclude an earlier peak
- **THEN** the dashboard and standalone legends use only the new range for each series' minimum, maximum and mean on local redraw, refresh and a fetched view of the same bounds
- **AND** hidden named series and those with no usable points display no numeric statistics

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

The dashboard SHALL render each declared or populated category once as a full-width flat warm gray disclosure row with fine horizontal rules, a left chevron, plain text name, visible keyboard focus and no graph count or accent stripe. The open row SHALL use a downward chevron. The closed row SHALL use a rightward chevron. The entire row SHALL toggle its own panels with pointer, touch, Enter or Space and expose its state to assistive technology. Collapsed controls SHALL be outside the tab order. Default SHALL appear first among categories when declared or populated. Other declared categories SHALL follow in declaration order, then remaining categories in order of first use. Panels within a category SHALL keep file order. Each SHALL retain the responsive two-column grid with one column on narrow screens.

Panels configured with `category: false` SHALL appear once in file order in a responsive grid above Default and all other categories, without a category name, disclosure or extra heading. This grid SHALL share the dashboard layout for charts and full-width tables. It SHALL be absent when empty. Category toggles and **Show All** or **Hide All** SHALL leave these panels visible. With no declared or populated categories the dashboard SHALL omit the bulk control.

The dashboard SHALL start every document with all categories collapsed. Expansion SHALL leave the URL and history unchanged. With at least one category there SHALL be one icon button directly before Refresh. Its accessible name and hint SHALL indicate Show All when any category is closed and Hide All when every category is open. The chevrons SHALL reflect the available action. The standalone view SHALL have Refresh without category controls.

#### Scenario: Nonadjacent categories
- **WHEN** file entries in order are A in Sessions, B in Waits, C without a category and D in Sessions
- **THEN** Default, Sessions and Waits appear in that order, all closed
- **AND** opening Sessions shows A followed by D

#### Scenario: All assigned or no graphs
- **WHEN** no categories are declared and all graphs belong to named categories other than Default
- **THEN** Default is absent
- **AND** when no graphs are configured there are neither category rows nor a bulk control

#### Scenario: Legacy file
- **WHEN** no categories are declared and all graphs in a nonempty file omit category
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
- **WHEN** no categories are declared and every panel specifies `category: false`
- **THEN** the dashboard displays all panels without a section row or bulk control

#### Scenario: Declared and inferred rows
- **WHEN** a file declares Workload, Activity and I/O and graphs belong to WAL, Workload and Default
- **THEN** Default, Workload, Activity, I/O and WAL appear once each, initially closed
- **AND** opening Activity displays "No graphs configured." without creating a panel or requesting readings

#### Scenario: Empty categories only
- **WHEN** a file declares Activity and Queries with no graphs
- **THEN** both rows respond to keyboard and pointer input and participate in Show All and Hide All
- **AND** the standalone view has no category controls

#### Scenario: Offline report
- **WHEN** the viewer exports a dashboard with an empty declared section open
- **THEN** the offline report preserves the section order, expansion and empty message without adding data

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
The dashboard SHALL query the read-only agent server-side with the effective panel bounds and verified source ID. A named-series panel SHALL fetch once per required series. A dynamic panel SHALL request its full family window and any configured reset family on demand, with at most one request per family for that window. It SHALL fetch smaller windows only following a verified dynamic history size refusal for a required family. The web frontend SHALL calculate display intervals from verified original readings. The dashboard SHALL discover and verify its source without reading any metric history while serving the initial dashboard HTML. After successful source verification the browser SHALL request the ungrouped panels from the frontend on initialization. All subsequent reads SHALL use the verified source of that document. A standalone chart SHALL request its own history on entry. The frontend SHALL verify source ownership of successful responses before using the points. Browser requests SHALL stay on the dashboard origin.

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

### Requirement: Panel no-data state

A panel with no readings in its effective interval SHALL identify the interval with a centered message on a horizontal grid, with no dashed box. It SHALL show the normal time ticks for its own bounds, including browser timezone and long-range formatting. It SHALL omit numerical Y labels, plotted data, threshold lines, inspection targets and data gestures while empty. A successful empty named result SHALL preserve configured legend entries with unavailable statistics shown as dashes. Other panels SHALL remain available.

#### Scenario: Metric without data
- **WHEN** a single named metric has no observations within its effective range
- **THEN** the message identifies the selected window and the normal time axis spans that window
- **AND** the legend shows its name and color with dashes for Current, Min, Max and Mean
- **AND** an actual zero reading is displayed as a measured value when available

#### Scenario: Local redraw and server response
- **WHEN** a fixed range, panel override, filter or zoom leaves a named or dynamic chart without drawable observations
- **THEN** the empty grid and time axis match the effective selection whether derived locally or fetched
- **AND** a rate with no valid pair follows the same rule

#### Scenario: Family with no known entries
- **WHEN** no series are known for an empty dynamic family
- **THEN** no series names or statistical values are fabricated
- **AND** any applicable filter recovery action stays available

### Requirement: Backend connectivity state and automatic recovery
When the agent cannot be reached, the system SHALL keep serving the dashboard and show a visible error. Recovery SHALL verify the source before resuming data display. Recovery for an established, unchanged source SHALL occur without a frontend restart or page reload. Initial source establishment or a source transition can reload the view as required by the source-aware view rules.

#### Scenario: Agent stops mid-session
- **WHEN** the dashboard is open and the agent process is stopped
- **THEN** the page shows a visible backend-unreachable indication at the next refresh

#### Scenario: Automatic recovery after agent restart
- **WHEN** the agent becomes reachable again with the same source
- **THEN** panels resume showing current data and the indication clears without restarting or reloading an already established view

### Requirement: Chart presentation and inspection
Named-series graphs in standard mode and dynamic family graphs configured for lines SHALL render smooth lines with translucent gradient fills. Dashed size guides in Badger Disk Usage SHALL have no area fill. Each fill SHALL follow its series' line within each continuous run. Charts SHALL use rounded value ticks and a horizontal grid. Legend chips SHALL retain each series' identity and color. In raw mode a pointer over the plot SHALL reveal the nearest plotted sample timestamp with a crosshair and list the visible readings recorded at that exact timestamp. In interval mode inspection SHALL identify the interval under the pointer, label each displayed value with the series' interval statistic (mean by default, max for Housekeeping Duration and sum for Housekeeping Space Reclaimed) and show the interval's start and end in browser-local time with UTC fallback. The accessible description SHALL distinguish an interval statistic from a raw timestamp and reading. An empty interval SHALL offer no observed values. The chart SHALL highlight the matching legend entries. A single reading SHALL use the existing series and value format. Readings SHALL remain accessible to assistive technology.

On the dashboard and standalone chart, hovering over an inspectable sample or interval SHALL show a horizontal guide across the plotting area at the pointer's actual height. The guide SHALL match the vertical guide's color, stroke width and dash pattern. The vertical guide SHALL align with the sample timestamp or interval midpoint. Both guides SHALL end at the plot boundaries and clear when the pointer leaves plot inspection, enters an empty interval or begins drag zoom. Both guides SHALL use the current plot geometry after resize, refresh and redraw. The guides SHALL allow the existing inspection of readings and configured thresholds.

When a graph sets `transparency`, the percentage SHALL set the opacity of its plotted line strokes, solid column and stack fills, and sample marks, using each series' configured or palette color. This applies to named lines, single and adjacent named columns, named stacked columns, named stacked areas, dynamic lines, dynamic stacked areas, and dynamic stacked columns. Line fills SHALL fade from their series color to zero opacity at the baseline. Their default peak opacity SHALL be 18% for one visible series or 9% for several. A configured `transparency` percentage SHALL multiply that peak opacity. At `0`, the data marks SHALL remain invisible during inspection. Axes, grid, crosshair, controls, legend, tooltip, and reported readings SHALL retain their normal presentation. Column highlighting SHALL respect an explicit opacity, and a graph with the field omitted SHALL use 100% opacity on stacked areas and retain other chart types' existing appearance at rest and during inspection. Opacity SHALL be consistent on the dashboard and in the standalone chart across refresh, selection changes, and local or fetched redraws.

For a graph with columns and `transparency: 100`, the frontend SHALL keep the panel background and grid from showing through sustained bands of densely spaced marks at both raw and interval resolution. The interior of a solid band of one series SHALL show its base color at the rendered screen scale. Neighboring painted segments that share a screen pixel SHALL composite without the chart background in their shared interior. A spacing gap of less than one physical display pixel between the painted edges of adjacent columns SHALL qualify for dense paint even when both columns are individually wider than a pixel. The frontend SHALL keep distinct columns and spacing visible where the display can resolve them. Gaps with enough screen space to be seen SHALL reveal the background and grid. This treatment SHALL apply to paint only and preserve each plotted observation, its position, its series, its height, and its inspection at both resolutions. It SHALL follow resizing, refresh, series visibility changes and both local and fetched zoom on the dashboard and standalone chart. Configured threshold lines and the hover crosshair SHALL continue to paint above the data.

#### Scenario: Move vertically within one sample
- **WHEN** the pointer moves straight up or down between two visible series within one sample time
- **THEN** the horizontal dashed guide moves across the plot at the pointer level
- **AND** the vertical guide and the measured values in the tooltip stay at the inspected sample

#### Scenario: Leave the inspection area
- **WHEN** the pointer moves to an empty interval, onto an axis or legend, or out of the chart
- **THEN** both guides disappear
- **AND** scrolling from the portion of a scrollable tooltip outside the plot keeps its readings available and the guides hidden

#### Scenario: Start a drag at a threshold
- **WHEN** the pointer inspects a sample at a configured threshold and starts a drag
- **THEN** hover can show readings and threshold details together before the drag
- **AND** both guides clear during selection and follow the zoomed plot when inspection resumes

#### Scenario: Resize or refresh a chart with the pointer still inside
- **WHEN** resize or refresh leaves a stationary pointer over an inspectable part of a chart
- **THEN** the horizontal guide stays at the pointer level and spans the current plot width, and the vertical guide aligns to the time selected by the current plot

#### Scenario: Dense window
- **WHEN** a panel displays 360 samples
- **THEN** its raw curve is continuous without per-sample dots and the operator can inspect an individual reading

#### Scenario: Refresh during inspection
- **WHEN** a successful refresh arrives with the pointer stationary inside the plot
- **THEN** the chart updates and inspection continues at the pointer without a flash

#### Scenario: Several selected readings share one timestamp
- **WHEN** several visible series have plotted readings at the timestamp under the pointer
- **THEN** one tooltip lists those readings in legend order with their series colors
- **AND** the highlighted entries update when the viewer filters series or hovers at a different timestamp

#### Scenario: Empty series
- **WHEN** an earlier configured series has no points
- **THEN** the remaining lines retain their configured palette positions and the legend identifies the empty series

#### Scenario: Collection begins late in the display window
- **WHEN** the earliest raw sample is in the latter half of the one-hour window and the chart fits the drawing limits
- **THEN** the chart identifies the leading interval without readings, plots observations at their actual times, and keeps the current value easy to distinguish from the minimum and maximum

#### Scenario: Graph-local column intensity
- **WHEN** two graphs show the same series in columns and only one sets `transparency: 100`
- **THEN** that graph shows fully opaque columns in their base colors and the other retains its standard 70% opacity at rest and 100% opacity while inspected

#### Scenario: Wide and narrow columns use the same solid color
- **WHEN** a graph with `transparency: 100` shows a continuous band of Lock readings in columns narrower than a display pixel, either from original readings or interval means
- **THEN** an interior portion of the band paints in the Lock color across the horizontal grid and beside it
- **AND** after zooming so the spacing is visible, the Lock columns appear individually in the same color

#### Scenario: Drag zoom leaves a gap smaller than a pixel

- **WHEN** an operator drags to a 24-minute window of two-second readings on a wide opaque column chart, with column centers roughly 2.4 display pixels apart and spacing between their edges below one display pixel
- **THEN** the Lock band covers the grid in its occupied interior, including between neighboring columns that cannot be clearly separated at that width
- **AND** this holds when the zoom reuses raw readings and when it fetches a raw selection from an averaged view
- **AND** a closer zoom exposes individually spaced columns when their gaps fit the display

#### Scenario: Occupied and unoccupied parts of a dense stack
- **WHEN** a dense column view with `transparency: 100` contains a stretch with no Lock segment and a separate interval with no readings
- **THEN** that stretch shows the other recorded segments up to their total and the empty interval shows the grid and background
- **AND** inspection distinguishes a recorded zero from an absent series and preserves the displayed timestamps or interval bounds

#### Scenario: Fully transparent data remains inspectable
- **WHEN** a graph with readings sets `transparency: 0` and the operator inspects a timestamp
- **THEN** the data marks stay invisible while the crosshair, legend, and tooltip show the usual inspection and readings

#### Scenario: Partial opacity survives redrawing
- **WHEN** a graph sets `transparency: 50` and is opened on the dashboard or in a standalone chart
- **THEN** its line strokes, solid bar and stack fills, or sample marks render at 50% opacity through refresh and zoom
- **AND** a named or dynamic line gradient peaks at 4.5% with several visible series and 9% when only one is visible

#### Scenario: Inspect an interval

- **WHEN** a user inspects a ten-second averaged interval on a dashboard or standalone chart
- **THEN** the tooltip and accessible chart information identify both interval bounds and the observed means in the series' colors and units
- **AND** a source reading can be inspected at its individual timestamp when the user zooms to raw detail

### Requirement: Browser-local chart time
The dashboard SHALL display axis labels and inspected sample times in the viewing browser’s timezone on initial load and after panel replacement. The tooltip SHALL show the local calendar date and identify the time zone or offset. Server-rendered fallback text SHALL remain UTC.

#### Scenario: Midnight in Moscow
- **WHEN** a Moscow viewer inspects the sample at 2026-10-20T21:00:00Z
- **THEN** the tooltip shows October 21 at 00:00:00 and the corresponding tick shows 00:00

#### Scenario: Viewers share a URL
- **WHEN** UTC and Kolkata viewers open the same dashboard and it refreshes
- **THEN** their respective labels and tooltips keep the correct zero and five-and-a-half-hour offsets

#### Scenario: Daylight saving transition
- **WHEN** a window spans a daylight saving transition
- **THEN** each timestamp uses the offset applicable at its own instant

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

### Requirement: Dense and long-range chart display
For every dashboard or standalone time-series panel the web frontend SHALL choose raw or interval detail automatically for the effective inclusive bounds and current visibility. This SHALL apply to named lines, single and adjacent columns, named stacked columns, named stacked areas, dynamic lines, dynamic stacked areas and dynamic stacked columns. The raw limits SHALL be 3,000 distinct time positions and 48,000 observed values per panel. Named series SHALL share the union of visible sample times. Dynamic series SHALL share the source snapshot times, including successful empty snapshots. Each present visible value, including zero, counts once. Hidden values and absent readings SHALL consume no value slots.

A nonempty valid range within both inclusive limits SHALL retain every original value at its recorded time. Crossing either limit SHALL use interval means within both limits except for Housekeeping Duration and Housekeeping Space Reclaimed, which preserve maxima and sums respectively. Stacked areas MAY smooth the displayed profile at that resolution as defined below. The chart type, series identities, colors, order or dynamic ranking, threshold lines and opacity settings SHALL apply at both resolutions. The axis SHALL fit the displayed values or visible stack totals with the usual baseline, headroom and thresholds. Range legends SHALL use original observations over the effective window. Windows of twelve hours or longer SHALL include the local calendar date on axis labels. A range with more than 48,000 distinct visible identities with readings, even after combining all times, SHALL offer a selection-size message and usable series controls.

#### Scenario: The original three-hour wait chart fits

- **WHEN** a three-hour Wait Event Types panel contains 1,080 ten-second timestamps with three readings per timestamp and Lock alternating between zero and one
- **THEN** the panel draws the original 1,080 time positions with all 3,240 values available for inspection

#### Scenario: Full day of second-resolution readings

- **WHEN** a viewer selects a full day containing 86,400 readings on an ordinary named line
- **THEN** the line plots interval means across the day within both limits with date-aware ticks and interval inspection, and its range legend uses all original readings

#### Scenario: Exact limits and the first extra timestamp

- **WHEN** 16 visible series each have one reading at the same 3,000 timestamps
- **THEN** all 48,000 readings are drawn raw
- **AND** a single ordinary visible series with 3,001 distinct timestamps selects interval means even though it contains only 3,001 values

#### Scenario: First extra value at an existing time

- **WHEN** a seventeenth visible series adds one reading at an existing time to the 3,000-timestamp, 48,000-value panel
- **THEN** the 48,001 values select interval means even though the timestamp count is still 3,000
- **AND** hiding the added series restores raw resolution

#### Scenario: Uneven cadence across named series

- **WHEN** two named series have 1,600 readings each at disjoint times, or share all 1,600 timestamps
- **THEN** the disjoint selection averages 3,200 time positions and the synchronous selection draws all originals at 1,600 positions

### Requirement: Interval means on time-series charts
In interval mode the web frontend SHALL divide the selected period into consecutive equal-duration intervals shared by all visible series, with a final interval clipped to the selection. It SHALL choose a width that fits both the time-position and plotted-value limits, and widen it when needed. On fixed bounds the same input SHALL produce the same intervals. Every original observation SHALL contribute to exactly one interval. An observation on an internal boundary SHALL belong to the following interval and one at the inclusive selection end SHALL belong to the last interval.

For each series or category the base interval value SHALL be the arithmetic mean of its own recorded values in that interval, including measured zeros, except that Housekeeping Duration SHALL use the maximum and Housekeeping Space Reclaimed SHALL sum observed reductions for each reason. Missing series or snapshots SHALL NOT insert a zero or disqualify observations from their peers. A rate graph SHALL average valid calculated rates. A delta graph SHALL sum valid increases and flag incomplete coverage. Untransformed counter graphs SHALL average cumulative readings in their original displayed unit. The data marks and inspection SHALL use those per-series values and interval bounds alongside configured threshold inspection, subject to the stacked area display filter. Each occupied interval SHALL have one base line, column or stack value per observed visible series. A wholly unobserved interval SHALL remain a gap. Lines SHALL NOT interpolate across missing series intervals. Areas SHALL join adjacent occupied interval centers linearly. In the base profile a missing layer SHALL taper to zero thickness without adding a reading. A stack SHALL NOT bridge a wholly unobserved interval. Range statistics SHALL weight original observations independently of interval sizes and sample counts.

#### Scenario: Six hours of five-second collection

- **WHEN** three synchronous series have 4,320 timestamps from the start of a six-hour window through five seconds before its end
- **THEN** ten-second intervals draw 2,160 positions, each averaging two readings per series, for 6,480 visible values
- **AND** zooming to a fifteen-minute selection containing 180 timestamps shows those original 540 readings at their recorded times

#### Scenario: Missing values and explicit zeros

- **WHEN** an interval contains CPU values 0, 2 and 4 and IO is absent, zero and 8 at the same three times
- **THEN** a named stacked column contains a CPU segment of 2 and an IO segment of 4, with a total height of 6
- **AND** a following interval with no observations is a gap, while an observed all-zero interval has an inspectable zero

#### Scenario: Different numbers of readings

- **WHEN** one interval contains three readings of 2 and another contains one reading of 10
- **THEN** the plot shows means of 2 and 10 and the range legend shows a mean of 4

#### Scenario: Exact window and interval boundaries

- **WHEN** an averaged view contains a series with readings of 1 at the selected start, 5 at the boundary between two intervals and 9 at the selected end
- **THEN** the first interval has a mean of 1 and the second a mean of 7, including the end sample once

#### Scenario: Independent value budget

- **WHEN** the initial grid fits the time-position limit and contains more than 48,000 occupied series-interval pairs
- **THEN** wider common intervals reduce the plotted values to at most 48,000, and the resulting means reflect original sample counts across merged intervals

#### Scenario: Summarize housekeeping events

- **WHEN** an interval includes checks lasting 2 and 6 ms and recorded reductions of 2 and 6 MiB for age
- **THEN** show and identify a maximum of 6 ms and a sum of 8 MiB in interval inspection and accessible labels
- **AND** retain the original sample statistics in the legend

### Requirement: Visible data freshness
The dashboard SHALL derive the local update timestamp from the oldest last success among displayed panels, excluding collapsed categories. With no displayed panels it SHALL show no successful time. Opening a cached result SHALL preserve its original timestamp. Failed requests SHALL NOT advance the last successful update indicator.

#### Scenario: Paused data
- **WHEN** polling is paused
- **THEN** the last successful timestamp stays visible

### Requirement: Panel-local drag zoom
A desktop mouse drag starting inside a chart plot SHALL select a fixed sub-period. On the dashboard it SHALL initiate shared zoom. On a standalone chart it SHALL remain local to that chart. Each displayed chart SHALL independently reuse loaded original samples without a request when every visible series has explicit complete coverage of the selected inclusive period. Completeness SHALL identify the interval for which all original samples were loaded; the first and last sample timestamps alone SHALL NOT establish it. Summarized intervals SHALL NOT establish original coverage. If any visible series lacks verified complete originals for the selected bounds, including when only interval summaries are available, the panel SHALL fetch the exact inclusive period through the existing frontend path.

Each local or fetched zoom SHALL re-evaluate both drawing limits on the original data in its own selected bounds. A selection within both limits SHALL use raw timestamp and value inspection. A still-dense selection SHALL compute the applicable means, maxima or sums from its own original observations at the appropriate interval width. The scale SHALL fit the displayed values and the legend SHALL use original measurements. A completely covered period with zero readings SHALL show the usual no-data state without fetching. A local redraw SHALL preserve the last successful fetch timestamp. Reset SHALL restore the original range and fetch it unless a dynamic panel can restore a fixed period from complete verified original coverage. Manual and automatic refresh SHALL continue retrieving data for the currently selected bounds.

While a drag is active the selection SHALL extend from its fixed starting point to the current horizontal pointer position, limited to the left and right edges of the plot. Vertical movement SHALL have no effect. The endpoint SHALL follow the pointer again as soon as its horizontal position returns within the plot. Releasing the mouse button anywhere during a valid drag SHALL apply the indicated period once. A release beyond an edge SHALL use the exact start or end of the displayed time range.

The selected bounds SHALL persist in the URL and browser history. The underlying panel selections and series visibility SHALL remain intact. Selections narrower than eight horizontal screen pixels within the plot, cancelled gestures and gestures starting outside the plot SHALL leave the view unchanged. Escape SHALL cancel an active drag. A refresh SHALL NOT replace the plot during a gesture, and a superseded response SHALL NOT overwrite a completed local zoom.

#### Scenario: Precise drill-down
- **WHEN** a viewer drags over five minutes within a day of second-resolution readings
- **THEN** that panel renders the selected five-minute fixed period with all approximately 300 readings and its re-fitted vertical scale

#### Scenario: Complete hour reused without polling
- **WHEN** polling is paused and a viewer selects five minutes within an hour for which all visible series have complete original samples
- **THEN** that panel redraws without making any network requests of its own, the same scale and summaries as rendering those original samples for the selected bounds, and hover identifies the original sample time and value
- **AND** the selected bounds create one history entry while underlying range preferences and series selections remain intact

#### Scenario: Incomplete visible series
- **WHEN** any visible series offers only interval summaries or has partial, unknown, missing or invalid original coverage for the selection
- **THEN** the panel fetches the selected period instead of inventing missing observations or mixing local and fetched series

#### Scenario: Covered empty period
- **WHEN** every visible series has complete coverage of the selected period but none has a reading in it
- **THEN** the panel shows the usual no-data state without a request and retains the last successful fetch timestamp

#### Scenario: Repeated local zoom
- **WHEN** a viewer makes another valid selection inside the original loaded coverage without an intervening fetch
- **THEN** the panel can reuse that source response again and includes only the original observations within the new inclusive bounds

#### Scenario: Inclusive original readings
- **WHEN** a complete selection contains readings exactly at its bounds, including sub-millisecond timestamps or multiple readings at one instant
- **THEN** local rendering retains those original readings and computes summaries without rounding timestamp comparisons to milliseconds

#### Scenario: Reset and history
- **WHEN** the viewer resets a zoomed standalone panel
- **THEN** the panel returns to its prior range at the appropriate detail, evaluating a restored rolling range at the new request time, and Back can restore the zoomed period
- **AND** a dynamic panel can restore a fixed period locally when its complete original snapshots still cover those bounds

#### Scenario: Refresh after local zoom
- **WHEN** a manual or scheduled refresh follows a local zoom
- **THEN** the panel fetches the selected fixed bounds and a successful response updates its observations and successful fetch timestamp normally
- **AND** the local redraw itself did not advance that timestamp

#### Scenario: Zoom while refreshing
- **WHEN** a zoomed panel refreshes in a non-UTC browser
- **THEN** it retains fixed bounds, correct local-time labels and hover inspection

#### Scenario: Superseded response
- **WHEN** a viewer completes an eligible local zoom while an older panel request is interrupted
- **THEN** the older response cannot replace the zoomed chart or cause an additional immediate fetch

#### Scenario: Select through the final instant
- **WHEN** a viewer starts a drag inside a dashboard plot, moves beyond its right edge and holds the button
- **THEN** the selection remains visible up to that edge without changing the period or URL
- **AND** releasing there after selecting at least eight pixels zooms the dashboard through the exact end of the originating plot

#### Scenario: Select from the first instant
- **WHEN** a viewer drags left by at least eight pixels inside a standalone plot and releases past its left edge
- **THEN** the chart alone zooms from its exact displayed start to the instant where the drag began

#### Scenario: Return from the edge
- **WHEN** a viewer drags beyond an edge, moves back horizontally over the time range and releases above or below the plot with a valid selection
- **THEN** the endpoint follows the returning pointer and the applied period ends at the selected horizontal position on that side of the starting point

#### Scenario: Cancelled gesture
- **WHEN** the viewer presses Escape before release, starts outside the plot or selects fewer than eight pixels within the plot even after moving far beyond an edge
- **THEN** no selection remains after release and the panel, URL and history remain unchanged

#### Scenario: Wide, narrower and raw on the same graph

- **WHEN** an operator with refresh Off selects successively smaller periods of a dense chart, then resets it
- **THEN** each still-dense selection uses interval summaries, the first selection within both limits shows every original timestamp and value, and Reset fetches the prior range at its own resolution
- **AND** selection, source, chart type and paused polling are preserved on the dashboard and in the standalone view

#### Scenario: Zoom with disk guides

- **WHEN** the browser has complete original Badger Disk Usage readings and size guides for a narrower selection
- **THEN** zoom locally and preserve the dashed lines, series colors and gaps between launches

### Requirement: Series visibility selection
On panels configured with multiple named metric series, a plain legend-chip click SHALL isolate that series, and Ctrl or Cmd click SHALL toggle its visibility. Clicking the sole visible series SHALL restore all series. Hidden series SHALL remain as dimmed readable controls. Selection SHALL persist in the URL across refresh, sharing, history and zoom. Invalid selection SHALL show all series.

#### Scenario: Isolated metric
- **WHEN** the viewer isolates one metric
- **THEN** only that metric is fetched and drawn with its configured color, a fitted scale and its minimum, maximum and current value

#### Scenario: Multiple metrics
- **WHEN** the viewer modifier-clicks a hidden metric
- **THEN** that metric joins the visible set and only selected metrics are fetched

#### Scenario: Restore and recover
- **WHEN** All is selected, the last visible metric is removed or a URL contains an unknown metric
- **THEN** all configured metrics are shown

#### Scenario: Composed view
- **WHEN** a zoomed panel with a series selection refreshes in a non-UTC browser
- **THEN** it retains the selected metrics, colors, fixed bounds and local timestamps

### Requirement: Absolute calendar time selection
The dashboard SHALL provide labeled calendar and time inputs for the start and end of an absolute dashboard period, supporting one-second precision and displaying the browser timezone beside the inputs. Draft edits SHALL leave the applied charts and URL unchanged. A successful Apply SHALL record the resolved instants in the existing RFC 3339 `from` and `to` URL parameters, create one browser history entry, and immediately refresh inheriting panels. Outside dashboard zoom, overrides SHALL require no redraw. On exiting dashboard zoom, the dashboard SHALL also restore overridden panels to their individual periods. Existing panel overrides, series selections, panel zoom reset state, refresh cadence, and unrelated URL parameters SHALL be preserved. A fixed URL SHALL populate the inputs in the viewing browser's local time. Leaving a populated bound unchanged SHALL preserve its exact original instant, including fractional seconds.

If the absolute period form detects a change to the browser's IANA timezone while editing or applying a draft, it SHALL display the current browser timezone and inline reload guidance. It SHALL reject Apply until reload, even if the browser returns to the previous timezone. Rejected submissions SHALL preserve the applied range, URL, history, and charts and issue no requests.

#### Scenario: Incident in Moscow
- **WHEN** an operator in Europe/Moscow applies January 1, 2026 at 12:00:01 through January 3, 2026 at 14:00:02
- **THEN** inheriting panels request `2026-01-01T09:00:01Z` through `2026-01-03T11:00:02Z` and the URL identifies those same instants

#### Scenario: Shared link in another timezone
- **WHEN** a UTC viewer opens the Moscow incident link
- **THEN** the start and end inputs show January 1 at 09:00:01 and January 3 at 11:00:02 and the requested readings have the same bounds as the Moscow view

#### Scenario: Non-whole-hour timezone
- **WHEN** an operator in Asia/Kolkata applies January 1, 2026 at 12:00:01 through 13:00:02
- **THEN** inheriting panels request `2026-01-01T06:30:01Z` through `2026-01-01T07:30:02Z`

#### Scenario: Browser timezone changes while editing
- **WHEN** an operator enters a start in UTC and the browser switches to America/New_York before they finish entering the period
- **THEN** the form shows America/New_York and asks the operator to reload, and Apply preserves the current charts and URL without adding history or issuing requests
- **AND** switching back to UTC after the form detects the change still requires reload before applying

#### Scenario: Draft and panel overrides
- **WHEN** outside dashboard zoom the operator edits both calendar fields and then applies a valid period while another panel has its own range and series selection
- **THEN** draft editing issues no requests, Apply adds one history entry, and the overridden panel retains its range and series selection without a redraw caused by Apply

#### Scenario: Missing or non-increasing bounds
- **WHEN** either bound is missing, is not a valid calendar time, or resolves to an end instant at or before the start
- **THEN** an accessible message by the inputs identifies the invalid selection and the last applied range, charts, URL, and history remain unchanged with no request caused by the invalid submission

#### Scenario: Local time skipped by daylight saving
- **WHEN** an America/New_York operator enters March 8, 2026 at 02:30:00 for either bound
- **THEN** validation identifies that bound as a local time that does not exist in America/New_York and Apply leaves the current view and URL unchanged

#### Scenario: Repeated local time requires a choice
- **WHEN** an America/New_York operator enters November 1, 2026 at 01:30:00 for a new bound
- **THEN** that bound requires an explicit choice between `UTC-04:00` at `2026-11-01T05:30:00Z` and `UTC-05:00` at `2026-11-01T06:30:00Z` before Apply can succeed

#### Scenario: Period within the repeated hour
- **WHEN** the operator chooses the earlier occurrence of November 1, 2026 at 01:30:00 as the start and the later occurrence of 01:15:00 as the end in America/New_York
- **THEN** Apply succeeds with bounds `2026-11-01T05:30:00Z` and `2026-11-01T06:15:00Z` because ordering uses the chosen instants

#### Scenario: Half-hour daylight saving transition
- **WHEN** an Australia/Lord_Howe operator enters April 5, 2026 at 01:45:00 for a new bound
- **THEN** the occurrence choices distinguish `UTC+11:00` at `2026-04-04T14:45:00Z` and `UTC+10:30` at `2026-04-04T15:15:00Z`

#### Scenario: Reload and Back
- **WHEN** the operator switches from 1h to a fixed period, reloads, and navigates Back
- **THEN** reload restores the fixed period and populated local inputs, and Back restores the previous 1h selection

#### Scenario: Preserve a precise shared period
- **WHEN** a viewer opens a valid fixed URL with fractional-second bounds, leaves its populated local fields and occurrences unchanged, and applies the form
- **THEN** both requested bounds retain the exact original instants and fractional precision

#### Scenario: Restore an overlap occurrence from a link
- **WHEN** an America/New_York viewer opens a link whose start is `2026-11-01T06:30:00Z`
- **THEN** the start input shows November 1 at 01:30:00 with the `UTC-05:00` occurrence selected and an unchanged Apply preserves `2026-11-01T06:30:00Z`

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

### Requirement: Source ownership of all visible chart data
Every panel, legend, tooltip, freshness indication, and reusable local sample set SHALL belong to the verified source of the view. A verified conflict SHALL immediately invalidate the previous display, sample sets, gestures, and pending requests. Responses from an invalidated view SHALL be ignored even if a request could not be cancelled. Reestablishing a view after conflict SHALL use newly verified results. A failed refresh without a verified conflict SHALL preserve the attribution and last successful timestamp of any retained readings.

#### Scenario: View spans a switch from server1 to server2
- **WHEN** a server2 view covers time for which only server1 has readings
- **THEN** that portion has no server2 observations and no inferred zeros

#### Scenario: In-flight response from a previous source
- **WHEN** a source conflict occurs during a concurrent page load or a delayed fragment returns during a source transition
- **THEN** the result cannot mix source histories or attach old readings to the newly selected source

#### Scenario: Local zoom after a source transition
- **WHEN** a previous source has cached complete samples over the selected period
- **THEN** those samples cannot satisfy a zoom for the new source

### Requirement: Source-aware navigation and transitions
A verified view's URL and standalone links SHALL retain its source selector and existing investigation state. Shared links and history entries with an explicit source SHALL be validated on opening. A missing selector on entry SHALL discover the current source. Invalid or non-current explicit selectors SHALL show an explanatory state and a deliberate **Use current source** action before loading another source.

A live document opened without a source selector SHALL follow a verified source change on the next network interaction, replace the entire source context, and show a visible notice. Live following SHALL last for that document only. A fresh load of its source-bound URL, including history restoration, SHALL require the deliberate switch action on mismatch. The handoff SHALL preserve applicable range, series, refresh, and compact display preferences. Pausing automatic refresh SHALL stop periodic source checks. Local actions that use the already verified displayed source SHALL continue without network requests when otherwise eligible.

#### Scenario: Live view follows current source
- **WHEN** a live dashboard detects the agent has moved from A to B through refresh or a chart request
- **THEN** it clears A's results and reloads a coherent current-source view with a visible change notice and the existing view preferences

#### Scenario: Share or reopen an old chart link
- **WHEN** a dashboard link, native chart link, or history entry bound to A is opened while the agent reports B
- **THEN** the page shows the mismatch and retrieves B only after the viewer chooses **Use current source**

#### Scenario: Polling disabled through a source switch
- **WHEN** Auto-refresh is Off and the agent changes sources
- **THEN** the displayed source remains associated with its original data without background revalidation
- **AND** the next data request detects the change without enabling automatic refresh

### Requirement: Independent dynamic family lines

A family panel configured to use lines SHALL draw an independent series for each visible category observed in the verified range, restricted to the selected winners when ranked. A point SHALL use the category's own reading (valid calculated rate or delta when enabled, recorded value otherwise) at the snapshot timestamp or its observed mean (sum for deltas) at the display interval midpoint. The axis SHALL cover the displayed values including finite signed values and configured thresholds. Dynamic counters SHALL use their recorded units unless rates or deltas are enabled. For rates and deltas, only valid pairs supply readings for drawing, inspection and summaries. If nonempty snapshots span more than one base type, the panel SHALL explain the type change and keep the series legend available.

In raw mode a line SHALL connect adjacent successful snapshots only when both report the category. In interval mode it SHALL connect adjacent display intervals only when both contain observations of the category. An isolated reading SHALL have a visible mark at its plotted position. A measured zero SHALL be plotted and inspectable. A successful empty snapshot or an interval without observations SHALL supply no plot marks or reading targets. Inspection SHALL list the readings present in the hovered snapshot or interval. Category colors, range statistics from original readings and latest-successful-snapshot current values SHALL follow the existing family legend rules.

The selected mode SHALL apply on dashboard and standalone renders, after refresh, after local and fetched zoom, and after range and series changes. Local and fetched raw renders SHALL agree on category values, gaps and colors for the same verified window.

#### Scenario: Each line uses its own value
- **WHEN** a snapshot reports postgres at 10, application at 7 and monitoring at 3
- **THEN** the family line panel places three readings at 10, 7 and 3, and the same history can be displayed as a stacked column of height 20 in another panel

#### Scenario: A category is absent between readings
- **WHEN** monitoring reports 3 at T1, is absent at T2, and reports 3 at T3
- **THEN** T1 and T3 have isolated marks, the line and fill have a gap at T2, and inspection at T2 lists only the other observed categories

#### Scenario: Empty snapshot and measured zero
- **WHEN** a successful empty snapshot precedes a reading of zero and a newly discovered category
- **THEN** there are no marks or reading targets in the empty frame, the zero and new category are inspectable in the next frame, and the legend displays current values only for the categories present in that frame

#### Scenario: Signed readings and thresholds
- **WHEN** a line panel shows a finite negative gauge reading and a threshold above the displayed peaks
- **THEN** the plot includes both levels and exposes the recorded negative value in inspection

#### Scenario: Dense history and close zoom
- **WHEN** dense history containing explicit zeros and absent categories selects interval resolution
- **THEN** each line uses its own observed means, gaps remain for unobserved intervals, and zoom within the raw limits recovers the original values and gaps

#### Scenario: Same family in a separate chart view
- **WHEN** an operator isolates a category, zooms into a raw window and opens the native standalone link
- **THEN** both views show its independent line geometry and stable color for the same range and selection

### Requirement: Stacked dynamic family observations
Dynamic stacks SHALL use verified snapshots in the effective range. With rates or deltas enabled, only valid per-key results SHALL supply readings, including for means, rankings, summaries and inspection. An unranked legend SHALL still include original keys without a valid pair. At each timestamp sum only present visible readings. Stacked columns SHALL rank values in descending order from bottom to top, breaking ties by ascending exact UTF-8 key. Areas SHALL follow the configured inherited group order when enabled. Other areas SHALL use configured priorities from bottom to top followed by all remaining exact UTF-8 keys in ascending order. Missing priorities SHALL reserve no space. Hiding, restoring and changing values SHALL preserve the relative area order. In raw mode each successful empty snapshot SHALL end the area at zero thickness and supply no column. A recorded zero SHALL remain inspectable without a painted column segment or an area point marker. Inspection SHALL identify original timestamps and observations and distinguish any smoothed value.

In interval mode the stacked column SHALL rank visible categories by their separate observed means (sums for deltas) with the same tie rule. The area SHALL keep its raw layer order. It SHALL omit a category whose interval has no measurements from the base data. A wholly empty interval SHALL be a gap. Interval inspection SHALL report the bounds and category means or delta sums. In both modes the legend SHALL include every category observed in the verified range unless ranked, when it SHALL include exactly the selected winners. A category SHALL show a current value only if present in the latest successful snapshot, including a measured zero. Range statistics SHALL include explicit zeros and exclude absent measurements.

The stack SHALL support non-negative observations of one base type in the selected range. The panel SHALL explain a mixed observed base type, a negative visible sample or a non-finite observed or displayed stack total. It SHALL distinguish no snapshots, successful snapshots without categories, and no selected categories. Valid dense histories within the representable category count SHALL use the common interval rule.

#### Scenario: Counts determine each column's order
- **WHEN** a raw sample reports Lock equal to 10, IO equal to 5, and CPU equal to 3
- **THEN** its stacked column shows Lock at the bottom, IO next, and CPU at the top
- **AND** hovering within the painted Lock band identifies Lock and reports 10
- **AND** a later column orders its categories by its own readings and retains their colors

#### Scenario: Category disappears and returns
- **WHEN** a raw chart with default missing-member behavior shows Lock at 8 at T1, absent at T2 and at 4 at T3
- **THEN** its layer breaks at T2 and inspection offers its own measured values only at its observed times

#### Scenario: A lower layer disappears while the stack remains active
- **WHEN** a lower category disappears between two visible raw snapshots on a stacked area chart with default missing-member behavior
- **THEN** the lower category tapers to zero at the second snapshot and the other layers retain their own thicknesses
- **AND** inspection supplies no reading for the missing category at the second snapshot

#### Scenario: Empty snapshot is a gap and zero is inspectable
- **WHEN** a raw chart contains a successful empty snapshot followed by a snapshot with CPU equal to zero
- **THEN** the empty result has no observations, the measured zero remains inspectable without a painted column segment or area marker, and absent legend categories have no current value displayed

#### Scenario: Stable history through changing membership
- **WHEN** a family reorders rows, adds a category or stops returning one
- **THEN** previously observed categories keep their identities and colors, and they remain in the legend while their history is in range

#### Scenario: Wait categories on both sides of a band
- **WHEN** the `wait_activity` chart includes `Client` and `Lock` with `LWLock` between them
- **THEN** each category has a distinct color in its band and legend, and local zoom keeps those colors

#### Scenario: Signed sample or cumulative value
- **WHEN** a selected family contains a negative visible reading or contains non-negative cumulative counters with rates and deltas disabled
- **THEN** the panel explains the negative-value case and shows cumulative levels at raw or interval-mean resolution

#### Scenario: Range spans a base type change
- **WHEN** the selected range contains nonempty gauge and counter snapshots for the family
- **THEN** the panel explains the type change and a period with one observed base type renders normally

#### Scenario: Dense activity has changing membership
- **WHEN** a dynamic family with changing membership exceeds either drawing limit
- **THEN** the configured area or column graph uses common intervals, preserves category colors, and draws each category's observed mean within those bounds

#### Scenario: Composition spike with a constant total
- **WHEN** two visible categories have readings 0 and 10 at the first instant and 10 and 0 at the second, with both instants in the same averaged interval
- **THEN** the interval draws two mean layers of 5, and a raw zoom distinguishes the two original instants

#### Scenario: Category ranking within an interval
- **WHEN** two observed categories have equal interval means
- **THEN** columns break ties by ascending exact UTF-8 category key, areas keep their configured order and inspection identifies each category's own mean

#### Scenario: Latest snapshot has no reading for a category
- **WHEN** a category was observed earlier in the selected period and is absent from the latest successful snapshot
- **THEN** its legend entry displays the name, color, visibility control, and range statistics
- **AND** the enhanced legend table shows a dash in the Current cell
- **AND** the server-rendered fallback without scripting omits the current-value element and any placeholder

#### Scenario: Latest successful snapshot is empty
- **WHEN** the selected range ends on a successful empty snapshot after earlier observations
- **THEN** the legend retains the observed categories and their range statistics with no current values

### Requirement: Source-proven dynamic panel retrieval
A dynamic panel SHALL verify the selected family, requested bounds, snapshot validity and source proof before displaying data. On a verified history size refusal the frontend SHALL request smaller disjoint time windows covering the full selection when the range can be subdivided within the existing deadline. Every successful piece SHALL match the selected source and family, and each source observation SHALL contribute exactly once to the full-window result. Each response SHALL obey the agent's dynamic identity and payload limits. Categories from separately verified windows SHALL retain their distinct identities when the combined history contains more categories than fit in one response. The panel SHALL publish a newly assembled chart only after every piece passes validation.

A route failure, invalid payload, overload, unsplittable refusal or exhausted deadline SHALL produce the appropriate panel-local failure. A verified range-limit or busy response SHALL NOT mark the agent unreachable. Ordinary panels SHALL continue to render verified data for the current source. A verified source conflict SHALL invalidate all earlier data and follow the existing source transition rules. The frontend SHALL process at most two dynamic histories at once. Admission, child requests and assembly SHALL share the original timeout and cancellation.

#### Scenario: Old agent or invalid family response
- **WHEN** a dynamic route is unavailable or returns invalid snapshots while ordinary data proves the current source
- **THEN** the dynamic panel explains the data failure and ordinary panels remain usable

#### Scenario: Source conflict in a mixed dashboard
- **WHEN** dynamic or ordinary requests for A overlap a verified switch to B
- **THEN** the whole assembled view or outgoing display is invalidated and neither renderer presents A's readings under B

#### Scenario: Size refusal with valid subranges
- **WHEN** an initial verified family request exceeds the response size limit and the two subranges can both be verified
- **THEN** the single chart covers the full selection with the same values, interval boundaries, gaps and range legend as an equivalent full history
- **AND** readings on either side of the split and at both selected endpoints are each counted once

#### Scenario: Accepted shorter range
- **WHEN** a dynamic window could not be completely retrieved within the deadline and the operator selects a smaller range that can be verified
- **THEN** the affected panel draws that range at the resolution of its own data

#### Scenario: Category limit per response
- **WHEN** two verified subranges contain a total of 513 distinct categories, one reading at each of 513 different timestamps
- **THEN** the selected complete range can show all 513 original readings, each with its own category and recorded time

#### Scenario: Concurrent dynamic panels
- **WHEN** more dynamic panels need data than the frontend can process at once
- **THEN** admission waits within each existing timeout and releases capacity after completion or cancellation

#### Scenario: Later child fails

- **WHEN** a later subrange is busy, invalid, times out or has a verified source conflict after an earlier subrange succeeded
- **THEN** no partial result is shown as the selected window, admission is released and the corresponding panel or source-transition behavior applies

### Requirement: Dynamic series selection and investigation state
Dynamic legends SHALL support click-to-isolate and Ctrl/Cmd visibility toggles. The default and exclusion views SHALL show newly observed categories eligible for the view. Ranked graphs SHALL apply legend visibility after choosing the winners and fetch exact verified history for each new range. An explicit inclusion filter SHALL keep its exact identities when categories leave and reenter the range. Restore-all SHALL be available when an active filter leaves no visible observations. The filter SHALL remain scoped to its family and preserve exact UTF-8 identity in shared URLs, history and native chart links. An invalid, oversized or different-family filter SHALL restore all. An edit generating a request target larger than 8 KiB in the current view or native link SHALL keep its prior selection and show a sharing-size message. Restoring all SHALL be available.

Dynamic panels SHALL support existing range, calendar, refresh, Reset, browser history, standalone chart and compact-axis behavior. A local zoom SHALL use only complete original snapshots for the requested inclusive bounds and verified panel, family and source. Otherwise it SHALL fetch that period through the source-bound fragment path. The selected window SHALL use the same raw-or-interval decision as a server render. A raw local redraw SHALL preserve original snapshot membership, gap geometry, values, state and freshness. An interval representation alone SHALL require an exact source-bound fetch.

#### Scenario: Inclusion and exclusion on changing categories
- **WHEN** a category appears in an exclusion view or an explicitly included category is absent from a temporary range
- **THEN** the new unexcluded category appears and the included category's selection remains restorable when it returns

#### Scenario: Punctuation and family identity in a copied link
- **WHEN** a viewer shares a native chart link with a selection containing punctuation or non-ASCII keys
- **THEN** the independent view restores exactly those category identities and applies the filter only to its family

#### Scenario: Selection exceeds the shareable URL size
- **WHEN** adding a category to a dynamic filter would make either view URL exceed the request-target budget
- **THEN** the displayed and shareable selection stay the same, a size message is visible, and the viewer can reset the filter

#### Scenario: Paused local and fetched zoom
- **WHEN** the viewer zooms with refresh Off into complete source-bound snapshots or needs a range without complete reusable snapshots
- **THEN** the complete case redraws without a request, the other case fetches exact bounds, and both retain gaps and zero readings with polling still Off

#### Scenario: Shared controls through refresh and Back
- **WHEN** a dynamic panel changes range, refreshes, restores a history entry or opens in a separate chart tab
- **THEN** the verified source, category selection, bounds, and compact presentation are restored with the established source-aware behavior

### Requirement: Stacked named multi columns
A column panel for a named multi group SHALL render one column per original timestamp at raw resolution, or per occupied interval at averaged resolution. It SHALL place the present visible series from bottom to top in configured order. Its colored segments SHALL represent individual sampled values or, in interval mode, individual series means. A missing value SHALL contribute no segment. A measured zero SHALL remain inspectable and contribute to statistics, with no painted segment for a plotted zero. The axis SHALL include visible stack totals at the plotted resolution. The legend SHALL use original series statistics and inspection SHALL identify the displayed resolution.

A range within both drawing limits SHALL preserve all original timestamps, membership and zero transitions. A dense valid range SHALL use the shared interval grid. Raw browser-local zoom SHALL require complete source-bound readings within the same two drawing limits. A negative visible reading or non-finite observed or displayed total SHALL produce the existing explained state with usable series controls.

#### Scenario: Three wait event readings in one column
- **WHEN** the graph lists `we.CPU`, `we.IO`, and `we.Lock` at one timestamp and all three report positive values
- **THEN** the graph shows one column with CPU at the bottom, IO next, and Lock above it, with the assigned colors and the sum as the column height

#### Scenario: A series is absent or zero
- **WHEN** a timestamp has an IO reading of zero and no Lock reading
- **THEN** the IO zero remains inspectable and the column contains no visible IO or Lock shape and no Lock reading

#### Scenario: Idle snapshot has no visible stack
- **WHEN** every reported series at a timestamp has value zero
- **THEN** the plot shows no painted shape at that timestamp and hover still shows the recorded zero readings

#### Scenario: Zoom and visibility preserve stack order
- **WHEN** a viewer zooms into a stack, isolates or restores a series, refreshes, or opens a focused chart
- **THEN** the visible series retain their configured stack order and inspection reports the individual raw readings or interval means for that resolution

#### Scenario: Unsupported stack range
- **WHEN** a visible sample is negative or a column total is non-finite
- **THEN** the panel explains why the range cannot be stacked and keeps the series controls available

### Requirement: Horizontal threshold lines
For a graph that renders a plot with thresholds, the shared Y axis SHALL include the visible data and each configured value while preserving existing tick rounding, column baselines and headroom for data. For stacks, the visible data bounds SHALL account for the total height of the visible segments. Each literal threshold SHALL extend across the plot at the corresponding Y value with its configured or default color and line style. Its paint SHALL be independent of graph transparency and series colors. At rest, the line SHALL be the sole visual representation of each threshold. Series legend entries and summaries SHALL reflect observations. An empty threshold list SHALL use the ordinary chart scale, and empty or unavailable ranges SHALL use the corresponding panel message.

Hovering near a threshold anywhere along its effective span SHALL show its label and numeric value, or just its value if unlabeled, near the pointer. A dashed gap SHALL support inspection. The tooltip SHALL display label content as plain text, fit the viewport and dismiss its threshold detail when the pointer leaves the line. At a shared location, the tooltip SHALL make the threshold and sample readings available together. Keyboard focus and touch SHALL provide access to threshold details. Escape SHALL dismiss the detail. Tapping elsewhere SHALL dismiss the touch detail. Thresholds SHALL allow ordinary drag zoom through their line locations.

These behaviors SHALL apply to named lines, named single and adjacent columns, named stacked columns, named stacked areas, and dynamic lines, stacked areas and stacked columns in the dashboard and standalone chart. Thresholds SHALL follow the plotted geometry after refresh, series visibility changes, browser-local and fetched redraws, and resizing.

#### Scenario: Quiet period below both limits
- **WHEN** a graph with a peak of 91 has thresholds at 80 and 95 and is zoomed into an interval with readings from 36 to 42
- **THEN** both lines remain visible and the legend reports the actual range and its summaries

#### Scenario: Inspect a dashed threshold
- **WHEN** the pointer is over the gap of a dashed line labeled Warning at 80
- **THEN** the tooltip shows Warning and 80 and the operator can inspect a sample at that location
- **AND** the threshold detail clears when the pointer moves away

#### Scenario: Thresholds with transparent data
- **WHEN** a panel with `transparency: 0` has drawable data and a configured threshold
- **THEN** the threshold retains its color and the original samples remain inspectable

#### Scenario: Zero observations and empty range
- **WHEN** the graph initially has recorded zeros and then changes to an interval without data
- **THEN** the threshold is visible on the initial plot and the empty interval shows the ordinary no-data state

### Requirement: Rate display for named counter series

For each visible series on a rate graph, the dashboard and standalone chart SHALL calculate a rate for two consecutive original readings from the same verified source and within the inclusive effective range. The first reading SHALL establish a baseline. For a valid pair, the plotted value SHALL be the increase divided by the elapsed seconds, including fractional seconds, at the later timestamp. Missed collections SHALL extend the elapsed interval. A decrease SHALL establish a new baseline and create a gap in the line and fill or omit the column segment. A non-increasing timestamp or a non-finite computed rate SHALL yield no rate for that pair. A measured zero SHALL remain inspectable.

Full-resolution positions and display budgets SHALL use valid rates. Completeness for local zoom SHALL use original readings. Dense views SHALL average valid rates assigned by their later timestamps using the existing interval rules. A rate line and its fill SHALL break across a reset, including when consecutive display intervals have their last and first contributing rates on opposite sides of a reset. A dense column SHALL contain a series segment only when its interval has a valid rate. Thresholds and axis scale SHALL use the plotted units per second. The legend and hover readings SHALL display rates with the configured presentation precision, defaulting to two decimal places, and identify the units per second. Halfway values SHALL round away from zero. Rate calculations, interval aggregation, and plot geometry SHALL use the original precision.

The legend SHALL use valid rates before averaging. The current value for each visible series SHALL be available when its latest reading completes a valid pair. An effective range containing no valid pair across the visible series SHALL show a no-data state. A local zoom and a fetched view of the same effective bounds SHALL yield the same rates, gaps, and summaries. Zoom, refresh, series selection and history SHALL preserve these semantics.

#### Scenario: Irregular cadence and reset

- **WHEN** readings of 1000, 1050, 1150, 1200, 1200, 15 and 65 arrive at seconds 0, 5, 10, 20, 25, 30 and 35
- **THEN** the rates at seconds 5, 10, 20, 25 and 35 are 10, 20, 5, 0 and 10 per second
- **AND** there is a gap at the reset and the legend mean is 9.00 per second

#### Scenario: Latest reading resets one series

- **WHEN** commits decrease while rollbacks continue increasing on a rate stack
- **THEN** rollbacks have a segment and current rate at that timestamp and commits have neither
- **AND** historical rate summaries for commits remain available

#### Scenario: Display of fractional rates

- **WHEN** the latest rate is 2.999398685050719 per second
- **THEN** the legend and sample tooltip show 3.00 per second after initial rendering, refresh, and local zoom
- **AND** summaries and chart positions are calculated from the unrounded rates

#### Scenario: Zoom and exact range

- **WHEN** an operator zooms the irregular example to seconds 5 through 20 inclusive
- **THEN** 1050 becomes the baseline and the resulting rates are 20 and 5 per second, with mean 12.50
- **AND** local reuse of verified originals and an exact fetch agree

#### Scenario: Dense view

- **WHEN** the display interval from second 20 up to second 30 contains rates of 5 and 0
- **THEN** the plotted mean is 2.5 per second and inspection identifies the interval
- **AND** a full-resolution zoom including the predecessor shows both rates separately

#### Scenario: Insufficient readings or source transition

- **WHEN** the effective range contains only a baseline for each visible series, including after a source change
- **THEN** the panel shows no data for the rate and uses only the new source for subsequent pairs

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

### Requirement: Compact chart legend table

With scripting enabled, the dashboard and standalone chart SHALL arrange legend entries in a compact table with Series, Current, Min, Max and Mean in that order. Rows SHALL preserve their series color, full identity, order, existing statistics, units and precision. Numeric cells SHALL align to the right and maintain separation between adjacent values. An unavailable statistic SHALL display a dash. Actual zero readings SHALL retain their numeric representation. Rows SHALL retain existing click-to-isolate, Ctrl/Cmd toggles, dimmed selections and inspection highlights. Long names and large values SHALL remain readable without horizontal page overflow or clipped content.

#### Scenario: Comparing dynamic categories

- **WHEN** the selected range contains seven categories and only four occur in the last successful snapshot
- **THEN** all seven rows appear, the three missing current readings show a dash, earlier statistics remain available and a measured zero still reads as zero

#### Scenario: Responsive rendering and redraw parity

- **WHEN** a named or dynamic graph renders initially, refreshes or redraws from local samples, including at a narrow phone width
- **THEN** the same columns and series controls remain available for the applicable data, including rates and missing values
- **AND** a large legend preserves access to the final row and a usable plot in the standalone view

### Requirement: Display labels for named chart series

A graph with two or more configured named series SHALL use the part after the last dot as each series' display label when all configured series have a nonempty suffix and the same nonempty parent before their last dot. Matching SHALL be case-sensitive and labels SHALL preserve the suffix text. Eligibility SHALL use the full configured list, including hidden, empty, and unavailable series. Other named graphs SHALL display their configured names. Dynamic family graphs SHALL display the recorded category names.

The legend, sample tooltip, and accessible reading and legend descriptions SHALL use the same display label across line, adjacent column, stacked area and stacked column charts, for original readings and interval means. This SHALL apply on the dashboard and standalone chart on initial render, refresh, series selection, local redraw, and fetched zoom. Fetching data, selecting series, and sharing URLs SHALL use the full configured names.

#### Scenario: Grouped transactions and wait types

- **WHEN** the Transactions line graph uses `tx.total` and `tx.commits` and Wait Event Types stacks `wet.CPU` and `wet.IO`
- **THEN** their legends and reading descriptions show `total`, `commits`, `CPU`, and `IO`, preserving the case

#### Scenario: Isolating a series

- **WHEN** the operator isolates `tx.total` in the Transactions graph and opens the standalone chart from its link
- **THEN** the active series and the dimmed legend rows keep their short labels and the full name `tx.total` selects the same series in the shared URL

#### Scenario: Different metric groups and single-series graphs

- **WHEN** a graph mixes `tx.total` with `io.total` or with a plain `total`, or a graph configures a single named series `tx.total`
- **THEN** each legend and reading uses its full name

#### Scenario: Dotted parents and dynamic categories

- **WHEN** a named panel uses `db.stats.CPU` and `db.stats.IO` and a dynamic panel reports the keys `db.stats.CPU` and `db.stats.IO`
- **THEN** the named panel shows `CPU` and `IO` while the dynamic panel shows both keys in full

#### Scenario: Sparse data and redrawing an interval

- **WHEN** only one series in a configured named group has readings, the graph refreshes, and the operator zooms from aggregated intervals into individual samples
- **THEN** the tooltip and accessible sample descriptions identify the series by the same short label at both resolutions and any available legend rows use their configured group's short labels

### Requirement: Stable panel geometry across reading states

Adjacent cards in one two-column dashboard row SHALL align their plot areas, time label baselines and bottom edges while both legends are collapsed. First loading, successful empty results, data, recovery and failures SHALL use the same responsive plot dimensions. Opening a legend SHALL add height only to its own card and leave both plot positions unchanged. Stacked cards SHALL use their own natural heights.

#### Scenario: Unequal headers and independent expansion
- **WHEN** one title or its controls wrap and one of the two graphs has no observations
- **THEN** the plots and closed cards align within the row
- **AND** expanding either legend changes only its own card height
- **AND** closing both restores alignment, including after resizing through the single-column breakpoint

#### Scenario: Initial load, failure and recovery
- **WHEN** a visible panel is waiting for its first result or displays an error
- **THEN** the panel shows its loading or error message centered on the horizontal grid with its effective time axis and no numeric Y ticks
- **AND** a subsequent successful result keeps the same collapsed dimensions and restores normal interaction
- **AND** the frame provides no false successful update time, additional history request or invented reading

#### Scenario: Standalone empty view
- **WHEN** an operator opens an empty or unavailable chart in a separate tab
- **THEN** the plot uses the standalone viewport, shows its status and readable time axis and keeps any known legend entries visible without a disclosure control

### Requirement: Grouped agent directory

A bare GET / SHALL show the grouped agent directory for any positive number of agents. The frontend SHALL render configured information and usable links immediately without waiting on agent requests. Show the frontend hostname and bound port, agent names, optional descriptions, agent endpoints, health, PostgreSQL sources and environments. Use a full-width white table with fine rules. The columns SHALL appear in this order — Agent, Environment, Agent endpoint, Agent status, Metrics source, Self monitor. Each row SHALL match the column order. Agent status SHALL describe the result of the agent API check. Missing or blank group labels SHALL belong to Default. Start with all groups collapsed and sort by group and agent name. All agents SHALL remain selectable, including during checks and outages.

Groups SHALL open independently and support expand and collapse all. Each flat group header SHALL display the group name and matching agent count in parentheses, without UP or DOWN subtotals. With scripting and space for columns, one shared sortable heading SHALL align with all groups. Show the arrow only for the active sort. Keep the main controls and headings visible while scrolling where height permits. Desktop agent rows SHALL be at least 35 CSS pixels high at default text size. Place short descriptions beside the ID when space permits and wrap otherwise.

Search SHALL match every entered term without case sensitivity across agent names, descriptions, environments, groups, endpoints and sources. Users SHALL be able to combine search with group and environment, sort within groups by any of the first five columns, clear filters and distinguish empty results. Filter edits SHALL reveal matching groups. Check results SHALL respect the current controls and disclosure choices. Retain the keyboard search shortcut outside editable controls. Keyboard, pointer and narrow displays SHALL support selection and readable addresses.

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
- **THEN** the fourth column is Agent status followed by Metrics source and Self monitor
- **AND** each original header sorts its corresponding values and all six headings remain aligned with their cells as check results arrive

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

### Requirement: Structured dashboard diagnostics

The dashboard SHALL synchronously emit one text key-value line or JSON
object per record with UTC millisecond time, uppercase level, stable
snake_case event, component and instance. Both outputs SHALL receive
identical records. Include agent_id for agent-specific events. ERROR
SHALL report failures. INFO SHALL add startup, readiness, recovery and
shutdown. DEBUG SHALL add safe per-operation details with duration_ms.
Exclude raw request URLs, credentials, raw upstream errors, response
payloads and samples at every level. No statistics, access log or new
probes SHALL be produced.

#### Scenario: Healthy refresh

- **WHEN** a user refreshes a healthy graph at INFO
- **THEN** no record is generated for that refresh

#### Scenario: Investigate a failed query

- **WHEN** an upstream response contains private text during a debug run
- **THEN** the operator sees the agent, operation and safe cause without the text

### Requirement: Observed agent failures and recovery

The dashboard SHALL group observed connection failures per configured
agent across requests and tabs. An operation-specific failure including
an upstream timeout, invalid response or HTTP error SHALL remain specific
to that agent, operation and configured metric or family as applicable.
At INFO and ERROR the first failure and changed cause SHALL appear
immediately. Continuing identical failures SHALL yield at most one
repeat notice per minute with a repeat count. DEBUG SHALL show each
attempt. INFO and DEBUG SHALL report recovery with the failed attempt
count on the next relevant success started after the failure. Stale
completions MUST NOT reverse newer transitions. Cancellations, waiting
for a local check slot, expected range splitting and source changes MUST
NOT imply loss of contact. Existing UI behavior SHALL stay unchanged.

#### Scenario: Many tabs and a single unavailable agent

- **WHEN** several panels encounter connection refusal for the same agent
- **THEN** INFO records one initial error and groups repeats for that agent
- **AND** another agent's success does not close the incident

#### Scenario: Recovery

- **WHEN** a later request successfully contacts the affected agent
- **THEN** the dashboard reports observed contact recovery once at INFO
- **AND** makes no claim about PostgreSQL uptime or unobserved periods

#### Scenario: Closing a tab

- **WHEN** a browser cancels a history request
- **THEN** no outage or recovery is recorded for the cancellation

#### Scenario: Partial dynamic history

- **WHEN** one part of a split family request succeeds and another fails
- **THEN** the partial success cannot clear a family incident

### Requirement: Managed dashboard files

File output SHALL follow the agent's synchronous ownership, locking,
restart, rotation and archive semantics with the dashboard identity.
Use .yama-web-<identity>.yama-lock and .yama-web-<identity>.yama-start
independent of the mask. Keep the lock across rotation, lock the active
file and reject busy destinations before serving. Protect system and
graph inputs including per-agent files. With rotation enabled roll on
the first write of a new UTC date or when age or next size requires it.
Resume an eligible highest daily sequence, advance past compressed files
and apply retention, compression and total archive limits only to matching
closed files. With rotation disabled append across dates without archive
maintenance. Fatal output failures SHALL reach stderr and exit 1.
Archive maintenance errors SHALL be reported without stopping service.

#### Scenario: Two dashboards share a directory

- **WHEN** one dashboard holds the same identity with another mask
- **THEN** the second fails before serving and cannot modify the first log
- **AND** a distinct identity with disjoint filenames can run concurrently

#### Scenario: Rotation in a shared directory

- **WHEN** the next record would overflow a nonempty file
- **THEN** it is written intact to the next numbered file
- **AND** cleanup leaves other dashboards, collectors and graph inputs intact

#### Scenario: Log and graph collide

- **WHEN** a generated log path would overwrite a configured graph file
- **THEN** startup fails and the graph remains unchanged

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

For scalar tables use one row per configured metric. Records panels use the fields and rows of the selected observation instead. When the columns fit, the scalar table SHALL allocate 27% of its width to Metric, 50% to Value and 23% to Last updated in both dashboard and standalone views. Align names and values to the left and stored timestamps to the right. At narrow widths the timestamp column SHALL allow a date above a time and all fields SHALL remain readable without horizontal page scrolling. Show the local period selector with the panel actions and a history glyph next to each actionable metric name. Rows SHALL follow configuration order. Show the display name where set and otherwise the full name. The configured identifier SHALL remain discoverable in a hint for labeled rows. Values SHALL use black text, including in history. Render strings as inert text and make shortened values available in full. Distinguish empty strings, zero, absent data and failures. Use local times consistent with the dashboard and distinguish the selected cutoff, observation time and successful refresh.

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

### Requirement: Continuous stacked areas

A named area SHALL stack the union of visible numeric readings in configuration order irrespective of common parent. Rates SHALL be computed separately before stacking and averaging. Respect named colors, individual statistics, short labels and missing values. Both area forms SHALL use straight, shared cumulative boundaries, 100% default opacity, no point decorations and the existing signed-value and non-finite-total stack errors. Gaps in collection SHALL NOT be inferred from elapsed time. In the base profile an absent layer SHALL contribute zero thickness at a neighboring frame without contributing a measurement. No extrapolation beyond the first or last raw position is permitted. Inspection SHALL distinguish observed zeros, missing readings and successful empty family snapshots. Local and server renders SHALL agree across refresh, zoom, visibility and standalone views.

#### Scenario: Named counters
- **WHEN** commits rise by 40 and rollbacks by 5 over five seconds in a named rate area
- **THEN** the lower layer measures 8 per second and the upper layer 1 per second, with a top of 9 and no rate at the initial baseline

#### Scenario: Stable order and a transient middle layer
- **WHEN** an area with default missing-member behavior prioritizes CPU then IO, with CPU at 8 and Lock at 2 throughout, and IO only present at second 10 with 5 between snapshots at 5 and 15
- **THEN** IO forms a triangle between CPU and Lock across seconds 5 to 15 and Lock remains two units thick
- **AND** IO has a single reading in statistics and inspection

#### Scenario: Three empty results
- **WHEN** nonempty snapshots at seconds 5 and 25 surround successful empty results at seconds 10, 15 and 20
- **THEN** the area reaches zero at 10 and rises from 20 with no extra baseline
- **AND** inspecting second 15 shows `No observations` with no artificial zero, and a wholly absent time position supplies no snapshot

#### Scenario: Named chart cannot stack an input
- **WHEN** a visible signed reading is negative or the cumulative total is non-finite
- **THEN** the chart explains the failure and retains visibility controls

### Requirement: Distinct dynamic colors

Except for inherited shades, all family modes SHALL prefer distinct base colors by considering visible neighbors across the period, discouraging reuse and accounting for both hue and lightness. Preserve each category's assigned color in its panel and verified source across refresh, temporary disappearance, visibility changes and zoom. Keep plot, legend and tooltip colors consistent. When already assigned positive family stack neighbors have insufficient contrast, paint a fine neutral divider only along their shared edge and respect opacity. Lines and named charts SHALL have no such dividers.

#### Scenario: Waits with similar historical colors
- **WHEN** `IO:WALSync` and `Lock:extend` appear together in a fresh `we` panel
- **THEN** their colors are visibly distinct in areas, columns and lines and remain consistent on redraw

#### Scenario: Contact changes after filtering
- **WHEN** hiding an intervening layer brings two similar colors into contact
- **THEN** both keep their colors and a fine boundary distinguishes the touching portions only
- **AND** restoring the intervening layer removes that boundary where the pair no longer touches

### Requirement: Width-aware weighted area profiles

Both area forms SHALL use the measured CSS plot width and effective time range to select a centered moving mean when smoothing_px is positive. The target duration SHALL equal the time span multiplied by smoothing_px divided by the width between plot edges, rounded to a convenient interval. If the window is no wider than the displayed cadence or smoothing is disabled, use the base profile. Recompute for resize, visibility, refreshed data, local and fetched zoom, dashboard and standalone layout. Keep unsmoothed server output usable without a measured browser width.

Apply the filter independently per series after rate conversion and adaptive detail selection. Each sample within half a window SHALL have weight proportional to the full duration plus cadence minus twice its distance from the center. Renormalize at the edges. By default a missing member ends its run. A family area using smoothing_missing zero SHALL instead use a shared window. Preserve tapers and singletons. Empty snapshots, all-zero visible frames, missing intervals and rate reset breaks SHALL prevent cross-boundary contributions. A visible all-zero frame SHALL plot at zero. Preserve timestamps, colors, priorities, thresholds, opacity and hit geometry corresponding to the displayed layers.

Inspection SHALL retain each original value or base interval mean and append the smoothed value in parentheses when active. Keep units and accessible readings. Without smoothing retain single readings. Legend statistics, original coverage, public API, storage and drawing limits SHALL be unchanged.

#### Scenario: Five-second samples in a 30-minute window
- **WHEN** a 770 CSS pixel plot with default smoothing shows 30 minutes at five-second cadence
- **THEN** the full window is 30 seconds and the readings 4, 6, 8, 12, 7, 5 and 4 produce 8 at the center
- **AND** inspection includes 12 and 8, with the original peak of 12 retained for statistics

#### Scenario: Zoom, width and incoming data
- **WHEN** the same plot shows only five minutes or expands to 1440 CSS pixels at the original range
- **THEN** the five-minute view shows original values and the expanded 30-minute view uses 15 seconds
- **AND** arriving samples may refine the final half-window without fabricating future readings

#### Scenario: Quiet or absent measurements
- **WHEN** a family member disappears and returns under the default policy or an all-zero stack separates two bursts
- **THEN** no values leak through the break and the all-zero stack reaches the baseline
- **AND** only a successful empty result offers No observations

#### Scenario: Averaged rate area
- **WHEN** a named rate area crosses a display budget
- **THEN** valid per-series rates contribute to the original interval means before width-based filtering and inspection preserves interval bounds and each base mean
- **AND** repeated resizing produces the same result as displaying directly at the final width

### Requirement: Inherited family groups

A grouped family area SHALL keep the exact event names and group them by the text before the first literal separator, or the entire bare key, with case-sensitive matches. Order from the bottom by any explicit group priorities, then the source metric order, then remaining groups by UTF-8 bytes. Keep members contiguous and in exact UTF-8 order inside each group. Preserve that order in the grouped legend and tooltip. Inherit the base hue of each matched source series, including its palette fallback. Assign stable contrasting shades within the group and retain ordinary automatic colors for unmatched groups. Order and colors SHALL agree across refresh, filtering, local and fetched zoom, interval resolution and standalone charts. Parent data and visibility SHALL have no effect.

#### Scenario: Several IO events
- **WHEN** wet.CPU, wet.IO and wet.Lock appear in that order and wet.IO has color #264CC7
- **THEN** CPU is lowest, IO:DataFileRead and IO:WALSync are adjacent blue shades below Lock:relation, and IOOther is outside IO
- **AND** changing visibility or receiving a new IO member preserves existing color assignments

### Requirement: Common window and absent readings

With active smoothing_missing zero the family area SHALL use the same window of positive-total frames for all visible keys. Missing members contribute zero only when computing projected values. The projected total SHALL equal the weighted average of the visible base totals, including in interval mode. Preserve empty, zero, hidden and missing interval barriers. A projected-only positive band SHALL be inspectable with an em dash for the absent value followed by its estimate in parentheses in visual and accessible readings. A measured zero SHALL retain its numeric value. Preserve original statistics, latest values, selections, colors and coverage. Bypass, unsafe projections and expansion beyond 48,000 visible values SHALL restore original geometry and inspection without leftover targets.

#### Scenario: One reported lock surrounded by CPU readings
- **WHEN** nine five-second frames have CPU 5 and only the center reports Lock 5 with a 30-second window
- **THEN** CPU stays at 5 and the Lock band has heights 1.4 at the center and 1 at the adjacent position with a complete window
- **AND** the adjacent inspector shows the absent reading as — (1) while only the actual 5 contributes to Lock statistics

#### Scenario: Common windows respect boundaries
- **WHEN** a successful empty snapshot, an all-zero visible stack or a gap in interval coverage separates positive frames
- **THEN** no estimated layer crosses that boundary and only an actual empty snapshot yields No observations

#### Scenario: Width and selection changes
- **WHEN** zoom, resize, refresh or filtering changes the window or available series
- **THEN** recompute from base data and retain no estimated targets for hidden members or bypassed windows

### Requirement: Vertical chart unit label

A dashboard or standalone chart with a configured unit and a value axis SHALL display the unit once as plain text. It SHALL read from bottom to top, centered vertically beside the plot, to the left of the Y tick numbers. Charts without a unit SHALL retain their existing layout and reserve no space for a label. Views without a value axis SHALL omit the label.

Outside explicit typed presentation settings a unit SHALL remain independent of compact labels, legends, tooltips, thresholds, rate formatting and numeric calculations. Refreshes, series changes, zoom and resize SHALL retain the correct label without obscuring values or disrupting plot alignment, inspection or drag selection. Long text SHALL stay within the space for the label and the full text SHALL remain available.

#### Scenario: Chart units beside the ticks

- **WHEN** an operator views a percentage chart and opens a rate chart with `unit: "calls/second"` in its own tab
- **THEN** each chart shows its own vertical unit to the left of the numbers
- **AND** the rate caption appears exactly as supplied without an extra suffix

#### Scenario: Units remain attached to the graph

- **WHEN** an operator changes compact mode, filters a family chart, zooms using loaded samples or refreshes the view
- **THEN** each plotted chart retains exactly its configured unit and its usual numeric formats

#### Scenario: Unlabeled and empty charts

- **WHEN** a chart has no configured unit or displays only a time axis during loading, a failure or an empty result
- **THEN** it displays no unit and keeps its previous dimensions
- **AND** a configured label returns when a value axis returns

#### Scenario: Long text in a narrow view

- **WHEN** a unit contains markup-like text and exceeds the available plot height
- **THEN** it is treated as text and the full caption is available without covering the ticks, data, time axis or legend

### Requirement: Built-in self-monitoring dashboard
An enabled agent SHALL offer an icon link to /agents/{id}/self-monitoring with an accessible View hint. Disabled, Unavailable and Unsupported SHALL have distinct non-navigating hints. Use only the existing directory check and keep browser requests on the frontend origin. Use the selected agent's client and dashboard diagnostic rules. No web settings define this page.

#### Scenario: Mixed deployment
- **WHEN** a check returns an enabled header, a disabled header, fails, or returns no header
- **THEN** the directory respectively offers View, Disabled, Unavailable or Unsupported without an extra agent call

#### Scenario: Live housekeeping
- **WHEN** a user views an agent with housekeeping status
- **THEN** show enabled state, last check and cleanup times, reason, space reclaimed, removed segment count, duration and last safe error independent of the selected chart period
- **AND** missing status on earlier agents leaves the rest of the overview usable

#### Scenario: Inspect a running agent
- **WHEN** the page opens
- **THEN** it shows identity, version, commit, PID, start time, uptime, configured jobs, sampling interval, last success, connection and retry details, and a collapsible table of current failed jobs
- **AND** all nine categories are closed and no chart history is loaded

### Requirement: Fixed self-monitoring charts
The page SHALL provide exactly 34 charts in nine categories with English descriptions covering sources, units, calculations, relationships and limitations. Preserve normal dashboard controls, default range and refresh, standalone charts, visibility, legend and zoom. Only open categories request history. Indicate unavailable measurements and plot launch markers with local time and build identity and PostgreSQL outage bands.

#### Scenario: Inspect resources
- **WHEN** resource categories open
- **THEN** Process CPU shows user, system and total at three decimals for one logical CPU and host share
- **AND** Process Memory shows RSS with anonymous, file and shared portions and swap, allocated/live/goal/released heap and allocation rate
- **AND** Process I/O separates disk bytes including cancelled writes, logical bytes, system calls and block operations with read and write directions

#### Scenario: Diagnose collection
- **WHEN** collection categories open
- **THEN** Metrics Collection shows throughput, errors and health including suspended jobs
- **AND** Collection Performance shows average and maximum query, collection and queue wait durations, running and pending averages and peaks with worker limit and acquired/idle/total/max connections
- **AND** PostgreSQL Connectivity shows availability and retry counts per interval

#### Scenario: Investigate capacity
- **WHEN** Storage and Runtime Diagnostics open
- **THEN** Badger Disk Usage shows allocated SST, Value log, Memtable WAL, Other and Total plus dashed Retention limit and Cleanup target guides for the effective size policy
- **AND** Badger Storage Growth shows net change per hour after one hour of measurements in the current run
- **AND** Badger Logical Size by Source separately plots self-monitoring, each recorded PostgreSQL target labeled by host, port and database, and any unassigned legacy data, with automatic byte units and an explanation of the difference from disk usage
- **AND** Filesystem Space shows volume total, used and available and Filesystem Utilization shows percent used with 80% and 90% thresholds
- **AND** each description explains the scope, units, calculation and how to interpret the readings
- **AND** runtime shows goroutines and OS threads, automatic and forced GC rates, pause time per second, context switches, page faults and open descriptors with soft limit

#### Scenario: Inspect housekeeping
- **WHEN** the Housekeeping category opens
- **THEN** Housekeeping Duration shows Check and Rotation in time units, Housekeeping Space Reclaimed shows grouped Age, Size and Age and size columns in byte units, Badger Segments shows Active, Closed and Pending removal, and Badger Retention Depth compares Configured retention and Available history in days
- **AND** when reducing plot detail, take the maximum duration and sum reclaimed values for each displayed interval
- **AND** keep launch and outage context, unit selection, zoom, filters and correct no-data states and preserve original disk measurements on older agents

### Requirement: Readable self-monitoring units
The dashboard SHALL choose one shared display unit per size, byte-rate or duration graph using the largest absolute visible sample inside the selected period. Use binary byte units and decimal time units, preserving rate denominators. Apply the same scale to the axis, legend, tooltips, standalone charts and zoom. Leave other panels and stored values unchanged.

#### Scenario: Pending or disabled logical storage
- **WHEN** the breakdown is starting, disabled or lacks trustworthy accounting data
- **THEN** display Initializing, Disabled or Unavailable respectively and keep other panels usable

#### Scenario: Inspect a period before a selected source was registered
- **WHEN** an operator selects one or more lines on Badger Logical Size by Source and zooms to a period without one of those sources
- **THEN** only selected sources with data can contribute points and affect the scale
- **AND** the graph shows an empty state when no selected source has measurements

#### Scenario: Inspect disk usage at different scales
- **WHEN** the visible peak is 604 KiB, then 3 GiB, then a zoom or series selection excludes the large readings
- **THEN** the panel displays KiB, then GiB, then the unit appropriate to the remaining data
- **AND** a small nonzero series retains a nonzero displayed reading alongside a large total

#### Scenario: Inspect a decrease or a short duration
- **WHEN** the peak magnitude is a decrease of 2 GiB per hour or a query duration of 250 microseconds
- **THEN** the graph shows negative growth in GiB/h or query latency in µs respectively
- **AND** missing readings stay missing and zero-only ranges have a stable default unit

### Requirement: Host-aware dashboard retrieval

The frontend SHALL load OS panels only when their placement requires it,
through the selected agent, with the current host and verified PostgreSQL
view. Keep browser requests on the dashboard origin. Preserve category,
standalone tab, history, refresh, visibility, zoom and investigation state
behavior. Include the host selector on shareable views with OS panels
when available. An OS-only identity conflict SHALL invalidate affected
values, pending responses, drawers and reusable samples. Keep unaffected
SQL panels usable. Existing PostgreSQL source changes SHALL still reset
the entire source context.

#### Scenario: Live change without a database change
- **WHEN** an unpinned live dashboard detects a new OS host on its next request
- **THEN** it identifies the change, obtains the new view and discards late data for the previous host

#### Scenario: Restore an earlier link
- **WHEN** a link pins a host that no longer matches the active agent host
- **THEN** OS panels require a deliberate Use current host action before showing another host

#### Scenario: Disabled, unsupported or unavailable
- **WHEN** a group is off, an agent lacks OS support or no identity is available
- **THEN** show the relevant local panel state without declaring a reachable agent offline
- **AND** host_info being off does not disclose the local hostname through performance panels

### Requirement: Host information and chart semantics

The dashboard SHALL present the seven host values as of the selected
period end, in configured order with observation times and an on-demand
history per field. Show boot time in the browser timezone and memory in
binary units. Escape all values. Format each size, byte rate and latency
chart in one shared display unit using the largest absolute visible
reading. Preserve data, units, directions and gaps through range changes,
selection, inspection and standalone display.

#### Scenario: Inspect server changes
- **WHEN** a user opens a host information row for a previous period
- **THEN** the drawer uses the exact selected range, labels and host and shows the boundary readings and changes
- **AND** an absent address or boot time never becomes zero or an invented value

#### Scenario: Distinguish traffic directions
- **WHEN** a device sends more bytes than it receives
- **THEN** Network Interface Traffic draws separate nonnegative IN and OUT lines on a common scale set by the larger visible rate
- **AND** Network Interface Packets uses the same convention, including its legend, statistics and tooltip
- **AND** Errors/Drops and all four IO panels retain nonnegative readings

#### Scenario: Distinguish devices
- **WHEN** a known mapper device has name vg_pg-data and kernel name dm-0
- **THEN** its legend uses vg_pg-data (dm-0) and an unknown mapping falls back to the kernel name
- **AND** no latency point appears for a direction without completed operations

#### Scenario: CPU lines in the first category
- **WHEN** a user opens either supplied dashboard with its OS panels
- **THEN** OS SHALL be the first category below any ungrouped tables
- **AND** CPU Utilization SHALL render Total and the seven individual shares as ordinary lines with independent visibility, tooltips and zoom

#### Scenario: Selection and zoom
- **WHEN** an operator hides CPU Count, selects a single interface or zooms across a missing sample
- **THEN** the scale reflects visible readings, absent readings remain gaps and measured zeros are inspectable

#### Scenario: OS storage
- **WHEN** logical storage observations include OS records
- **THEN** the existing logical storage graph includes a separate Operating System series without disclosing host identifiers
- **AND** older logical histories and all process charts remain readable

### Requirement: Dashboard OS request diagnostics

The dashboard SHALL apply its existing per-agent logging and recovery
rules to os_history, os_info and os_info_history. Use safe configured
graph, metric and family context only. Respect level filtering and
redaction, one-minute repeat suppression and complete-success recovery.

#### Scenario: Isolated OS failure
- **WHEN** two agents serve the same OS graph and one has a persistent failure
- **THEN** only that agent's incident repeats and only its later complete success clears the failure
- **AND** logs contain no raw responses, addresses, samples, selectors or request parameters

#### Scenario: Normal transitions
- **WHEN** a request is cancelled, waits locally, changes host, encounters a disabled feature or succeeds through range splitting
- **THEN** the dashboard does not open a spurious incident or clear an unrelated one

### Requirement: Metric Health explains role suspension

Metric Health help SHALL describe the existing Suspended series as including
source outages, unavailable SQL for a server version, excluded roles and
restricted jobs whose role is unknown.
The dashboard SHALL preserve existing series and diagnostics.

#### Scenario: An operator inspects paused jobs
- **WHEN** the operator opens Metric Health help on a connected agent
- **THEN** the text explains why a role restriction can suspend a job even with connectivity
- **AND** no independent database check or extra request is needed

### Requirement: Dynamic counter rates and per-member resets

A family rate chart SHALL use adjacent successful snapshots of one verified counter family within the inclusive selected range, whether collected independently or as a group output. For an exact key (the canonical identity when configured) present in both, it SHALL plot the finite nonnegative increase divided by positive elapsed seconds, including fractions, at the later timestamp. Row order, colors, selection, role and legend position SHALL NOT determine identity. Each source and range starts with no baseline. A decrease, non-increasing timestamp, invalid rate, missing key or explicit reset SHALL yield no rate for that member. A returning member needs a new baseline. An empty snapshot breaks continuity for every member. A missed poll extends elapsed time.

A configured reset family SHALL supply verified gauge snapshots on the same source and bounds. A matching observation collected after the earlier counter sample and through the later one that reports a reset time in Unix seconds later than the earlier sample SHALL invalidate the pair, even on an increase. Old reset times, unknown keys and an empty successful reset history SHALL NOT invalidate unrelated pairs. Both histories SHALL share admission, deadline, cancellation and the existing splitting limits. A failed read SHALL prevent partial publication. A source conflict SHALL invalidate the view. The frontend SHALL account for each logical family read with the existing dashboard diagnostics. It SHALL explain incompatible types on the panel without displaying misleading values.

Rate calculation SHALL precede ranking, stacking, interval means, smoothing and rounding. Inspection and statistics SHALL use valid rates with named-rate precision. Current SHALL require a valid pair at the latest snapshot. Zero SHALL remain inspectable. Missing pairs SHALL NOT contribute zeros. Lines SHALL break across a discontinuity even at adjacent interval boundaries. With no valid visible pairs, the panel SHALL show no data. Local zoom, Reset, refresh, series selection, a fresh request and a standalone chart SHALL agree for the same range. Local reuse SHALL require complete verified original coverage within existing budgets.

Area smoothing SHALL respect a visible member's counter decrease or reported reset, including between adjacent occupied display intervals. With `smoothing_missing: zero`, estimates SHALL NOT fill a reset or carry readings across it. An ordinary membership change SHALL retain the configured missing-member policy.

#### Scenario: Irregular polls and membership
- **WHEN** at seconds 0, 5, 15, 20 and 25, A reports 100, 125, 155, 4 and 14 while B reports 40, 40, absent, 80 and 85
- **THEN** A supplies 5, 3 and 2 per second at 5, 15 and 25 and B supplies 0 and 1 at 5 and 25
- **AND** selecting seconds 15 through 25 leaves only the last rate for each database

#### Scenario: Empty collection and reappearance
- **WHEN** an empty counter snapshot separates two populated snapshots
- **THEN** the later one supplies baselines only, with no current rates until a valid pair follows

#### Scenario: Busy database resets between samples
- **WHEN** A rises from 100 to 130 over five seconds but reports a reset two seconds into the interval, while B rises from 40 to 50 with an old reset time
- **THEN** only B contributes 2 per second and A has no current rate
- **AND** A rising to 140 five seconds later contributes 2 per second if no further reset is reported

#### Scenario: Sparse history and changing roles
- **WHEN** the gauge has no new observations and a role change skips a poll on the same verified source
- **THEN** each continuing key uses the full elapsed interval and a new source requires a fresh baseline

#### Scenario: Split retrieval or failure
- **WHEN** either family needs smaller windows
- **THEN** adjacent pairs across a split include the matching reset evidence exactly once
- **AND** failure of a later piece withholds this chart until recovery and a source conflict invalidates the previous source

#### Scenario: Wrong family type
- **WHEN** the requested rate family contains a gauge or the reset family contains a counter
- **THEN** the panel identifies the required type and displays no calculated rates

#### Scenario: Dense ranges
- **WHEN** valid rates of 5 and 0 share a display interval with an invalid pair
- **THEN** the mean is 2.5 per second and the legend retains the two valid original rates for its statistics

#### Scenario: Active smoothing across a reset
- **WHEN** a reset separates adjacent display means of 2.5 and 2 for A while B keeps reporting
- **THEN** the smoothed values for A on either side exclude readings across the reset and B retains its measured rates
- **AND** with a shared smoothing window, a raw snapshot containing the reset has no estimated reading for A, including after local zoom

### Requirement: Observed counter changes

A delta chart SHALL subtract consecutive original observations inside one inclusive selection on one verified source for each named counter or exact family key (canonical identity when configured) before stacking, reduction and display filtering. Inspection SHALL label each raw pair's actual interval ending at the later observation. The first point, a decrease, a reported family reset under the rate reset rule, a non-finite difference or non-positive elapsed time SHALL yield no value. A missed poll extends the interval. A missing key or empty successful frame SHALL break continuity. A family of gauges SHALL produce a clear type error. A measured zero SHALL remain inspectable. Summaries and Current SHALL use the original valid differences, with no Current for an invalid latest pair.

Dense views SHALL sum valid differences by their end time within the existing chart limits. Inspection SHALL distinguish the sum, display bounds and partial coverage when a bucket includes a discontinuity. A bucket with no valid contribution for a series SHALL omit its reading. On complete bounded reusable coverage for an unranked chart local zoom SHALL require no agent read, discard the first incoming pair and agree with a fresh request. Reset, refresh and standalone presentation SHALL preserve these rules.

#### Scenario: Deadlock observations
- **WHEN** the readings at seconds 0, 5, 15, 20 and 25 are 7, 8, 10, 0 and 0
- **THEN** the observed counts are 1, 2 and 0 at seconds 5, 15 and 25
- **AND** a selection from second 15 through 25 contains just the last measured zero

#### Scenario: An incomplete bucket
- **WHEN** one bucket contains counts 1 and 2 and a counter decrease
- **THEN** it displays 3 events with a partial indication
- **AND** a longer interval between two successful observations alone does not mark it partial

#### Scenario: Family continuity
- **WHEN** a key disappears, returns, then increases by 4 while a peer reports a reset
- **THEN** the returning key contributes 4 only after reestablishing its baseline and the reset pair contributes nothing

### Requirement: Stable family identity

With `identity_keys` enabled the dashboard SHALL interpret `v1:id:generation:label` by splitting the first three separators. The nonempty ID and optional generation together identify a member of one verified source. The most recent nonempty label in the selection SHALL be displayed safely. Reset evidence, palette and selection SHALL match the same identity. Plain legacy keys SHALL be distinct from structured identities. Malformed reserved keys or duplicate identities in a snapshot SHALL prevent misleading values.

#### Scenario: Rename and replacement
- **WHEN** the label changes for an ID and later a different ID or generation reuses that label
- **THEN** only the rename continues the prior series

#### Scenario: Reset across a rename
- **WHEN** a matching reset marker reports a reset between readings of 100 and 130 with different labels
- **THEN** the pair is suppressed without affecting peers

### Requirement: Compatible member totals

A `sum_members` graph SHALL sum only valid changes or rates for the same adjacent snapshot times before display reduction. It SHALL expose partial coverage when members enter, leave or lose continuity. An interval without valid pairs SHALL leave a gap. A measured zero SHALL remain inspectable. Inspection SHALL preserve partial coverage through dense reduction and range changes. Covered local zoom, fresh requests, refresh, Reset and standalone views SHALL agree for the same selection. Graphs marked `aggregate_only` SHALL explain in title details that stored totals can hide membership changes and individual resets. This static caveat SHALL NOT imply a detected incident.

#### Scenario: Reset with a valid peer
- **WHEN** a reported reset affects A while B contributes two events
- **THEN** the total shows two with partial coverage

#### Scenario: Missing members and zero
- **WHEN** a member disappears while a valid peer reports zero change
- **THEN** the total is a partial zero
- **AND** if the peer were absent too the total would be unknown

### Requirement: Historical gauge reference steps

On a PostgreSQL named or family chart, each sampled reference SHALL use verified gauge evidence for that source and metric. It SHALL start with the latest known gauge at or before the left boundary when present. Later readings SHALL take effect at their own timestamps and remain constant up to the next change or the right boundary. The plot SHALL show steps and retain style, value, label and units, including through zoom, Reset, refresh and standalone use. It SHALL include only effective values in the axis and SHALL exclude references from database membership, selection, totals and statistics.

Reads SHALL respect the panel deadline, cancellation, admission and a bounded history budget. A missing, wrong-type, failed or incomplete reference SHALL leave verified data visible without guessing the setting. A source conflict SHALL invalidate the combined view. Inspection SHALL respect the effective time span. Redrawing a new window SHALL require verified coverage of both samples and references or an exact source-bound request.

#### Scenario: Changing freeze age
- **WHEN** a setting is 200000000 before the left edge and changes to 400000000 halfway through
- **THEN** the first half uses 200000000 and the second half uses 400000000
- **AND** a later window with no new point still starts at 400000000

#### Scenario: No earlier setting
- **WHEN** the first retained reference is halfway into a selection
- **THEN** nothing is painted for that reference before the reading

#### Scenario: Optional failsafe
- **WHEN** no gauge exists for the failsafe but database ages and a literal wraparound boundary exist
- **THEN** the database readings and literal boundary remain visible without a fabricated reference

### Requirement: Aligned counter percentages

A counter ratio SHALL combine increases only on identical consecutive intervals, identities and verified sources. The denominator SHALL be either the second increase or both increases added. The dashboard SHALL multiply the fraction by 100. A decrease, reported member reset, invalid pair, absent input or zero total denominator SHALL produce no invented percentage. With member aggregation the dashboard SHALL sum the eligible numerators and denominators over the same members before dividing and identify partial coverage.

#### Scenario: Rollback share
- **WHEN** two rollbacks occur within 100 transactions over the same interval
- **THEN** the result is 2 percent

#### Scenario: Weighted hit percentage
- **WHEN** matched databases contribute 9 hits out of 10 accesses and 1 hit out of 90
- **THEN** the hit percentage from the combined counts is 10

#### Scenario: Mismatched endpoints
- **WHEN** two pairs have the same end but different starts
- **THEN** the chart has no ratio for that interval

### Requirement: Signed gauge lookback

A signed change SHALL use the most recent actual gauge sample at or before the target lookback time within its age tolerance. The default tolerance SHALL be zero. Pre-selection samples MAY supply baselines only. A missing or stale baseline or interrupted family identity SHALL yield no result. The optional time basis SHALL divide the signed difference by the actual elapsed time measured in those units.

#### Scenario: A falling gauge
- **WHEN** a gauge falls from 10 to 9 GB in two hours
- **THEN** the change is -1 GB, or -0.5 GB per hour when normalized

#### Scenario: Stale sample
- **WHEN** the only baseline is older than the target plus permitted age
- **THEN** the result remains unknown

### Requirement: Derived chart presentation and coverage

The dashboard SHALL calculate over original samples before reduction and presentation rounding. For fixed MB or GB it SHALL convert bytes exactly once in decimal units, including per-second displays, with thresholds in the resulting units. Precision SHALL affect presentation without changing the input or arithmetic. Summaries, displayed levels, inspection and axes SHALL use the same scale. Typed histories SHALL be bounded and source-verified and SHALL discard incomplete reads. Range changes, refresh, Reset and standalone views SHALL use complete verified evidence for their selection or request it again.

For automatic byte charts the dashboard SHALL choose one unit from the greatest absolute visible result in the selected range after valid calculations, member totals, ranking and filtering and before display reduction. Promote at each power of 1024 for B, KiB, MiB, GiB, TiB, PiB, EiB or 1000 for B, kB, MB, GB, TB, PB, EB. Preserve the time basis. Zero-only and sub-byte peaks SHALL keep B. Hidden values, thresholds and out-of-range baselines SHALL NOT select the scale. Scale displayed points, summaries, axis and literal and sampled thresholds once per selection. Missing evidence SHALL remain missing.

For automatic duration charts the dashboard SHALL use the same visible peak and calculation order. Select the largest applicable unit at each boundary from ns, µs, ms, s, min, h and d using successive factors of 1000, 1000, 1000, 60, 60 and 24. Zero-only results SHALL retain the declared source unit. Other magnitudes SHALL be bounded by ns and d. The scale SHALL apply to all inspection values, summaries, axes and thresholds, preserving the rate or change basis exactly once. The stored values and the original configured inputs SHALL remain unchanged.

For automatic charts with independent lines or adjacent columns the peak SHALL be the largest absolute result among visible series. For stacked areas and columns it SHALL be the highest simultaneous visible stack total before averaging, using the last value for each named series at each timestamp. A greater displayed interval sum on a reduced delta stack SHALL also participate. The unit SHALL apply consistently to stack heights, individual segments, area smoothing, inspection, legends and both threshold sources. Existing negative-stack and non-finite error states SHALL be preserved.

A named automatic chart SHALL use complete source-verified history for all visible inputs within the existing time and range limits. Hidden inputs SHALL retain their controls and configured identity without requiring history. A failed or incompatible visible input SHALL suppress partial results.

An explicit automatic target SHALL override the ordinary recorded-unit and two-decimal rate and mean defaults. Without explicit precision, show scaled readings with up to three decimal places and retain at least three significant digits for small values where available. With configured precision, apply the existing decimal rounding rule. In either case, when rounding would turn a nonzero result into zero, automatic displays SHALL preserve significant digits. This exception applies to readings, legend summaries and threshold captions.

#### Scenario: Throughput
- **WHEN** a graph uses fixed MB conversion and the counter rises by 5000000 bytes over five seconds
- **THEN** the display is 1 MB/s and a threshold of 1 remains 1

#### Scenario: Wrong type or source
- **WHEN** a typed input has an incompatible type or a different source
- **THEN** no derived value is shown from the incompatible data

#### Scenario: Isolate a smaller database
- **WHEN** a binary line family has a 2 TiB peak and a 16 MiB member
- **THEN** the axis uses TiB and the smaller value remains nonzero in inspection
- **AND** isolating the smaller member selects MiB and restoring both selects TiB

#### Scenario: A calculated rate with a moving threshold
- **WHEN** comparable counter increases total 5000000 bytes over five seconds with a decimal automatic target
- **THEN** inspection shows 1 MB/s and a sampled level of 2000000 represents 2 MB/s
- **AND** excluding the peak on zoom rescales the threshold with the valid results

#### Scenario: A small value beside a large one
- **WHEN** a 16 MiB member shares a TiB axis with explicit precision zero
- **THEN** its reported size remains 0.0000153 TiB
- **AND** a measured zero still displays as 0 TiB

#### Scenario: Negative change and gaps
- **WHEN** a gauge drops by 2 GiB per hour and the other valid changes have smaller magnitudes
- **THEN** the binary display uses GiB/h and preserves the sign
- **AND** a missing baseline gives a gap without affecting unit selection

#### Scenario: Stable results on every view
- **WHEN** the same bounds and visible series are selected on refresh, Reset or standalone
- **THEN** the same unrounded evidence selects the same unit without a second conversion

#### Scenario: A finite duration limit outside the display range
- **WHEN** converting a threshold or a legend statistic, including an overwritten observation, to the selected finer unit would overflow
- **THEN** the entire view SHALL retain its source duration unit and preserve finite readings

#### Scenario: Isolate a short duration
- **WHEN** two lines have peaks of 125000 and 0.025 milliseconds
- **THEN** both share a minute scale and the short reading stays nonzero
- **AND** selecting the second line alone shows 25 µs and a 0.5 millisecond threshold shows 500 µs

#### Scenario: Rescale a calculated duration rate
- **WHEN** a millisecond counter rises by 0.625 in five seconds
- **THEN** the rate is 125 µs/s and a reset supplies no reading

#### Scenario: Signed durations and long operations
- **WHEN** a visible gauge change of minus 86400 seconds has the greatest magnitude
- **THEN** the result is minus one day and retains the change basis if configured

#### Scenario: Concurrent stack versus independent columns
- **WHEN** two 614400 byte inputs share one instant using binary units
- **THEN** adjacent columns use KiB and a stack uses MiB
- **AND** when the same peaks never overlap and no larger total occurs the stack uses KiB

#### Scenario: Several fractional layers at the same boundary
- **WHEN** ten visible layers each contribute 0.1 seconds at one instant
- **THEN** the stack selects seconds just as it would for two layers of 0.5 seconds
- **AND** a stack with a peak immediately below one second stays in milliseconds

#### Scenario: Rescale after selection
- **WHEN** two 600 millisecond segments share a stack and one is hidden
- **THEN** the chart changes from seconds to milliseconds and the remaining reading is 600 ms
- **AND** a 900 millisecond threshold changes from 0.9 s to 900 ms and restoring the selection reverses the change

#### Scenario: Visible input fails
- **WHEN** a requested second named rate has an incompatible history
- **THEN** the first rate is not shown as a complete comparison
- **AND** a complete request with only the valid input selected can render again

#### Scenario: Reduced stacks
- **WHEN** a dense byte stack has a brief simultaneous MiB peak and lower interval averages
- **THEN** the display retains the MiB unit
- **AND** a delta stack with a larger interval sum can promote to the unit of that sum

#### Scenario: Smoothed automatic area
- **WHEN** smoothing is active on an automatic area, including after a resize
- **THEN** inspection and accessible text preserve the original and smoothed values with the selected precision and unit
- **AND** an estimate without a measured value retains the missing marker and a rate keeps one time basis

#### Scenario: A missing baseline interrupts an area
- **WHEN** a named or family gauge change has an observation without an eligible baseline between two valid results
- **THEN** the area retains a gap across the invalid observation and keeps the isolated results visible, including when smoothing is active
- **AND** only the valid results contribute to the scale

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

### Requirement: Bounded ranked history

The live dashboard and standalone view SHALL finalize one verified ranking across all pages and splits before plotting or deciding threshold eligibility. Limit the combined primary input to 100000 snapshots, 500000 observations and 48000 candidate identities, including empty snapshots and invalid pairs. Exceeding any bound SHALL request a shorter range without publishing partial results or causing another split. Keep normal range, rendering and incident limits. Ranked zoom and Reset SHALL fetch exact verified ranges on both views. Offline reports SHALL calculate exact winners from the complete selected evidence across all pieces without imposing the live cumulative snapshot or observation limits.

#### Scenario: Dense input
- **WHEN** a sharp spike would be hidden by reducing a long range
- **THEN** the spike still determines the maximum score

#### Scenario: Oversized history
- **WHEN** the combined valid subranges exceed a ranking limit
- **THEN** the graph offers a shorter period without presenting an approximate set

#### Scenario: Offline ranking
- **WHEN** the best candidate changes across capture boundaries
- **THEN** the ranking uses the full selected interval and recalculates after zoom

### Requirement: Current and historical operation records

The dashboard and standalone panel SHALL use the latest verified complete snapshot through the selected cutoff. Render headings and typed cells as safe inert text with the stored time distinct from the cutoff. Replace the entire set on refresh. Distinguish empty rows, missing points, zero, empty text and failed reads. Provide history even after completion. The frozen drawer SHALL load verified pages on demand, validating each snapshot including endpoints before success. Use each snapshot's schema and bound expanded content. Preserve access controls, source transitions, paging, timeouts, safe latest and history diagnostics and ordinary scalar tables.

#### Scenario: Completed operation remains inspectable
- **WHEN** a successful empty snapshot follows an operation
- **THEN** the current view shows no operations
- **AND** the earlier observation with all its original cells remains accessible

#### Scenario: Unusable response
- **WHEN** the source supplies malformed records or switches while loading history
- **THEN** no partial or cross-source records are shown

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

### Requirement: Direct dashboard HTTPS

With `https` configured the dashboard SHALL serve only HTTPS with TLS 1.2
or later on `ui.listen`. It SHALL present the configured chain without
requiring a client certificate. Preserve same-origin pages, assets and
data, agent requests, startup with offline agents and graceful shutdown.

#### Scenario: Verified connection
- **WHEN** a client trusts the issuer and opens the dashboard under a name covered by the certificate
- **THEN** it can use the directory, dashboard and embedded assets over the same HTTPS origin even with an unavailable agent

#### Scenario: Reject plaintext
- **WHEN** a client sends HTTP to the HTTPS listener or uses an obsolete TLS version
- **THEN** it receives no dashboard content and the listener remains available for subsequent HTTPS requests

#### Scenario: Lifecycle diagnostics
- **WHEN** the dashboard starts with either transport at INFO or DEBUG
- **THEN** the existing `ready` event includes `scheme=http` or `scheme=https` and the bound address
- **AND** normal shutdown still allows ten seconds to drain requests

#### Scenario: Private errors
- **WHEN** TLS loading or a browser handshake fails
- **THEN** the dashboard uses safe ERROR diagnostics without PEM content, raw TLS errors or private input values and never falls back to HTTP

### Requirement: Sandbox server certificates

The sandbox launcher SHALL provision a private CA and signed server
certificate before stopping or starting services. It SHALL also offer
`--certs-only` without build, process control or database access. The
dashboard SHALL reference the generated server pair and public CA under
the ignored `sandbox/tls/` directory. Private keys MUST be owner-only.
The launcher MUST leave client trust stores alone.

#### Scenario: First launch
- **WHEN** the operator prepares certificates in a clean sandbox
- **THEN** the certificate is valid for server use at localhost, 127.0.0.1 and ::1
- **AND** an optional DNS name or IPv4 address supplied in `YAMA_WEB_HOST` is covered without changing the listener

#### Scenario: Restart or repair
- **WHEN** the operator repeats setup with valid files
- **THEN** the issuer and server pair remain stable
- **AND** missing, mismatched, expiring or incorrectly named server material is replaced using the same valid CA

#### Scenario: Provisioning fails
- **WHEN** the issuer is incomplete, invalid or unusable, the host input is unsafe or certificate preparation fails
- **THEN** setup exits nonzero without silently replacing the issuer, changing trust or stopping or starting services

### Requirement: Dashboard export period

The selected agent's main dashboard SHALL offer an icon-only download
arrow with the accessible name and tooltip Export HTML. It SHALL match
the neighboring controls and come first in the header icon group. It SHALL
open an independent editor matching Custom with local Start, End, timezone
and an Export button. Use the active dashboard zoom, applied custom period
or rolling preset fixed at opening, in that order. Preserve unchanged
fractional instants. Allow editing both bounds without changing live state.
The editor SHALL open in Single period mode. Compare periods SHALL show
editable A and B ranges with their draft durations. Initially offer the
preceding interval of equal length for B when representable. Both periods
SHALL use the same local time validation. Omit line-style keys, scissors,
trim notifications and extra footer explanations. Ignore B in single mode.
Only Export SHALL request a file. There SHALL be no warning or confirmation.

#### Scenario: Find the export action
- **WHEN** the agent dashboard shows category controls
- **THEN** visual and keyboard order is Export HTML, Show All or Hide All, Refresh
- **AND** without categories the download arrow remains immediately before Refresh

#### Scenario: Identify a downloaded report
- **WHEN** the DBA exports a single period from the editor
- **THEN** the suggested filename is `yama-{agent}-{start}-{end}.html` with each bound in browser-local `DDMMYYYYTHHmm` followed by its timezone abbreviation or compact UTC offset
- **AND** an export for agent-example from December 1, 2026 at 11:00 to December 2 at 16:00 in Europe/Moscow suggests `yama-agent-example-01122026T1100MSK-02122026T1600MSK.html`
- **AND** only the agent part may be shortened to fit a filename limit, with the full ID visible inside the file
- **AND** the file keeps exact bounds including seconds and fractions
- **AND** a direct HTTP attachment uses the same naming pattern in UTC

#### Scenario: Export a zoom with another end
- **WHEN** a DBA opens export while zoomed, edits End and selects Export
- **THEN** the file uses the exact zoom start and new end for all panels
- **AND** the online zoom, panel overrides, calendar draft and cadence remain intact

#### Scenario: Invalid or cancelled draft
- **WHEN** a period is invalid, ambiguous without a choice or cancelled
- **THEN** no file is requested and invalid fields have actionable feedback
- **AND** reopening uses the current applied dashboard period

#### Scenario: Rolling preset
- **WHEN** the DBA opens export during a rolling one-hour view
- **THEN** the draft spans one hour and remains fixed while the dashboard refreshes

#### Scenario: Compare two runs
- **WHEN** A spans 11:00 to 12:00 and B spans 09:00 to 10:30
- **THEN** Export keeps both starts and saves A through 12:00 and B through 10:00
- **AND** the suggested filename is `yama-{agent}-{startA}-{endA}-vs-{startB}-{endB}.html` using the effective bounds and single-period stamp rules

#### Scenario: Longer first period
- **WHEN** A is longer than B even across different UTC offsets
- **THEN** both exact starts are preserved and both durations equal the shorter elapsed time, including fractions

#### Scenario: Single mode after editing B
- **WHEN** the user switches back to Single period with an invalid B
- **THEN** only the current A is validated and exported

### Requirement: Complete agent report

One HTML attachment SHALL include every configured panel of that agent
across all categories and ungrouped placement, every selectable series at
original detail, and table histories over each inclusive export period.
A comparison SHALL keep the starts and truncate the longer end before
capture. It SHALL use one admission, deadline and set of report limits,
with independent histories, opening evidence and calculations for each
period. A single report SHALL require no comparison fields.
Preserve ordering, initial disclosure, compact axes, colors, legend and
series choices. Include the verified PostgreSQL metrics source in the
header. Exclude self-monitoring, other agents, credentials, the agent API
and Web UI addresses and other connection settings. Verify the same source and
applicable OS host for every read.
The chosen interval SHALL have no calendar limit. Preserve all observations across history pages and time boundaries, including repeated readings and ties. Stop on cancellation. Preserve existing diagnostic safety.

#### Scenario: Hidden content
- **WHEN** an ungrouped chart has a hidden series and a closed group has never loaded
- **THEN** the recipient can enable the hidden series and inspect the closed group's data

#### Scenario: Failed capture
- **WHEN** the source or pinned host changes, required reads fail, or a limit is exceeded
- **THEN** no partial attachment is offered and the operator receives a useful error
- **AND** a resource error identifies the file limit, an indivisible input, preparation time or temporary storage and offers a relevant remedy

#### Scenario: No observations
- **WHEN** a chart is empty or an OS group is confirmed disabled or unsupported
- **THEN** its distinct state appears alongside other panels in the report

#### Scenario: Reject ambiguous comparison requests
- **WHEN** an export request includes an incomplete, duplicate, incorrectly typed or invalid comparison range
- **THEN** the dashboard rejects it without generating a file

#### Scenario: Independent capture
- **WHEN** a comparison has overlapping periods or a gap between periods
- **THEN** each period has its own chart, threshold, status and table evidence
- **AND** no pair of counter observations is formed across the two histories

#### Scenario: Failure in B
- **WHEN** A succeeds and a required B read fails, changes source or host, or exceeds the remaining budget
- **THEN** the entire export fails without an attachment

#### Scenario: A day of readings
- **WHEN** a typed chart has 5,760 readings after Start at 15-second intervals and the expanded report exceeds 64 MiB within the configured resources
- **THEN** one file covers all 24 hours and every reading, including zeros, can be inspected

#### Scenario: Bounded upstream histories
- **WHEN** the agent can return complete history only in smaller pieces
- **THEN** the file preserves each observation exactly once with its original precision and type
- **AND** a failed required piece or inconsistent source yields no attachment

### Requirement: Offline investigation

The report SHALL operate from disk without any network requests. Identify
the agent, export time, saved bounds, selection and timezone. Support
category controls, panel focus, details, tooltips, crosshairs, legends,
series visibility, compact labels and nested synchronized zoom. Allow
explicit subintervals even with only tables. Reject selections outside
the saved period. Reset SHALL restore the saved bounds. Treat labels and
table contents as inert data. Open only the history needed for displayed panels, selections and history pages. A stale result SHALL NOT replace a newer selection. Provide no live actions.
In a comparison, distinguish A and B in Saved and Viewing. A drag in
either period or an explicit edit of A SHALL select the same elapsed
subinterval of each saved range across all panels. Present tables for
both periods with their own cutoffs and history.

#### Scenario: Identify the database offline
- **WHEN** a recipient opens the file
- **THEN** the header shows the agent ID and the verified `host:port/database` exactly as on the live dashboard, as inert text
- **AND** no connection popover, agent API endpoint or web endpoint is included

#### Scenario: Read the report times
- **WHEN** a recipient opens a report and zooms or resets the selection
- **THEN** a compact table-like summary below the header groups Exported, Saved and Viewing
- **AND** only Viewing changes and exact timestamps remain available
- **AND** the header omits the export timestamp and the summary fits narrow screens

#### Scenario: Short spike
- **WHEN** a recipient narrows a dense interval on one plot and opens another category
- **THEN** both use the same exact selection and reveal original readings when they fit
- **AND** calculations, gaps, units, threshold state, status, omissions and rankings follow the selected window as on the live dashboard

#### Scenario: Table cutoff
- **WHEN** a recipient inspects a table or operation after zoom
- **THEN** each row shows its last reading through the selected end with its stored timestamp
- **AND** history shows the opening and closing states and all readings after the start through the end in newest-first pages of 25, including repeats and viewable record snapshots

#### Scenario: Open offline
- **WHEN** both services are stopped and the file opens from disk
- **THEN** styles, data and interactions work without network requests
- **AND** markup-like values display as text and cannot execute
- **AND** Reset restores the export interval and reload restores the original view

#### Scenario: Navigate a comparison
- **WHEN** a reader zooms in B, zooms again in A and opens a previously closed group
- **THEN** both sides of every opened pair reflect the same elapsed offsets from their own saved starts
- **AND** Reset restores both full saved periods without changing the original saved bounds

#### Scenario: Inspect B history
- **WHEN** a reader opens a table row in B after a range edit
- **THEN** its history and record snapshots use B's evidence and selected cutoffs even if the periods overlap

#### Scenario: Inspect a boundary
- **WHEN** an interval spans adjacent saved pieces
- **THEN** percentages, counter baselines, resets, lookback results, colors, gaps and statistics match the uninterrupted selection
- **AND** tables preserve cutoff readings and page order at the join

#### Scenario: Damaged evidence
- **WHEN** a required saved piece is missing or corrupt
- **THEN** the affected report or panel indicates failure without showing a partial result as complete

### Requirement: Paired chart inspection

For each configured comparison chart the report SHALL display A on the
left and B on the right in one row with the original chart type,
a common Y scale, display unit, colors by
series identity, aligned plotting bounds and a local time axis for each.
Series visibility and compact mode SHALL apply to the pair. Keep original
series statistics accessible. Moving within a plot SHALL position dashed
vertical and horizontal guides styled like the live dashboard at the same
elapsed offset and relative plot height in all displayed charts.
Inspection SHALL keep the series statistics control visible and SHALL NOT
add a separate line of point details below the comparison grid.
A shared legend per pair SHALL identify both readings and their numerical
difference A minus B in matching units where available. Indicate missing
evidence without substituting zero. Keep labels inert and readable at
narrow widths. Clearing inspection SHALL remove linked cursors.

#### Scenario: Read charts side by side
- **WHEN** the DBA opens or expands a chart in a comparison report
- **THEN** A and B have equal plot widths and aligned time axes, with A on the left
- **AND** the shared legend stays below both plots, including after a resize
- **AND** single-period reports and table layout stay unchanged

#### Scenario: Compare a spike in Wait Event Types
- **WHEN** a DBA hovers 35 minutes into a stacked area chart starting at 11:00 with B starting at 09:00
- **THEN** the two plots show 11:35 and 09:35 on their respective timelines
- **AND** the pair shows the counts for each visible wait type, totals and differences
- **AND** other visible charts including those in different categories track the same offset

#### Scenario: Compare different magnitudes
- **WHEN** one period has a larger peak, signed change, threshold or automatic byte or duration unit
- **THEN** both plots have matching ticks and units and retain their own data and threshold spans
- **AND** zoom, resize and visibility changes preserve the common scale

#### Scenario: Inspect a database in either period
- **WHEN** the DBA points at a database in A or B and moves the pointer vertically
- **THEN** both dashed guides track the pointer inside each visible plot, including plots in other categories
- **AND** the shared grid updates A, B and A minus B for each series without repeating a reading below the grid
- **AND** Series statistics stays visible at desktop and narrow widths

#### Scenario: Compare independent series populations
- **WHEN** a member exists only in B or a compared interval lacks a valid reading
- **THEN** the available evidence remains visible and the missing value and difference are unavailable
- **AND** a measured zero remains distinguishable from a gap

#### Scenario: Exit the plot
- **WHEN** the pointer leaves the plots or inspection is interrupted by a redraw
- **THEN** no stale synchronized readings or cursors remain

### Requirement: Bounded offline export resources

The dashboard SHALL admit at most two concurrent exports across agents,
cap incoming settings at 64 KiB, apply one preparation deadline and bound
the final HTML size. It SHALL keep staging private, release temporary
storage on every exit and stop work on cancellation and shutdown.
A successful download SHALL require a complete response.

#### Scenario: Interrupted large download
- **WHEN** a client disconnects during preparation or delivery after temporary storage is used
- **THEN** the dashboard releases that storage and the slot without retaining a downloadable copy

#### Scenario: Capacity
- **WHEN** the configured final size or preparation time is exceeded, or private staging fails
- **THEN** no attachment is offered and a safe error explains the cause without exposing data or paths

#### Scenario: Provisional storage
- **WHEN** a chart's compressed evidence before filtering exceeds `export.max_size`
- **THEN** preparation fails with a distinct temporary chart size message and releases both staging buffers

#### Scenario: Proxy compression
- **WHEN** a proxy recompresses a completed report and changes its HTTP length
- **THEN** the browser verifies the decoded byte count supplied by the dashboard before saving the file
