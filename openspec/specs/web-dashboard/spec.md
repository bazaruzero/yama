## Purpose

Defines the frontend's dashboard server: it turns any running, unmodified agent's read-only metric API into a live, Grafana-style web page with a light warm theme, served by a standalone binary, including refresh behavior and degraded states.

## Requirements

### Requirement: Chart peak headroom
The vertical chart domain SHALL reserve at least eight percent of the observed value span above the highest visible reading before rounding its upper bound to a human-friendly tick. A flat series SHALL retain a readable expanded domain. Summary values SHALL reflect the observations.

#### Scenario: Peak coincides with a rounded tick
- **WHEN** a chart contains values from 1 to 2
- **THEN** its upper tick is above 2 and its reported maximum remains 2

### Requirement: Decimal chart summaries and range mean
Chart values SHALL display large numbers in full decimal notation. Each visible series with readings SHALL show its arithmetic mean over all observations within that panel's effective range, before rendering decimation. The effective range SHALL use the panel override when present and otherwise the dashboard selection. Means SHALL be rounded to the nearest whole number, with half values rounded away from zero. Hidden series and out-of-range observations SHALL NOT contribute.

#### Scenario: Large current value
- **WHEN** a visible series has a current value of 1809010
- **THEN** the legend shows 1809010 in decimal notation

#### Scenario: Mean across a selected period
- **WHEN** a selected window contains readings 2 and 4
- **THEN** that series shows mean 3, including when other ranges contain different readings or the parent chart is decimated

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
The dashboard SHALL query the existing read-only agent endpoint server-side once per referenced series using the effective panel bounds. Browser requests SHALL stay on the dashboard origin.

#### Scenario: Browser-origin-only data flow
- **WHEN** the viewer selects a range
- **THEN** the frontend retrieves data and serves the resulting chart from the dashboard origin

#### Scenario: Agent queried with the one-hour range
- **WHEN** the dashboard opens without a valid range selection
- **THEN** the frontend queries all configured series for the last hour

#### Scenario: Fixed period
- **WHEN** a panel with fixed bounds polls twice
- **THEN** both requests use the same inclusive timestamps

### Requirement: Automatic refresh without reload
The dashboard SHALL refresh using the URL-selected cadence or configured default without reloading the page. It SHALL offer Off, 5s, 10s, 30s, 1m, 5m and custom whole minute or hour intervals from one minute to 24 hours. Invalid selections SHALL use the configured default. Cadence changes SHALL replace URL history.

#### Scenario: New point appears automatically
- **WHEN** automatic refresh is enabled and a new point is collected
- **THEN** it appears within roughly one selected interval

#### Scenario: Pause and manual refresh
- **WHEN** Off is selected
- **THEN** panel and banner polling stop and Refresh now performs one fetch of the current windows

#### Scenario: Fixed period
- **WHEN** a fixed period refreshes
- **THEN** the original bounds are reused

### Requirement: Panel no-data state
A panel with no readings in its selected interval SHALL show an empty-state message for that interval while other panels remain available.

#### Scenario: Metric without data
- **WHEN** a panel has no observations within its effective range
- **THEN** its empty state identifies the selected window

### Requirement: Backend connectivity state and automatic recovery
When the agent cannot be reached, the system SHALL show a visible indication of the backend problem on the page, SHALL keep serving the dashboard, and SHALL recover automatically — resuming data display and clearing the indication — once the agent becomes reachable again, without a frontend restart or page reload.

#### Scenario: Agent stops mid-session
- **WHEN** the dashboard is open and the agent process is stopped
- **THEN** the page shows a visible backend-unreachable indication at the next refresh

#### Scenario: Automatic recovery after agent restart
- **WHEN** the agent becomes reachable again after an outage
- **THEN** panels resume showing current data and the backend-unreachable indication clears, without restarting the frontend or reloading the page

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
The dashboard SHALL offer 1m, 5m, 15m, 30m, 1h, 3h, 6h, 12h and 24h presets globally and per panel, applying user changes immediately without a full-page reload. Each valid panel selection SHALL override the global selection. Each scope SHALL accept a rolling preset or fixed increasing timestamp pair. Invalid selections SHALL fall back to the enclosing scope or the one-hour default. The URL SHALL reproduce the current selections across navigation, sharing and reload.

#### Scenario: Rolling override
- **WHEN** the dashboard uses three hours and one panel overrides it with fifteen minutes
- **THEN** that panel polls for the last fifteen minutes and clearing its override restores three hours

#### Scenario: Browser history
- **WHEN** the viewer navigates back after changing the selected window
- **THEN** the previous selection and its panels are restored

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
The dashboard SHALL allow a desktop mouse drag inside a chart plot to select a fixed sub-period and immediately re-fetch and re-render that panel. The selected bounds SHALL persist in the URL and browser history. Other panel selections SHALL remain intact. Accidental drags shorter than eight screen pixels and releases outside the plot SHALL leave the view unchanged. A refresh SHALL NOT replace the plot during a gesture.

#### Scenario: Precise drill-down
- **WHEN** a viewer drags over five minutes within a day of second-resolution readings
- **THEN** that panel renders the selected five-minute fixed period with all approximately 300 readings and its re-fitted vertical scale

#### Scenario: Reset and history
- **WHEN** the viewer resets a zoomed panel
- **THEN** the panel returns to its prior range and Back can restore the zoomed period

#### Scenario: Zoom while refreshing
- **WHEN** a zoomed panel refreshes in a non-UTC browser
- **THEN** it retains fixed bounds, correct local-time labels and hover inspection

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
