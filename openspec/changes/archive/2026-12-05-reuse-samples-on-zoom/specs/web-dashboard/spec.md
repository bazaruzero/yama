## Purpose

Let an operator zoom into original observations already loaded by the browser without fetching them again, while retaining conservative fetch fallback and fresh data on Reset.

## MODIFIED Requirements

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
