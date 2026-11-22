## MODIFIED Requirements

### Requirement: Automatic refresh without reload
The dashboard SHALL refresh using the URL-selected cadence or configured default without reloading the page. It SHALL offer Off, 5s, 10s, 30s, 1m, 5m and custom whole minute or hour intervals from one minute to 24 hours. Invalid selections SHALL use the configured default. Cadence changes SHALL replace URL history.

#### Scenario: New point appears automatically
- **WHEN** automatic refresh is enabled and a new point is collected
- **THEN** it appears within roughly one selected interval

#### Scenario: Pause and manual refresh
- **WHEN** Off is selected
- **THEN** panel and banner polling stop and Refresh now performs one fetch of the current windows

#### Scenario: Fixed period
- **WHEN** a fixed period refreshes
- **THEN** the original bounds are reused

## ADDED Requirements

### Requirement: Visible data freshness
The dashboard SHALL display the local timestamp of successful updates. Failed requests SHALL NOT advance the last successful update indicator.

#### Scenario: Paused data
- **WHEN** polling is paused
- **THEN** the last successful timestamp stays visible
