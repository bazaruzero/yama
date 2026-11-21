## ADDED Requirements

### Requirement: Browser-local chart time
The dashboard SHALL display axis labels and inspected sample times in the viewing browser’s timezone on initial load and after panel replacement. The tooltip SHALL show the local calendar date and identify the time zone or offset. Server-rendered fallback text SHALL remain UTC.

#### Scenario: Midnight in Moscow
- **WHEN** a Moscow viewer inspects the sample at 2026-10-20T21:00:00Z
- **THEN** the tooltip shows October 21 at 00:00:00 and the corresponding tick shows 00:00

#### Scenario: Viewers share a URL
- **WHEN** UTC and Kolkata viewers open the same dashboard and it refreshes
- **THEN** their respective labels and tooltips keep the correct zero and five-and-a-half-hour offsets

#### Scenario: Daylight saving transition
- **WHEN** a window spans a daylight saving transition
- **THEN** each timestamp uses the offset applicable at its own instant
