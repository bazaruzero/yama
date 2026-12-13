## ADDED Requirements

### Requirement: YAMA logo in the shared page heading

The dashboard and standalone chart SHALL display one accessible YAMA heading. Its logo SHALL show a coffee-brown ridge rising from a lower left peak to a higher right peak, a copper sun between the peaks and the words “YET ANOTHER MONITORING AGENT” on one line below. The lettering SHALL share the color and width of the ridge. The header SHALL use two rows of controls. The bottom row SHALL align with the bottom of the logo when both fit side by side. All artwork SHALL load from the dashboard origin without separately installed files or fonts. Existing tab titles and chart controls SHALL remain available.

#### Scenario: Dashboard and chart tab
- **WHEN** an operator views the metrics page and opens a standalone chart
- **THEN** both headings show the same logo
- **AND** each tab retains its own title

#### Scenario: Header controls fit beside the logo
- **WHEN** the dashboard controls fit beside the logo
- **THEN** Dashboard range and its category action occupy the first row and Auto-refresh and Refresh occupy the second
- **AND** selectors and buttons line up in their respective columns with the top and bottom of the group aligned to the standard logo
- **AND** the tab order follows the controls in reading order
- **AND** the deployment information starts below them with a uniform gap

#### Scenario: Chart without categories
- **WHEN** a standalone chart opens
- **THEN** Dashboard range is above Auto-refresh with Refresh to the right of Auto-refresh
- **AND** the category action is absent

#### Scenario: Agent or image unavailable
- **WHEN** the agent is offline
- **THEN** the logo is still available from the frontend
- **AND** if the image cannot load the heading still identifies YAMA

#### Scenario: Limited space
- **WHEN** the operator uses a narrow phone or a desktop chart with twelve series and an open period picker
- **THEN** the header keeps its controls accessible without horizontal page scrolling
- **AND** at 1280 by 720 desktop pixels the chart and complete legend still fit the viewport

## MODIFIED Requirements

### Requirement: Independent graph categories

The dashboard SHALL render each populated category once as a full-width rounded disclosure with a left chevron, plain text name, visible keyboard focus and no graph count. The open row SHALL use a downward chevron, warm background and left accent. The closed row SHALL use a rightward chevron. The entire row SHALL toggle its own charts with pointer, touch, Enter or Space and expose its state to assistive technology. Collapsed controls SHALL be outside the tab order. Default SHALL appear first when populated. Other groups SHALL follow first occurrence in configuration order. Each SHALL retain the responsive two-column grid with one column on narrow screens.

The dashboard SHALL start every document with all categories collapsed. Expansion SHALL leave the URL and history unchanged. With at least one category there SHALL be exactly one bulk button to the right of **Dashboard range** in the first row, above **Refresh** in the second row. It SHALL read **Show All** when any category is closed, and **Hide All** when every category is open. The standalone view SHALL have **Refresh** without category controls.

#### Scenario: Nonadjacent categories
- **WHEN** file entries in order are A in Sessions, B in Waits, C without a category and D in Sessions
- **THEN** Default, Sessions and Waits appear in that order, all closed
- **AND** opening Sessions shows A followed by D

#### Scenario: All assigned or no graphs
- **WHEN** all graphs belong to named categories other than Default
- **THEN** Default is absent
- **AND** when no graphs are configured there are neither category rows nor a bulk control

#### Scenario: Legacy file
- **WHEN** all graphs in a nonempty file omit category
- **THEN** only Default appears and it starts collapsed

#### Scenario: Bulk control and manual operation
- **WHEN** the viewer opens several groups independently and uses Show All
- **THEN** all remaining groups open and the button changes to Hide All
- **AND** closing one manually leaves the others open and restores Show All
- **AND** reopening it manually restores Hide All, which closes every group

#### Scenario: Keyboard and reload
- **WHEN** the viewer opens a row with Enter and closes it with Space
- **THEN** its state and chevron follow the actions and the next Tab skips the hidden chart controls
- **AND** a fresh page load restores the URL selections with all categories closed
