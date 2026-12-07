## MODIFIED Requirements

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

### Requirement: Backend connectivity state and automatic recovery
When the agent cannot be reached, the system SHALL keep serving the dashboard and show a visible error. Recovery SHALL verify the source before resuming data display. Recovery for an established, unchanged source SHALL occur without a frontend restart or page reload. Initial source establishment or a source transition can reload the view as required by the source-aware view rules.

#### Scenario: Agent stops mid-session
- **WHEN** the dashboard is open and the agent process is stopped
- **THEN** the page shows a visible backend-unreachable indication at the next refresh

#### Scenario: Automatic recovery after agent restart
- **WHEN** the agent becomes reachable again with the same source
- **THEN** panels resume showing current data and the indication clears without restarting or reloading an already established view

## ADDED Requirements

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
