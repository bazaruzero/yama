## ADDED Requirements

### Requirement: Chart presentation and inspection
The dashboard SHALL render smooth series lines with translucent gradient fills, rounded value ticks and a horizontal grid. Legend chips SHALL retain configured series identity and colors. A pointer over the plot SHALL reveal the nearest sample timestamp and value with a crosshair. Readings SHALL remain accessible to assistive technology.

#### Scenario: Dense window
- **WHEN** a panel displays 360 samples
- **THEN** its curve is continuous without per-sample dots and the operator can inspect an individual reading

#### Scenario: Refresh during inspection
- **WHEN** a successful refresh arrives with the pointer stationary inside the plot
- **THEN** the chart updates and inspection continues at the pointer without a flash

#### Scenario: Empty series
- **WHEN** an earlier configured series has no points
- **THEN** the remaining lines retain their configured palette positions and the legend identifies the empty series

#### Scenario: Collection begins late in the display window
- **WHEN** the earliest sample is in the latter half of the one-hour window
- **THEN** the chart identifies the leading interval without readings, plots observations at their actual times, and keeps the current value easy to distinguish from the minimum and maximum
