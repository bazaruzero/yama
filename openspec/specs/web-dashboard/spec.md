## Purpose

Defines the frontend's dashboard server: it turns any running, unmodified agent's read-only metric API into a live, Grafana-style web page with a light warm theme, served by a standalone binary, including refresh behavior and degraded states.

## Requirements

### Requirement: Chart peak headroom
The vertical chart domain SHALL reserve at least eight percent of the observed value span above the highest visible reading before rounding its upper bound to a human-friendly tick. A flat series SHALL retain a readable expanded domain. Summary values SHALL reflect the observations.

#### Scenario: Peak coincides with a rounded tick
- **WHEN** a chart contains values from 1 to 2
- **THEN** its upper tick is above 2 and its reported maximum remains 2

### Requirement: Decimal chart summaries and range mean
Tooltip and legend values SHALL display large numbers in full decimal notation, preserving their existing precision. Y-axis captions SHALL use the existing display by default and MAY use the explicitly selected per-panel compact view. Caption formatting SHALL NOT alter metric values, axis domains or summary arithmetic. Each visible series with readings SHALL show its arithmetic mean over all observations within that panel's effective range, before rendering decimation. The effective range SHALL use the panel override when present and otherwise the dashboard selection. Means SHALL be rounded to the nearest whole number, with half values rounded away from zero. Hidden series and out-of-range observations SHALL NOT contribute.

#### Scenario: Large current value
- **WHEN** a visible series has a current value of 1809010
- **THEN** the legend shows 1809010 in decimal notation

#### Scenario: Mean across a selected period
- **WHEN** a selected window contains readings 2 and 4
- **THEN** that series shows mean 3, including when other ranges contain different readings or the parent chart is decimated

#### Scenario: Compact captions preserve full readings
- **WHEN** compact mode displays a tick for 12000 as 12K
- **THEN** a sample of 12000 retains its existing full decimal tooltip and legend formatting, with unchanged numeric domain and original sample positions

### Requirement: Dashboard page from graphs config
The system SHALL serve a single dashboard page in HTML at the root path on the configured listen address, rendering one panel per graph defined in the graphs config, ordered as configured — regardless of how many series a graph references. Each panel SHALL show the graph's title and description and a line chart of its metric series: a single line when the graph references one series, and one line per referenced series when it references several. Multi-series charts SHALL assign each series a distinct color from a fixed repeating palette and SHALL show a per-series legend (series name and current value) below the chart; single-series charts SHALL show the existing min/max/current legend. All series in one panel SHALL share one absolute y-axis (no normalization). The page SHALL use a light warm color theme, panels SHALL be laid out at most two per row (stacking to one on narrow screens). All page assets (styles and scripts) SHALL be served by the frontend itself, with no requests to external hosts. The frontend SHALL start and serve the page even when the agent is unreachable.

#### Scenario: Dashboard renders all configured panels
- **WHEN** the graphs config defines three graphs and the browser opens the dashboard root
- **THEN** the page shows three panels in configuration order, each with its title and description

#### Scenario: Multi-series graph renders one panel
- **WHEN** a graph references three series and data exists for all of them
- **THEN** the dashboard renders one panel containing three differently-colored lines with a legend naming each series and its current value, instead of three separate panels

#### Scenario: Partial no-data series in a multi-series panel
- **WHEN** a graph references two series and only one has data points in the display window
- **THEN** the panel renders the line for the series with data, the per-series legend names both series, and other panels are unaffected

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
The dashboard SHALL query the read-only agent endpoint server-side once per required series using the effective panel bounds and the verified source ID. The initial page load SHALL use one source for all series and panels. The frontend SHALL verify source ownership of successful responses before using the points. Browser requests SHALL stay on the dashboard origin.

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
The dashboard SHALL render smooth series lines with translucent gradient fills, rounded value ticks and a horizontal grid. Legend chips SHALL retain configured series identity and colors. A pointer over the plot SHALL reveal the nearest sample timestamp and value with a crosshair. Readings SHALL remain accessible to assistive technology.

#### Scenario: Dense window
- **WHEN** a panel displays 360 samples
- **THEN** its curve is continuous without per-sample dots and the operator can inspect an individual reading

#### Scenario: Refresh during inspection
- **WHEN** a successful refresh arrives with the pointer stationary inside the plot
- **THEN** the chart updates and inspection continues at the pointer without a flash

#### Scenario: Empty series
- **WHEN** an earlier configured series has no points
- **THEN** the remaining lines retain their configured palette positions and the legend identifies the empty series

#### Scenario: Collection begins late in the display window
- **WHEN** the earliest sample is in the latter half of the one-hour window
- **THEN** the chart identifies the leading interval without readings, plots observations at their actual times, and keeps the current value easy to distinguish from the minimum and maximum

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
The dashboard SHALL bound rendered points per series while retaining first, last and bucket extrema and computing the scale and legend from all in-range readings. Windows of twelve hours or longer SHALL include the local calendar date on axis labels.

#### Scenario: Full day of second-resolution readings
- **WHEN** the viewer selects a day containing an isolated spike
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
On multi-series panels, a plain legend-chip click SHALL isolate that series, and Ctrl or Cmd click SHALL toggle its visibility. Clicking the sole visible series SHALL restore all series. Hidden series SHALL remain as dimmed readable controls. Selection SHALL persist in the URL across refresh, sharing, history and zoom. Invalid selection SHALL show all series.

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
