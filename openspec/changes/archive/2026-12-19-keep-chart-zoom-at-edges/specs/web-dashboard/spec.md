## Purpose

Let a viewer select a time interval up to either edge of a chart, even when
the mouse moves outside the plot.

## MODIFIED Requirements

### Requirement: Panel-local drag zoom
A desktop mouse drag starting inside a chart plot SHALL select a fixed sub-period. On the dashboard it SHALL initiate shared zoom. On a standalone chart it SHALL remain local to that chart. Each displayed chart SHALL independently reuse loaded original samples without a request when every visible series has explicit complete coverage of the selected inclusive period. Completeness SHALL identify the interval for which all original samples were loaded; the first and last sample timestamps alone SHALL NOT establish it. Averaged intervals SHALL NOT establish original coverage. If any visible series lacks verified complete originals for the selected bounds, including when only interval means are available, the panel SHALL fetch the exact inclusive period through the existing frontend path.

Each local or fetched zoom SHALL re-evaluate both drawing limits on the original data in its own selected bounds. A selection within both limits SHALL use raw timestamp and value inspection. A still-dense selection SHALL compute means from its own original observations at the appropriate interval width. The scale SHALL fit the displayed values and the legend SHALL use original measurements. A completely covered period with zero readings SHALL show the usual no-data state without fetching. A local redraw SHALL preserve the last successful fetch timestamp. Reset SHALL restore the original range and fetch it unless a dynamic panel can restore a fixed period from complete verified original coverage. Manual and automatic refresh SHALL continue retrieving data for the currently selected bounds.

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
- **THEN** each still-dense selection uses interval means, the first selection within both limits shows every original timestamp and value, and Reset fetches the prior range at its own resolution
- **AND** selection, source, chart type and paused polling are preserved on the dashboard and in the standalone view
