## Purpose

Let an operator open, investigate and share one selected chart independently of the source dashboard.

## ADDED Requirements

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
