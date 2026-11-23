## ADDED Requirements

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
