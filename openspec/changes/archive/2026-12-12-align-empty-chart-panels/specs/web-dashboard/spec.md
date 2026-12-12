## ADDED Requirements

### Requirement: Stable panel geometry across reading states

Adjacent cards in one two-column dashboard row SHALL align their plot areas, time label baselines and bottom edges while both legends are collapsed. First loading, successful empty results, data, recovery and failures SHALL use the same responsive plot dimensions. Opening a legend SHALL add height only to its own card and leave both plot positions unchanged. Stacked cards SHALL use their own natural heights.

#### Scenario: Unequal headers and independent expansion
- **WHEN** one title or its controls wrap and one of the two graphs has no observations
- **THEN** the plots and closed cards align within the row
- **AND** expanding either legend changes only its own card height
- **AND** closing both restores alignment, including after resizing through the single-column breakpoint

#### Scenario: Initial load, failure and recovery
- **WHEN** a visible panel is waiting for its first result or displays an error
- **THEN** the panel shows its loading or error message centered on the horizontal grid with its effective time axis and no numeric Y ticks
- **AND** a subsequent successful result keeps the same collapsed dimensions and restores normal interaction
- **AND** the frame provides no false successful update time, additional history request or invented reading

#### Scenario: Standalone empty view
- **WHEN** an operator opens an empty or unavailable chart in a separate tab
- **THEN** the plot uses the standalone viewport, shows its status and readable time axis and keeps any known legend entries visible without a disclosure control

## MODIFIED Requirements

### Requirement: Panel no-data state

A panel with no readings in its effective interval SHALL identify the interval with a centered message on a horizontal grid, with no dashed box. It SHALL show the normal time ticks for its own bounds, including browser timezone and long-range formatting. It SHALL omit numerical Y labels, plotted data, threshold lines, inspection targets and data gestures while empty. A successful empty named result SHALL preserve configured legend entries with unavailable statistics shown as dashes. Other panels SHALL remain available.

#### Scenario: Metric without data
- **WHEN** a single named metric has no observations within its effective range
- **THEN** the message identifies the selected window and the normal time axis spans that window
- **AND** the legend shows its name and color with dashes for Current, Min, Max and Mean
- **AND** an actual zero reading is displayed as a measured value when available

#### Scenario: Local redraw and server response
- **WHEN** a fixed range, panel override, filter or zoom leaves a named or dynamic chart without drawable observations
- **THEN** the empty grid and time axis match the effective selection whether derived locally or fetched
- **AND** a rate with no valid pair follows the same rule

#### Scenario: Family with no known entries
- **WHEN** no series are known for an empty dynamic family
- **THEN** no series names or statistical values are fabricated
- **AND** any applicable filter recovery action stays available

### Requirement: Independent dashboard legend disclosure

With scripting enabled, each dashboard panel with legend entries SHALL start with its entries collapsed. The control SHALL span the divider below the plot and display only a centered downward chevron between two thin rules, with no visible label, count or palette, including during filtering. Activation SHALL reveal the table inline and point the chevron up. A second activation SHALL close only that panel's legend. A standalone chart SHALL always show its legend entries without the divider or control. A dashboard panel without entries SHALL keep the height of a closed legend control without showing a divider or adding a focus target. A standalone chart without entries SHALL have no legend gap.

The control SHALL support pointer, touch, Enter and Space, provide a panel-specific accessible name and expansion state, and exclude collapsed rows from keyboard navigation. Disclosure SHALL NOT change plot data, inspection, selections, chart links, URLs or history, or request data. Each panel SHALL retain its disclosure state for the loaded dashboard through polling, manual refresh, range changes, series selection, local and fetched zoom and Reset. Panel replacement SHALL preserve keyboard focus on a surviving control or series without moving focus from elsewhere.

#### Scenario: Independent controls and reload

- **WHEN** a dashboard contains a single metric, a named multi-series panel and a dynamic family
- **THEN** all nonempty legends start closed, opening two and closing one leaves only the other open, and reloading the dashboard starts them closed again

#### Scenario: Initial rendering and script availability

- **WHEN** the dashboard renders before its deferred scripts finish loading
- **THEN** no history or legend is fetched for a closed category and each loaded dashboard legend starts collapsed
- **AND** with scripting disabled a viewer can expand a category and use a native chart link to read its server-rendered labeled summaries

#### Scenario: Refresh and navigation

- **WHEN** an operator opens a legend, selects a series, waits for a poll, manually refreshes, changes range, zooms locally or through a request and resets the range
- **THEN** the legend remains open through each redraw, a surviving focused control retains focus, and a separate collapsed legend stays closed
- **AND** the series filter and chart link keep their established behavior regardless of disclosure

#### Scenario: Accessible inspection

- **WHEN** the operator opens a legend with Enter and closes it with Space or activates its divider by touch
- **THEN** the control reports the correct state, closed entries cannot receive keyboard focus and plot inspection still works without opening the legend
- **AND** toggling alone creates no data request or navigation

#### Scenario: Standalone investigation

- **WHEN** a filtered panel with a collapsed legend opens in a separate tab or an operator uses a direct standalone link
- **THEN** the standalone page shows the full legend without a disclosure control, including after refresh or zoom, and leaves the dashboard unchanged

#### Scenario: Empty or unavailable series

- **WHEN** no legend entries exist or an active filter leaves no visible observations
- **THEN** a dashboard panel without entries retains the space of the closed control without an empty divider, and existing messages, warnings and any Show all series action remain available outside the collapsible content
