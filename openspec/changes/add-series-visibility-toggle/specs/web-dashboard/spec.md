## ADDED Requirements

### Requirement: Series visibility selection
On multi-series panels, a plain legend-chip click SHALL isolate that series, and Ctrl or Cmd click SHALL toggle its visibility. All and clicking the sole visible series SHALL restore all series. Hidden series SHALL remain as dimmed readable controls. Selection SHALL persist in the URL across refresh, sharing, history and zoom. Invalid selection SHALL show all series.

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
