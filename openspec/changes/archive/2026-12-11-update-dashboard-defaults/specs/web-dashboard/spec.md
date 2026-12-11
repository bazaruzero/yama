## Purpose

Set the dashboard's initial range and refresh cadence while honoring explicit choices.

## MODIFIED Requirements

### Requirement: Server-side metric retrieval from the agent
The dashboard SHALL query the read-only agent server-side with the effective panel bounds and verified source ID. A named-series panel SHALL fetch once per required series. A dynamic panel SHALL request its full family window once and fetch smaller windows only following a verified dynamic history size refusal. The web frontend SHALL calculate display intervals from verified original readings. The initial page load SHALL use one source for all series and panels. The frontend SHALL verify source ownership of successful responses before using the points. Browser requests SHALL stay on the dashboard origin.

#### Scenario: Browser-origin-only data flow
- **WHEN** the viewer selects a range
- **THEN** the frontend retrieves source-bound data and serves the chart from the dashboard origin

#### Scenario: Agent queried with the default fifteen-minute range
- **WHEN** the dashboard opens without a valid time range selection and source discovery succeeds
- **THEN** the frontend queries inheriting panels for the last fifteen minutes with the verified source ID
- **AND** a subsequent refresh advances both rolling bounds while keeping the same duration

#### Scenario: Agent queried with the one-hour range
- **WHEN** the dashboard opens with `range=1h` and source discovery succeeds
- **THEN** the frontend queries inheriting panels for the last hour with the verified source ID

#### Scenario: Fixed period
- **WHEN** a panel with fixed bounds polls twice with the same current source
- **THEN** both requests use the same inclusive timestamps and source

#### Scenario: Agent cannot establish provenance
- **WHEN** the agent lacks discovery support, returns an invalid descriptor, or cannot prove the expected source for a data response
- **THEN** the affected view shows unavailable data and displays no unverified readings

### Requirement: Automatic refresh without reload
The dashboard SHALL refresh using the URL-selected cadence or configured default without reloading the page during ordinary refresh for an established source. Source establishment and source transitions SHALL follow the source-aware view requirements. The dashboard SHALL offer Off, 5s, 10s, 30s, 1m, 5m and custom whole minute or hour intervals from one minute to 24 hours. An absent or invalid URL cadence SHALL use the configured interval, which defaults to five seconds when omitted. Cadence changes SHALL replace URL history. Choosing **Custom period** SHALL set **Auto-refresh** to **Off** and pause panel and banner polling before Apply.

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

### Requirement: Shareable time range selection
The dashboard SHALL offer 1m, 5m, 15m, 30m, 1h, 3h, 6h, 12h and 24h presets globally and per panel, applying user changes immediately without a full-page reload. Each valid panel selection SHALL override the global selection. Each scope SHALL accept a rolling preset or fixed increasing timestamp pair. Absent or invalid dashboard selections SHALL use the rolling fifteen-minute default. Absent or invalid panel overrides SHALL inherit the dashboard selection. The dashboard SHALL also offer an absolute calendar form that applies both fixed bounds in one action. Invalid form submissions SHALL preserve the last applied range and URL. The URL SHALL reproduce the current selections across navigation, sharing and reload.

#### Scenario: Default range
- **WHEN** a dashboard or standalone chart opens without a valid dashboard range
- **THEN** **Dashboard range** shows **Last 15m** and any inheriting panel uses that rolling window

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
