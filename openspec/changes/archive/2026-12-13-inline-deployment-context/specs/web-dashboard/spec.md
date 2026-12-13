## Purpose

Keep deployment information visible and free more vertical space for charts.

## MODIFIED Requirements

### Requirement: YAMA logo in the shared page heading

The directory, each dashboard and each standalone chart SHALL display one accessible YAMA heading with a native link to `/`. Its logo SHALL show a coffee-brown ridge rising from a lower left peak to a higher right peak, a copper sun between the peaks and the words “YET ANOTHER MONITORING AGENT” on one line below. The lettering SHALL share the color and width of the ridge. The dashboard and standalone chart header SHALL use two rows of controls. The bottom row SHALL align with the bottom of the logo when both fit side by side. All artwork SHALL load from the dashboard origin without separately installed files or fonts. Existing tab titles and chart controls SHALL remain available.

#### Scenario: Dashboard and chart tab
- **WHEN** an operator views the metrics page and opens a standalone chart
- **THEN** both headings show the same logo
- **AND** each tab retains its own title

#### Scenario: Header controls fit beside the logo
- **WHEN** the dashboard controls fit beside the logo
- **THEN** Dashboard range and its category action occupy the first row and Auto-refresh and Refresh occupy the second
- **AND** selectors and buttons line up in their respective columns with the top and bottom of the group aligned to the standard logo
- **AND** the tab order follows the controls in reading order
- **AND** when all three elements fit, the deployment panel sits between the logo and the two rows of controls with equal space on either side
- **AND** at narrower widths the panel starts below the logo and controls with a uniform gap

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

#### Scenario: Return to the directory
- **WHEN** a viewer activates the logo on a dashboard or standalone chart by keyboard or pointer
- **THEN** the bare agent directory opens without the previous investigation query

#### Scenario: Recognizable home link
- **WHEN** the viewer hovers over the logo or reaches it by keyboard in any of the three views
- **THEN** the logo SHALL visibly respond without changing the position or dimensions of the header
- **AND** the link SHALL retain a visible keyboard focus indicator

#### Scenario: Identify a YAMA tab
- **WHEN** a directory, dashboard or chart opens, including during an agent outage
- **THEN** it SHALL advertise the same embedded, same-origin SVG tab icon with a stylized Y in the YAMA palette
- **AND** the frontend SHALL serve the icon as image/svg+xml without installed fonts or agent requests

### Requirement: Deployment context in chart headers
The dashboard and standalone chart SHALL show a compact deployment panel. **Metrics source** SHALL show the verified PostgreSQL host, port, and database behind the readings. **Web UI** SHALL show the frontend process hostname and bound TCP port. **Agent** SHALL show the configured API host, port and agent ID. When the panel displays the fields side by side, the source and service sections SHALL have equal width. At desktop widths with sufficient space, the panel SHALL fill the space between the logo and the controls, and its divider SHALL bisect the panel. When the controls require additional room, the panel MAY occupy a full row below them. A full-width panel above two columns of charts SHALL keep its divider aligned with the center of their gap. On narrow pages the fields SHALL stack in that order. Labels and full values SHALL be readable and selectable without hover. Standalone desktop charts SHALL retain their viewport fit.

On both pages, **Last updated** SHALL appear directly below the database address inside **Metrics source**. It SHALL retain its existing meaning and placeholder states. It SHALL remain readable and selectable as the source changes or the view narrows. The timestamp SHALL NOT occupy a separate row between the header and the data.

#### Scenario: Three distinct hosts
- **WHEN** the frontend, agent, and PostgreSQL run on separate hosts
- **THEN** both the dashboard and standalone chart show the same three labeled endpoints, with the Metrics source icon and emphasized address on the left and Web UI above Agent in aligned rows on the right at widths that allow side-by-side sections

#### Scenario: Two columns of dashboard charts
- **WHEN** the dashboard displays two columns of chart cards, including after a resize
- **THEN** the panel stays continuous and its divider remains centered in the panel
- **AND** when the panel spans the full dashboard width its divider aligns with the chart gutter

#### Scenario: One column with a side-by-side header
- **WHEN** a standalone chart or a one-column dashboard displays the header sections side by side
- **THEN** the divider bisects the panel

#### Scenario: Web UI behind a reverse proxy
- **WHEN** users reach the Web UI through a proxy on port `443` while `yama-web` listens on port `9081`
- **THEN** Web UI shows the frontend process hostname with port `9081`

#### Scenario: Automatically assigned Web UI port
- **WHEN** `yama-web` starts with `ui.listen` set to `:0`
- **THEN** Web UI shows the port assigned by the operating system

#### Scenario: Agent unavailable before source discovery
- **WHEN** the frontend starts but the agent cannot supply a verified source
- **THEN** Web UI and Agent remain visible, Metrics source reads `Unavailable`, and no unscoped history appears

#### Scenario: Long and literal addresses
- **WHEN** a narrow page displays a long hostname, an IPv6 endpoint, or a database name containing punctuation
- **THEN** the panel stacks source, Web UI, and Agent in that order and each value wraps as needed, remains copyable in full, and fits without horizontal page overflow

#### Scenario: Standalone desktop chart
- **WHEN** an operator opens a chart on its own at a supported desktop viewport size
- **THEN** the deployment panel, chart, and complete legend fit in the viewport

#### Scenario: Desktop header with the usual controls
- **WHEN** the agent dashboard or a standalone chart opens at 1280 or 1920 CSS pixels with ordinary endpoints and the standard refresh choices
- **THEN** one deployment panel fits beside the logo and the controls without overlaps
- **AND** the logo, panel and controls share a row with no extra deployment row
- **AND** the timestamp fits within the standard header height and aligns with the left edge of the database address
- **AND** in the absence of a banner the first category or chart starts 12 CSS pixels below the header at default font size

#### Scenario: A change in displayed panels
- **WHEN** the operator expands a dashboard category, receives data and closes all categories again
- **THEN** the same line under the address goes from a dash to the displayed panels' last update time and back to a dash
- **AND** a standalone chart awaiting its first successful update shows its initial placeholder in the same location

#### Scenario: A change in source availability
- **WHEN** the source becomes unavailable or its address changes
- **THEN** the timestamp line remains under the source, independent of the endpoint text
- **AND** any status banner remains visible between the header and the data

#### Scenario: Expanded control groups
- **WHEN** the operator edits the refresh interval, triggers a validation error or opens a custom period
- **THEN** the information and controls remain readable without clipping or horizontal page scrolling
- **AND** the period editor uses a separate row below the logo, controls and deployment details

#### Scenario: Resizing a narrow view
- **WHEN** a narrow view with the deployment panel below the logo and controls grows to a desktop width that can fit them together
- **THEN** the same source and agent appear between the logo and controls without reloading or losing the selected range
