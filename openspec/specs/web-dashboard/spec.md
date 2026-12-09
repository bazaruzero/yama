## Purpose

Defines the frontend's dashboard server: it turns any running, unmodified agent's read-only metric API into a live, Grafana-style web page with a light warm theme, served by a standalone binary, including refresh behavior and degraded states.

## Requirements

### Requirement: Chart peak headroom
The vertical chart domain SHALL reserve at least eight percent of the observed value span above the highest visible reading before rounding its upper bound to a human-friendly tick. A flat series SHALL retain a readable expanded domain. Summary values SHALL reflect the observations.

#### Scenario: Peak coincides with a rounded tick
- **WHEN** a chart contains values from 1 to 2
- **THEN** its upper tick is above 2 and its reported maximum remains 2

### Requirement: Decimal chart summaries and range mean
Tooltip and legend values SHALL display large numbers in full decimal notation. The current, minimum, maximum and tooltip displays SHALL retain their existing precision. Y-axis captions SHALL use the existing display by default and MAY use the explicitly selected per-panel compact view. Caption formatting SHALL NOT alter metric values, axis domains or summary arithmetic. Each visible named series or dynamic category with readings SHALL show its arithmetic mean over all its observations within the effective panel range, before rendering reduction. The effective range SHALL use the panel override when present and otherwise the dashboard selection. Means SHALL display two decimal places, with halfway values rounded away from zero. Out-of-range readings and missing observations SHALL NOT contribute.

#### Scenario: Large current value
- **WHEN** a visible series has a current value of 1809010
- **THEN** the legend shows 1809010 in decimal notation

#### Scenario: Mean across a selected period
- **WHEN** the selected window contains readings 1, 1 and 2 for a series or category
- **THEN** its legend shows mean 1.33 on the initial render and after browser-local redraws covering the same readings

#### Scenario: Compact captions preserve full readings
- **WHEN** compact mode displays a tick for 12000 as 12K
- **THEN** a sample of 12000 retains its existing full decimal tooltip and legend formatting, with unchanged numeric domain and original sample positions

### Requirement: Dashboard page from graphs config
The system SHALL serve a single HTML dashboard page at the root path on the configured listen address, with one titled panel per configured graph, in configuration order. A named metric graph SHALL render one line per referenced series by default. With columns selected, a named multi group SHALL render stacked columns, and other named series SHALL render side-by-side columns on a common zero baseline. Series SHALL share a common absolute Y axis. The panel SHALL use the configured series order, show the single-series min/max/current legend or a multi-series identity and current-value legend, and render only one panel for any size of series list. A dynamic family graph SHALL render stacked areas by default and stacked columns when selected. The configured display SHALL apply to the initial dashboard, focused chart tab, refreshed panels, and browser-local redraws.

Each panel with a nonblank configured `description` SHALL show a circled **i** button immediately after the title on the dashboard and in the standalone chart view. The description SHALL start hidden. Omitted, empty, and whitespace-only descriptions SHALL use the same compact header without the button. The popover SHALL show the configured text and its line breaks as plain text, retain the plot position, and keep the text readable in narrow views.

Hover or keyboard focus SHALL preview the description. A user SHALL be able to move the pointer onto the preview without dismissing it. Click, tap, or keyboard activation SHALL keep the description open. Repeated activation, Escape, or an outside click or tap SHALL dismiss it until a fresh interaction. Escape SHALL preserve focus on the trigger or return it there from the description. Opening another graph's description SHALL close the previous one. The button SHALL have an accessible name identifying the graph and expose its expanded state and association with the description.

Showing or hiding the description SHALL preserve the applied chart state, URL and plotted data. A panel body refresh SHALL preserve the header and its open description. The configured text SHALL be available when chart data or the agent is unavailable.
When the trigger leaves the viewport, a pinned description SHALL become hidden and resume when the trigger returns, provided it has not been dismissed. If focus was in the description when it becomes hidden, focus SHALL return to the trigger without scrolling the page.

Each named series SHALL use its configured `color_hex` within its graph when supplied. Otherwise it SHALL use the fixed repeating palette at its position in the full configured list, including positions occupied by hidden, overridden, or empty series. Its line and translucent gradient, column, legend marker, and tooltip marker SHALL use the same base color. Different graphs MAY use different overrides for the same series. The effective color SHALL persist through refresh, visibility changes, zoom, and history navigation. Dynamic category colors SHALL continue to follow the existing automatic assignment.

The dashboard SHALL retain the light warm theme, at most two panels per row, and one panel per row on narrow screens. The frontend SHALL serve all assets itself and start even when the agent is unreachable.

#### Scenario: Dashboard renders all configured panels
- **WHEN** the graphs config defines three graphs and the browser opens the dashboard root
- **THEN** the page shows three panels in configuration order, each with its configured title and a description control if it has description text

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
- **THEN** the dashboard renders one panel containing three differently colored lines with a legend naming each series and its current value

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
The dashboard SHALL query the read-only agent server-side with the effective panel bounds and verified source ID. A named-series panel SHALL fetch once per required series. A dynamic panel SHALL fetch its family snapshots once per load. The initial page load SHALL use one source for all series and panels. The frontend SHALL verify source ownership of successful responses before using the points. Browser requests SHALL stay on the dashboard origin.

#### Scenario: Browser-origin-only data flow
- **WHEN** the viewer selects a range
- **THEN** the frontend retrieves source-bound data and serves the chart from the dashboard origin

#### Scenario: Agent queried with the one-hour range
- **WHEN** the dashboard opens without a valid time range selection and source discovery succeeds
- **THEN** the frontend queries all configured series for the last hour with the verified source ID

#### Scenario: Fixed period
- **WHEN** a panel with fixed bounds polls twice with the same current source
- **THEN** both requests use the same inclusive timestamps and source

#### Scenario: Agent cannot establish provenance
- **WHEN** the agent lacks discovery support, returns an invalid descriptor, or cannot prove the expected source for a data response
- **THEN** the affected view shows unavailable data and displays no unverified readings

### Requirement: Automatic refresh without reload
The dashboard SHALL refresh using the URL-selected cadence or configured default without reloading the page during ordinary refresh for an established source. Source establishment and source transitions SHALL follow the source-aware view requirements. The dashboard SHALL offer Off, 5s, 10s, 30s, 1m, 5m and custom whole minute or hour intervals from one minute to 24 hours. Invalid selections SHALL use the configured default. Cadence changes SHALL replace URL history. Choosing **Custom period** SHALL set **Auto-refresh** to **Off** and pause panel and banner polling before Apply.

#### Scenario: New point appears automatically
- **WHEN** automatic refresh is enabled and the established source has a new point
- **THEN** it appears within roughly one selected interval without reloading the page

#### Scenario: Pause and manual refresh
- **WHEN** Off is selected
- **THEN** all recurring panel, banner, and source polling stop and Refresh now triggers manual revalidation for the current windows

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

### Requirement: Panel no-data state
A panel with no readings in its selected interval SHALL show an empty-state message for that interval while other panels remain available.

#### Scenario: Metric without data
- **WHEN** a panel has no observations within its effective range
- **THEN** its empty state identifies the selected window

### Requirement: Backend connectivity state and automatic recovery
When the agent cannot be reached, the system SHALL keep serving the dashboard and show a visible error. Recovery SHALL verify the source before resuming data display. Recovery for an established, unchanged source SHALL occur without a frontend restart or page reload. Initial source establishment or a source transition can reload the view as required by the source-aware view rules.

#### Scenario: Agent stops mid-session
- **WHEN** the dashboard is open and the agent process is stopped
- **THEN** the page shows a visible backend-unreachable indication at the next refresh

#### Scenario: Automatic recovery after agent restart
- **WHEN** the agent becomes reachable again with the same source
- **THEN** panels resume showing current data and the indication clears without restarting or reloading an already established view

### Requirement: Chart presentation and inspection
Named-series graphs in standard mode SHALL render smooth lines with translucent gradient fills. Charts SHALL use rounded value ticks and a horizontal grid. Legend chips SHALL retain each series' identity and color. A pointer over the plot SHALL reveal the nearest plotted sample timestamp with a crosshair and list the visible readings recorded at that exact timestamp. The chart SHALL highlight the matching legend entries. A single reading SHALL use the existing series and value format. Readings SHALL remain accessible to assistive technology.

When a graph sets `transparency`, the percentage SHALL set the opacity of its plotted line strokes, solid column and stack fills, and sample marks, using each series' configured or palette color. This applies to named lines, single and adjacent named columns, named stacked columns, dynamic stacked areas, and dynamic stacked columns. Named line fills SHALL remain gradients, fading to zero opacity at the baseline. Their peak opacity SHALL be the configured percentage multiplied by 18% for one visible series or 9% for several. At `0`, the data marks SHALL remain invisible during inspection. Axes, grid, crosshair, controls, legend, tooltip, and reported readings SHALL retain their normal presentation. Column highlighting SHALL respect an explicit opacity, and a graph with the field omitted SHALL retain its existing appearance at rest and during inspection. Opacity SHALL be consistent on the dashboard and in the standalone chart across refresh, selection changes, and local or fetched redraws.

#### Scenario: Dense window
- **WHEN** a panel displays 360 samples
- **THEN** its curve is continuous without per-sample dots and the operator can inspect an individual reading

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
- **WHEN** the earliest sample is in the latter half of the one-hour window
- **THEN** the chart identifies the leading interval without readings, plots observations at their actual times, and keeps the current value easy to distinguish from the minimum and maximum

#### Scenario: Graph-local column intensity
- **WHEN** two graphs show the same series in columns and only one sets `transparency: 100`
- **THEN** that graph shows fully opaque columns in their base colors and the other retains its standard 70% opacity at rest and 100% opacity while inspected

#### Scenario: Fully transparent data remains inspectable
- **WHEN** a graph with readings sets `transparency: 0` and the operator inspects a timestamp
- **THEN** the data marks stay invisible while the crosshair, legend, and tooltip show the usual inspection and readings

#### Scenario: Partial opacity survives redrawing
- **WHEN** a graph sets `transparency: 50` and is opened on the dashboard or in a standalone chart
- **THEN** its line strokes, solid bar and stack fills, or sample marks render at 50% opacity through refresh and zoom
- **AND** a named line gradient peaks at 4.5% with several visible series and 9% when only one is visible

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
The dashboard SHALL offer 1m, 5m, 15m, 30m, 1h, 3h, 6h, 12h and 24h presets globally and per panel, applying user changes immediately without a full-page reload. Each valid panel selection SHALL override the global selection. Each scope SHALL accept a rolling preset or fixed increasing timestamp pair. Invalid URL selections SHALL fall back to the enclosing scope or the one-hour default. The dashboard SHALL also offer an absolute calendar form that applies both fixed bounds in one action. Invalid form submissions SHALL preserve the last applied range and URL. The URL SHALL reproduce the current selections across navigation, sharing and reload.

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
- **AND** selecting **Custom period** again reopens the calendar with those draft values

#### Scenario: Choosing the already applied preset hides the calendar
- **WHEN** the operator selects the already applied standard preset while the calendar is open
- **THEN** the calendar closes without changing the applied range, charts, URL, or history or issuing a request

#### Scenario: Open the custom period form from Dashboard range
- **WHEN** the operator chooses the enabled **Custom period** entry immediately after **Last 24h** in **Dashboard range**
- **THEN** the dashboard opens or keeps open the form and shows **Custom period** in the menu while retaining the applied range and charts
- **AND** if polling was enabled, entering it replaces only the refresh cadence in the current URL with `refresh=off`; if already Off, the URL remains unchanged
- **AND** entering it adds no history entry and issues no request
- **AND** the entry remains available in the same position after Apply and preset changes, and panel range selectors retain their existing options

### Requirement: Dense and long-range chart display
On named-series charts the dashboard SHALL bound rendered points per series while retaining first, last and bucket extrema and computing the scale and legend from all in-range readings. Windows of twelve hours or longer SHALL include the local calendar date on axis labels.

#### Scenario: Full day of second-resolution readings
- **WHEN** the viewer selects a day containing an isolated spike on a named-series chart
- **THEN** the chart retains the spike, true summary values, accessible hover inspection and date-aware ticks within its rendering budget

### Requirement: Visible data freshness
The dashboard SHALL display the local timestamp of successful updates. Failed requests SHALL NOT advance the last successful update indicator.

#### Scenario: Paused data
- **WHEN** polling is paused
- **THEN** the last successful timestamp stays visible

### Requirement: Panel-local drag zoom
The dashboard SHALL allow a desktop mouse drag inside a chart plot to select a fixed sub-period and immediately re-render that panel. It SHALL reuse loaded original samples without a request when every visible series has explicit complete coverage of the selected inclusive period. Completeness SHALL identify the interval for which all original samples were loaded; the first and last sample timestamps alone SHALL NOT establish it. If any visible series was downsampled, has only partial coverage, or has unknown or invalid coverage, the panel SHALL fetch the selected period through the existing frontend path.

Local rendering SHALL calculate the scale and summaries from all original samples within the selected period and preserve original sample timestamps and hover readings. A completely covered period with zero readings SHALL show the usual no-data state without fetching. A local redraw SHALL preserve the last successful fetch timestamp. Reset SHALL fetch the restored original range; manual and automatic refresh SHALL continue retrieving data for the currently selected bounds.

The selected bounds SHALL persist in the URL and browser history. Other panel selections and series visibility SHALL remain intact. Accidental drags shorter than eight screen pixels and releases outside the plot SHALL leave the view unchanged. A refresh SHALL NOT replace the plot during a gesture, and a superseded response SHALL NOT overwrite a completed local zoom.

#### Scenario: Precise drill-down
- **WHEN** a viewer drags over five minutes within a day of second-resolution readings
- **THEN** that panel renders the selected five-minute fixed period with all approximately 300 readings and its re-fitted vertical scale

#### Scenario: Complete hour reused without polling
- **WHEN** polling is paused and a viewer selects five minutes within an hour for which all visible series have complete original samples
- **THEN** the panel redraws with zero network requests, the same scale and summaries as rendering those original samples for the selected bounds, and hover identifies the original sample time and value
- **AND** the selected bounds create one history entry while other panel ranges and series selections remain intact

#### Scenario: Incomplete visible series
- **WHEN** any visible series was downsampled, is only partially covered, or has unknown, missing, or invalid coverage for the selection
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
- **WHEN** the viewer resets a zoomed panel
- **THEN** the panel returns to its prior range and fetches it, evaluating a restored rolling range at the new request time, and Back can restore the zoomed period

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

#### Scenario: Cancelled gesture
- **WHEN** a drag is too small or ends outside the plot
- **THEN** panel and URL state remain unchanged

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
The dashboard SHALL provide labeled calendar and time inputs for the start and end of an absolute dashboard period, supporting one-second precision and displaying the browser timezone beside the inputs. Draft edits SHALL leave the applied charts and URL unchanged. A successful Apply SHALL record the resolved instants in the existing RFC 3339 `from` and `to` URL parameters, create one browser history entry, and immediately refresh only inheriting panels. Existing panel overrides, series selections, zoom reset state, refresh cadence, and unrelated URL parameters SHALL be preserved. A fixed URL SHALL populate the inputs in the viewing browser's local time. Leaving a populated bound unchanged SHALL preserve its exact original instant, including fractional seconds.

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
- **WHEN** the operator edits both calendar fields and then applies a valid period while another panel has its own range and series selection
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
Each panel SHALL provide an accessible native link that opens its chart in a new tab. The link SHALL identify the panel and reproduce its effective range, visible series, cadence and zoom-reset context without access to the source tab. It SHALL follow the existing dashboard/panel range precedence, invalid-selection fallback, precision and series-selection rules. Rolling ranges SHALL remain rolling; fixed bounds SHALL retain their exact instants.

The link SHALL be an icon-only new-tab control immediately after Reset, with matching button styling, a descriptive accessible name and a tooltip. The standalone page SHALL render only the selected panel in the available viewport width and height with the existing controls. On ordinary desktop viewports, the whole chart and visible legend SHALL fit without page scrolling. Axis labels SHALL retain a readable screen font size and plot strokes SHALL retain their weight as the plot geometry adapts. Very short viewports or expanded controls MAY require page scrolling to preserve usable controls and a readable minimum plot; content SHALL NOT be clipped to force a fit.

Its requests SHALL retrieve only that panel's visible series. Range, series, zoom, Reset and cadence changes SHALL update that page's URL and chart under the existing rules without altering the source tab's URL or selections. Link addresses SHALL reflect applied state changes before activation or copying, including local zoom without a fetch. Unapplied drafts SHALL NOT alter the linked range. Initial server-rendered links SHALL also be usable before JavaScript initialization. Resizing SHALL NOT fetch metrics or change the applied URL, bounds, samples or series. Hover and zoom SHALL use the adapted plot coordinates for fetched and locally rendered charts.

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
- **AND** very long decimal axis values retain a usable plot and drag zoom; compact axis display text may be used without changing sample values, tooltips or summaries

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

### Requirement: Per-panel compact Y-axis view
Each dashboard and standalone panel SHALL have a default-off square compact-label toggle with a centered inward-arrow icon before the Reset/new-tab pair. It SHALL use the existing orange active styling when enabled, without a checkmark or reserved checkmark space, and provide an accessible pressed state, English name/tooltip and keyboard operation. Each panel SHALL be independent. There SHALL be no new graph configuration fields, unit captions or unit conversion.

Exactly one `p.<graph name>.compact=1` value SHALL enable the mode; absence, invalid or repeated values SHALL disable it. Toggling Off SHALL remove that parameter. The selected mode SHALL survive reload, history and copied/new-tab URLs, with unrelated panel state excluded from the selected chart's link. Existing raw-query and exact-name behavior SHALL remain intact.

Changing mode SHALL update the current captions and view history without a metric request or change to cadence, selected period, series, source coverage, samples, domain, paths or legend values. Existing interrupted-request recovery remains valid when cancelling an invalidated drag. The choice SHALL persist through no-data/error states, successful refreshes, pending responses and local zoom. Exact raw tick values SHALL remain available independently of visible captions and accessible when abbreviated.

Compact captions SHALL use decimal K/M/B/T suffixes at 10^3/10^6/10^9/10^12, with fractions below 1000 retained in decimal form and zero normalized to 0. Signs SHALL be preserved. Initial scaled precision SHALL be at most two fractional digits, with half-away-from-zero rounding, trimmed zeroes and suffix promotion. Common precision SHALL increase as needed to distinguish neighboring distinct ticks; round-trip fallback SHALL prevent unresolved collisions. Values at 10^15 and above SHALL use canonical scientific captions. Go and browser renderers SHALL agree, including threshold and negative cases. Caption fitting in standalone pages SHALL use raw values and preserve usable hover/zoom geometry.

#### Scenario: Independent default-off controls
- **WHEN** two graphs display identical data and only one toggle is activated
- **THEN** only that graph has orange active styling and compact captions; the other retains current display and state

#### Scenario: Zero, fractions, signs and thresholds
- **WHEN** ticks include 0, 0.25, 999.5, 1000, 12000 and -12000
- **THEN** compact captions include 0, 0.25, 999.5, 1K, 12K and -12K respectively

#### Scenario: Rounding and distinguishable neighbors
- **WHEN** scaled captions round across a suffix boundary or large neighboring ticks initially collide
- **THEN** suffix promotion and additional precision retain meaningful distinct labels; 1125 displays 1.13K and 1000000/1000001 remain distinguishable

#### Scenario: Immediate display-only action
- **WHEN** an operator toggles a paused chart, including a dense chart without reusable sample arrays
- **THEN** captions, active styling and its URL update without browser/agent metric requests, while original readings, paths, selection, cadence and summaries remain unchanged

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
- **WHEN** existing graphs YAML is loaded or unsupported compact/unit fields are supplied
- **THEN** existing configuration behavior is preserved and unsupported fields remain rejected

### Requirement: Deployment context in chart headers
The dashboard and standalone chart SHALL display **Web UI**, **Agent**, and **Metrics source**. The Web UI value SHALL identify the process host, the Agent value SHALL show the configured API host and port, and the Metrics source value SHALL show the verified PostgreSQL host, port, and database associated with the displayed data. The labels and values SHALL remain readable without hover, including after wrapping on a narrow page. Standalone desktop charts SHALL retain their viewport fit.

#### Scenario: Three distinct hosts
- **WHEN** frontend, agent, and PostgreSQL run on separate hosts
- **THEN** the header labels show the three separate roles in both full and standalone views

#### Scenario: Agent unavailable before source discovery
- **WHEN** the frontend starts but the agent cannot supply a verified source
- **THEN** Web UI and Agent remain visible, Metrics source is unavailable, and no unscoped history appears

#### Scenario: Long and literal addresses
- **WHEN** the header displays a long hostname, an IPv6 endpoint, or a database name containing punctuation
- **THEN** the value is legible and copyable without causing horizontal page overflow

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

### Requirement: Stacked dynamic family observations
A dynamic stacked panel SHALL use verified snapshots in its effective range. At each plotted timestamp, the stack SHALL sum only present visible observations, in descending value order from bottom to top. Equal values SHALL use ascending exact UTF-8 category order. Each layer SHALL represent its own category value and retain its category identity and color when its position changes. When selected, stacked columns SHALL be separate timestamp-aligned bars. The panel SHALL omit layers for absent categories, leave a gap at a successful empty snapshot, and show isolated positive observations at their recorded timestamps. Recorded zeros SHALL remain available in inspection. Stacked columns SHALL omit painted shapes for recorded zeros. Stacked areas SHALL mark recorded zeros. It SHALL provide source-proven exact times and original category readings in inspection. Legend categories SHALL include those observed anywhere in the range. The legend SHALL display a current value only when a category has a reading in the latest successful snapshot, including explicit zero. An absent latest value SHALL leave the name, color, visibility control, and range statistics displayed. Summaries SHALL exclude absent observations and include explicit zero.

Stacked rendering SHALL support non-negative observations of one base type in the selected range. The panel SHALL explain a mixed observed base type, a negative visible sample or a non-finite stack total without silently transforming values. The chart SHALL use a shared set of rendered timestamps and preserve membership, zero boundaries, and category extrema within continuous membership through plot reduction. It SHALL show a shorter-range state if required snapshots exceed 1,000 timestamps or 16,000 plotted observations. Latest and summary values SHALL use the complete verified range. The panel SHALL distinguish a range with no snapshots from successful snapshots with no categories and a filter with no selected categories.

#### Scenario: Counts determine each column's order
- **WHEN** a sample reports Lock equal to 10, IO equal to 5, and CPU equal to 3
- **THEN** its stacked column shows Lock at the bottom, IO next, and CPU at the top
- **AND** hovering within the painted Lock band identifies Lock and reports 10
- **AND** a later column orders its categories by its own readings and retains their colors

#### Scenario: Category disappears and returns
- **WHEN** Lock has value 8 at T1, is absent at T2, and has value 4 at T3
- **THEN** its layer breaks at T2 and inspection offers its own measured values only at its observed times

#### Scenario: A lower layer disappears while the stack remains active
- **WHEN** a lower category disappears between two snapshots with visible observations on a stacked area chart
- **THEN** every layer transitions at the shared midpoint and the observed stack fills from the baseline to its total on both sides
- **AND** inspection supplies no reading for the missing category at the second snapshot

#### Scenario: Empty snapshot is a gap and zero is inspectable
- **WHEN** a successful empty snapshot is followed by a snapshot with CPU equal to zero
- **THEN** the empty result breaks the stack, the zero remains inspectable without a painted column segment or marker, and absent legend categories have no current value displayed

#### Scenario: Stable history through changing membership
- **WHEN** a family reorders rows, adds a category or stops returning one
- **THEN** previously observed categories keep their identities and colors, and they remain in the legend while their history is in range

#### Scenario: Wait categories on both sides of a band
- **WHEN** the `wait_activity` chart includes `Client` and `Lock` with `LWLock` between them
- **THEN** each category has a distinct color in its band and legend, and local zoom keeps those colors

#### Scenario: Signed sample or cumulative value
- **WHEN** a selected family contains a negative visible reading or contains non-negative cumulative counters
- **THEN** the panel explains the negative-value case and renders the cumulative case with its original values

#### Scenario: Range spans a base type change
- **WHEN** the selected range contains nonempty gauge and counter snapshots for the family
- **THEN** the panel explains the type change and a period with one observed base type renders normally

#### Scenario: Dense activity has changing membership
- **WHEN** the original range exceeds the detail of the plot
- **THEN** reduction retains shared snapshot boundaries and observed gaps, or the panel asks for a shorter range if those boundaries cannot fit

#### Scenario: Composition spike with a constant total
- **WHEN** a category reaches an extremum while other categories offset it and the stack total is unchanged
- **THEN** reduction retains that category's extremum within the uninterrupted run, or the panel presents the shorter-range state if required samples exceed the plot limits

#### Scenario: Latest snapshot has no reading for a category
- **WHEN** a category was observed earlier in the selected period and is absent from the latest successful snapshot
- **THEN** its legend entry displays the name, color, visibility control, and range statistics without a current-value element or placeholder

#### Scenario: Latest successful snapshot is empty
- **WHEN** the selected range ends on a successful empty snapshot after earlier observations
- **THEN** the legend retains the observed categories and their range statistics with no current values

### Requirement: Source-proven dynamic panel retrieval
A dynamic panel SHALL verify the selected family, requested time bounds, snapshot validity, and source proof before displaying data. An unavailable dynamic route, invalid payload, range-limit or overload response SHALL show a panel state appropriate to the failure. A verified range-limit or overload response SHALL NOT mark the agent unreachable. Ordinary panels SHALL continue to render verified data for the current source. A verified source conflict SHALL invalidate old data from all panels and follow the existing source transition rules. The frontend SHALL process at most two dynamic histories at once and SHALL include admission wait in the existing agent timeout.

#### Scenario: Old agent or invalid family response
- **WHEN** a dynamic route is unavailable or returns invalid snapshots while ordinary data proves the current source
- **THEN** the dynamic panel explains the data failure and ordinary panels remain usable

#### Scenario: Source conflict in a mixed dashboard
- **WHEN** dynamic or ordinary requests for A overlap a verified switch to B
- **THEN** the whole assembled view or outgoing display is invalidated and neither renderer presents A's readings under B

#### Scenario: Accepted shorter range
- **WHEN** a wide dynamic request is refused by the history limit and the viewer narrows the time bounds
- **THEN** the limit state stays local to the affected panel, and a successful verified response replaces it with the requested chart

#### Scenario: Concurrent dynamic panels
- **WHEN** more dynamic panels need data than the frontend can process at once
- **THEN** admission waits within each existing timeout and releases capacity after completion or cancellation

### Requirement: Dynamic series selection and investigation state
Dynamic legends SHALL support click-to-isolate and Ctrl/Cmd visibility toggles. The default and exclusion views SHALL show newly observed categories. An explicit inclusion filter SHALL keep its exact identities when categories leave and reenter the range. Restore-all SHALL be available when an active filter leaves no visible observations. The filter SHALL remain scoped to its family and preserve exact UTF-8 identity in shared URLs, history and native chart links. An invalid, oversized or different-family filter SHALL restore all. An edit generating a request target larger than 8 KiB in the current view or native link SHALL keep its prior selection and show a sharing-size message. Restoring all SHALL be available.

Dynamic panels SHALL support existing range, calendar, refresh, Reset, browser history, standalone chart and compact-axis behavior. A local zoom SHALL use only complete original snapshots for the requested inclusive bounds and verified panel, family and source. Otherwise it SHALL fetch that period through the source-bound fragment path. Local rendering SHALL preserve original snapshot membership, gap geometry, numeric values, state and freshness semantics.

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
A column panel for a named multi group SHALL render one column for each plotted timestamp. It SHALL place the present visible series from bottom to top in configured order. A segment SHALL use its series color and represent its recorded value in the stack. A missing observation SHALL contribute no segment. A recorded zero SHALL contribute no painted shape and SHALL remain inspectable and included in its series statistics. The domain SHALL include visible totals across the selected range. Tooltips and named series statistics SHALL retain their individual values and formatting.

Server reduction SHALL choose a shared set of timestamps, preserving the observed membership and zero transitions within the plot budget. Browser-local zoom SHALL use complete source-bound readings within the same plotting limits. The panel SHALL explain a negative visible sample, a non-finite total, or a range whose required detail exceeds the plot budget.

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
- **THEN** the visible readings form stacks in the configured order and inspection reports the individual measured values

#### Scenario: Unsupported stack range
- **WHEN** a visible sample is negative or a column total is non-finite
- **THEN** the panel explains why the range cannot be stacked and keeps the series controls available

### Requirement: Horizontal threshold lines
For a graph that renders a plot with thresholds, the shared Y axis SHALL include the visible data and each configured value while preserving existing tick rounding, column baselines and headroom for data. For stacks, the visible data bounds SHALL account for the total height of the visible segments. Each threshold SHALL extend across the plot at the corresponding Y value with its configured or default color and line style. Its paint SHALL be independent of graph transparency and series colors. At rest, the line SHALL be the sole visual representation of each threshold. Series legend entries and summaries SHALL reflect observations. An empty threshold list SHALL use the ordinary chart scale, and empty or unavailable ranges SHALL use the corresponding panel message.

Hovering near a threshold anywhere along its span SHALL show its label and numeric value, or just its value if unlabeled, near the pointer. A dashed gap SHALL support inspection. The tooltip SHALL display label content as plain text, fit the viewport and dismiss its threshold detail when the pointer leaves the line. At a shared location, the tooltip SHALL make the threshold and sample readings available together. Keyboard focus and touch SHALL provide access to threshold details. Escape SHALL dismiss the detail. Tapping elsewhere SHALL dismiss the touch detail. Thresholds SHALL allow ordinary drag zoom through their line locations.

These behaviors SHALL apply to named lines, named single and adjacent columns, named stacked columns, and dynamic stacked areas and columns in the dashboard and standalone chart. Thresholds SHALL follow the plotted geometry after refresh, series visibility changes, browser-local and fetched redraws, and resizing.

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
