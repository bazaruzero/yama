## Purpose

Keep the grouped agent directory compact and make the time of the last completed availability check easy to find.

## MODIFIED Requirements

### Requirement: Grouped agent directory

A bare GET / SHALL show the grouped agent directory for any positive number of agents. The frontend SHALL render configured information and usable links immediately without waiting on agent requests. It SHALL show the frontend hostname and bound port, agent names, optional descriptions, agent endpoints, health, PostgreSQL sources and environments in the existing warm theme. The table columns SHALL appear in this order — Agent, Environment, Agent endpoint, Metrics source, Status. Missing or blank group labels SHALL belong to Default. Groups SHALL open independently, support expand and collapse all and expose agent and health totals while closed. Start with all groups collapsed and sort by group and agent name. All agents SHALL remain selectable, including during checks and outages.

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

### Requirement: Directory agent availability

While visible the directory SHALL initiate a bounded concurrent check of all configured agents on entry, on manual Refresh and at the independent configured interval. It SHALL display initial Checking, publish each result independently and avoid overlapping passes. Last check SHALL show a dash until the first pass completes and then the local completion time of the most recent finished pass. There SHALL be no countdown, countdown graphic or next-check readout. It SHALL suspend periodic work when hidden. The directory SHALL have no cadence selector. Browsers SHALL contact only the frontend origin. Each check SHALL use only the agent's current source endpoint with that agent's timeout. No history or PostgreSQL queries SHALL be required.

A valid successful descriptor SHALL mean UP and identify the configured PostgreSQL host, port and database. A timeout, transport error, invalid reply or unsuccessful response SHALL mean DOWN. The frontend SHALL retain the most recent verified directory source per agent in memory until restart. During failure it SHALL label this value Last known with the success time or show Unavailable if none exists. Retained metadata SHALL NOT authorize history reads.

#### Scenario: Slow and fast agents
- **WHEN** one agent stalls and another returns its valid configured database
- **THEN** the fast result is visible before the slow request times out and no metric history is read

#### Scenario: Loss, restart and recovery
- **WHEN** an agent first succeeds and then fails
- **THEN** its last successful source and time remain labeled Last known while its status shows DOWN
- **AND** after a frontend restart it shows Unavailable until successful discovery
- **AND** a later success replaces the stale value with the current source and UP

#### Scenario: The browser loses a directory check response
- **WHEN** a page has received a verified source and cannot obtain a valid response for the next check
- **THEN** it retains the previous address and success time as Last known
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
