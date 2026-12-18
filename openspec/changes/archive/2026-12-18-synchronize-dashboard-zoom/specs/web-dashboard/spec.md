## Purpose

Let an operator investigate one incident across an agent dashboard while
preserving each panel's independent range and display preferences.

## ADDED Requirements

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
- **WHEN** the original dashboard uses Last 3h, individual panels use Last 15m and an absolute range, and the operator makes two drags on different charts
- **THEN** all panels use the second period and individual range changes are unavailable
- **AND** activating Reset on any chart or in the header restores the original three choices at once, reevaluating rolling periods at request time

#### Scenario: Choose another period
- **WHEN** the operator selects a preset, including the original preset, or applies a valid calendar period while zoomed
- **THEN** the shared selection ends and inheriting panels use the new period while overridden panels recover their original choices
- **AND** merely editing or submitting an invalid period leaves the shared selection and reset destinations intact

#### Scenario: Return to an unfinished calendar entry
- **WHEN** the operator opens Custom period over Last 3h, enters a draft, zooms twice and selects Reset in the same document
- **THEN** during zoom the calendar stays visible and shows the most recent selection
- **AND** after Reset the charts return to their original ranges and the open calendar shows the draft that preceded the first zoom
- **AND** the menu shows Custom period, polling stays paused and the draft remains unapplied

#### Scenario: Reopen a draft after choosing a preset
- **WHEN** the operator edits one calendar bound during zoom, chooses Last 1h and opens Custom period again
- **THEN** the calendar retains the edited value and the exact untouched instant, including fractional seconds
- **AND** the inherited range remains Last 1h until the operator applies a different period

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

## MODIFIED Requirements

### Requirement: Decimal chart summaries and range mean
Tooltip and legend values SHALL display large numbers in full decimal notation. For recorded metric values, the current, minimum, maximum and tooltip displays SHALL retain their existing precision. Y-axis captions SHALL use the existing display by default and MAY use the explicitly selected per-panel compact view. Caption formatting SHALL NOT alter metric values, axis domains or summary arithmetic. Each visible named series or dynamic category with readings SHALL show its minimum, maximum and arithmetic mean over its own observations within the effective panel range, before display averaging. A named rate series SHALL use valid unrounded rates from pairs inside that range. A stacked series SHALL use its individual values, independent of the other layers. A measured zero SHALL count. A named series with no usable observations SHALL have no numeric range statistics. The effective range SHALL use the active dashboard zoom first, then a valid panel override, then the dashboard selection. Means SHALL display two decimal places, with halfway values rounded away from zero. Out-of-range readings and missing observations SHALL NOT contribute.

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

### Requirement: Shareable time range selection
The dashboard SHALL offer 1m, 5m, 15m, 30m, 1h, 3h, 6h, 12h and 24h presets globally and per panel, applying user changes immediately without a full-page reload. Outside dashboard zoom each valid panel selection SHALL override the global selection. A valid dashboard zoom SHALL temporarily override both. Each scope SHALL accept a rolling preset or fixed increasing timestamp pair. Absent or invalid dashboard selections SHALL use the rolling fifteen-minute default. Absent or invalid panel overrides SHALL inherit the dashboard selection. The dashboard SHALL also offer an absolute calendar form that applies both fixed bounds in one action. Invalid form submissions SHALL preserve the last applied range and URL. The URL SHALL reproduce the current selections across navigation, sharing and reload.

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
- **WHEN** the operator selects the already applied standard preset while the calendar is open without dashboard zoom
- **THEN** the calendar closes without changing the applied range, charts, URL, or history or issuing a request

#### Scenario: Open the custom period form from Dashboard range
- **WHEN** the operator chooses the enabled **Custom period** entry immediately after **Last 24h** in **Dashboard range**
- **THEN** the dashboard opens or keeps open the form and shows **Custom period** in the menu while retaining the applied range and charts
- **AND** if polling was enabled, entering it replaces only the refresh cadence in the current URL with `refresh=off`; if already Off, the URL remains unchanged
- **AND** entering it adds no history entry and issues no request
- **AND** the entry remains available in the same position after Apply and preset changes, and panel range selectors retain their existing options

### Requirement: Panel-local drag zoom
A desktop mouse drag inside a chart plot SHALL select a fixed sub-period. On the dashboard it SHALL initiate shared zoom. On a standalone chart it SHALL remain local to that chart. Each displayed chart SHALL independently reuse loaded original samples without a request when every visible series has explicit complete coverage of the selected inclusive period. Completeness SHALL identify the interval for which all original samples were loaded; the first and last sample timestamps alone SHALL NOT establish it. Averaged intervals SHALL NOT establish original coverage. If any visible series lacks verified complete originals for the selected bounds, including when only interval means are available, the panel SHALL fetch the exact inclusive period through the existing frontend path.

Each local or fetched zoom SHALL re-evaluate both drawing limits on the original data in its own selected bounds. A selection within both limits SHALL use raw timestamp and value inspection. A still-dense selection SHALL compute means from its own original observations at the appropriate interval width. The scale SHALL fit the displayed values and the legend SHALL use original measurements. A completely covered period with zero readings SHALL show the usual no-data state without fetching. A local redraw SHALL preserve the last successful fetch timestamp. Reset SHALL restore the original range and fetch it unless a dynamic panel can restore a fixed period from complete verified original coverage. Manual and automatic refresh SHALL continue retrieving data for the currently selected bounds.

The selected bounds SHALL persist in the URL and browser history. The underlying panel selections and series visibility SHALL remain intact. Accidental drags shorter than eight screen pixels and releases outside the plot SHALL leave the view unchanged. A refresh SHALL NOT replace the plot during a gesture, and a superseded response SHALL NOT overwrite a completed local zoom.

#### Scenario: Precise drill-down
- **WHEN** a viewer drags over five minutes within a day of second-resolution readings
- **THEN** that panel renders the selected five-minute fixed period with all approximately 300 readings and its re-fitted vertical scale

#### Scenario: Complete hour reused without polling
- **WHEN** polling is paused and a viewer selects five minutes within an hour for which all visible series have complete original samples
- **THEN** that panel redraws without making any network requests of its own, the same scale and summaries as rendering those original samples for the selected bounds, and hover identifies the original sample time and value
- **AND** the selected bounds create one history entry while underlying range preferences and series selections remain intact

#### Scenario: Incomplete visible series
- **WHEN** any visible series offers only interval means or has partial, unknown, missing or invalid original coverage for the selection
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

#### Scenario: Cancelled gesture
- **WHEN** a drag is too small or ends outside the plot
- **THEN** panel and URL state remain unchanged

#### Scenario: Wide, narrower and raw on the same graph

- **WHEN** an operator with refresh Off selects successively smaller periods of a dense chart, then resets it
- **THEN** each still-dense selection uses interval means, the first selection within both limits shows every original timestamp and value, and Reset fetches the prior range at its own resolution
- **AND** selection, source, chart type and paused polling are preserved on the dashboard and in the standalone view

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

### Requirement: Grouped agent directory

A bare GET / SHALL show the grouped agent directory for any positive number of agents. The frontend SHALL render configured information and usable links immediately without waiting on agent requests. It SHALL show the frontend hostname and bound port, agent names, optional descriptions, agent endpoints, health, PostgreSQL sources and environments in the existing warm theme. The table columns SHALL appear in this order — Agent, Environment, Agent endpoint, Agent status, Metrics source. Each row SHALL match the column order. Agent status SHALL describe the result of the agent API check. Missing or blank group labels SHALL belong to Default. Groups SHALL open independently, support expand and collapse all and expose agent and health totals while closed. Start with all groups collapsed and sort by group and agent name. All agents SHALL remain selectable, including during checks and outages.

Search SHALL match names, descriptions, endpoints and sources without case sensitivity. Users SHALL be able to combine search with group, environment and All, UP or DOWN filters, sort within groups, clear filters and distinguish empty results. Filter edits SHALL reveal matching groups. Check results SHALL respect the current controls and disclosure choices. Keyboard, pointer and narrow displays SHALL support selection and readable addresses.

The directory SHALL group the YAMA logo, Agents title, Web UI address, last check time and controls in a compact header. On wide desktops the search, environment selector, group selector, counted status switch, expansion action and Refresh SHALL share one horizontal row beside the identity. The directory SHALL omit the overall agent and group summary above the sections. It SHALL retain per-group counts and the counts for All, UP and DOWN. At smaller sizes the controls SHALL reflow without overlap or horizontal page scrolling.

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

#### Scenario: A wide directory
- **WHEN** the directory opens at 1500 or 1920 CSS pixels with a typical frontend hostname and up to 100 configured agents
- **THEN** all primary controls align in one row next to the logo and identification
- **AND** Last check appears directly below Web UI
- **AND** the first collapsed group starts 12 CSS pixels after the header at default text size without a separate totals row

#### Scenario: Working with limited space
- **WHEN** an operator resizes the directory, applies filters, expands groups or encounters no results
- **THEN** the available controls and full frontend address remain readable and accessible
- **AND** clearing the search and clearing all filters remain distinct actions
- **AND** a phone user retains access to sorting when results exist

#### Scenario: Compare an agent check with its database address
- **WHEN** the operator expands a group on the Agents page
- **THEN** the fourth column is Agent status and the last data column is Metrics source
- **AND** each header sorts its corresponding values and remains aligned with its cells as check results arrive
