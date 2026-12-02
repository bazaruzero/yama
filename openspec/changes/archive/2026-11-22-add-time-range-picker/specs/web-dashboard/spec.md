## REMOVED Requirements

### Requirement: Fixed one-hour display window
**Reason**: Operators can select a rolling or fixed period.
**Migration**: Existing dashboard URLs retain the rolling one-hour default.

## MODIFIED Requirements

### Requirement: Server-side metric retrieval from the agent
The dashboard SHALL query the existing read-only agent endpoint server-side once per referenced series using the effective panel bounds. Browser requests SHALL stay on the dashboard origin.

#### Scenario: Browser-origin-only data flow
- **WHEN** the viewer selects a range
- **THEN** the frontend retrieves data and serves the resulting chart from the dashboard origin

#### Scenario: Agent queried with the one-hour range
- **WHEN** the dashboard opens without a valid range selection
- **THEN** the frontend queries all configured series for the last hour

#### Scenario: Fixed period
- **WHEN** a panel with fixed bounds polls twice
- **THEN** both requests use the same inclusive timestamps

### Requirement: Panel no-data state
A panel with no readings in its selected interval SHALL show an empty-state message for that interval while other panels remain available.

#### Scenario: Metric without data
- **WHEN** a panel has no observations within its effective range
- **THEN** its empty state identifies the selected window

## ADDED Requirements

### Requirement: Shareable time range selection
The dashboard SHALL offer 1m, 5m, 15m, 30m, 1h, 3h, 6h, 12h and 24h presets globally and per panel, applying user changes immediately without a full-page reload. Each valid panel selection SHALL override the global selection. Each scope SHALL accept a rolling preset or fixed increasing timestamp pair. Invalid selections SHALL fall back to the enclosing scope or the one-hour default. The URL SHALL reproduce the current selections across navigation, sharing and reload.

#### Scenario: Rolling override
- **WHEN** the dashboard uses three hours and one panel overrides it with fifteen minutes
- **THEN** that panel polls for the last fifteen minutes and clearing its override restores three hours

#### Scenario: Browser history
- **WHEN** the viewer navigates back after changing the selected window
- **THEN** the previous selection and its panels are restored

### Requirement: Dense and long-range chart display
The dashboard SHALL bound rendered points per series while retaining first, last and bucket extrema and computing the scale and legend from all in-range readings. Windows of twelve hours or longer SHALL include the local calendar date on axis labels.

#### Scenario: Full day of second-resolution readings
- **WHEN** the viewer selects a day containing an isolated spike
- **THEN** the chart retains the spike, true summary values, accessible hover inspection and date-aware ticks within its rendering budget
