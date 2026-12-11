## Purpose

Identify the PostgreSQL source and the two service endpoints above the displayed charts.

## MODIFIED Requirements

### Requirement: Deployment context in chart headers
The dashboard and standalone chart SHALL show a compact deployment panel. **Metrics source** SHALL show the verified PostgreSQL host, port, and database behind the readings. **Web UI** SHALL show the frontend process hostname and bound TCP port. **Agent** SHALL show the configured API host and port. On narrow pages the fields SHALL stack in that order. Labels and full values SHALL be readable and selectable without hover. Standalone desktop charts SHALL retain their viewport fit.

#### Scenario: Three distinct hosts
- **WHEN** the frontend, agent, and PostgreSQL run on separate hosts
- **THEN** both the dashboard and standalone chart show the same three labeled endpoints, with the Metrics source icon and emphasized address in the wider left section and Web UI above Agent in aligned rows on the right at wide widths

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
