## Purpose

Allow an operator to select an incident period in browser-local calendar time while preserving the existing shareable range behavior.

## MODIFIED Requirements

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

### Requirement: Automatic refresh without reload
The dashboard SHALL refresh using the URL-selected cadence or configured default without reloading the page. It SHALL offer Off, 5s, 10s, 30s, 1m, 5m and custom whole minute or hour intervals from one minute to 24 hours. Invalid selections SHALL use the configured default. Cadence changes SHALL replace URL history. Choosing **Custom period** SHALL set **Auto-refresh** to **Off** and pause panel and banner polling before Apply.

#### Scenario: New point appears automatically
- **WHEN** automatic refresh is enabled and a new point is collected
- **THEN** it appears within roughly one selected interval

#### Scenario: Pause and manual refresh
- **WHEN** Off is selected
- **THEN** panel and banner polling stop and Refresh now performs one fetch of the current windows

#### Scenario: Fixed period
- **WHEN** a fixed period refreshes
- **THEN** the original bounds are reused

#### Scenario: Choosing Custom period pauses polling
- **WHEN** the operator chooses **Custom period** with polling enabled
- **THEN** **Auto-refresh** switches to **Off** and the current history entry records `refresh=off` while retaining the other URL parameters
- **AND** opening issues no request, and scheduled panel and banner polling stop
- **AND** applying the period or selecting a standard preset keeps Off in effect unless the operator explicitly selects a cadence

#### Scenario: Loading a shared fixed link retains its cadence
- **WHEN** a viewer loads a fixed period URL with an explicit refresh cadence
- **THEN** the calendar opens and the dashboard refreshes at the URL-selected cadence

## ADDED Requirements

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
