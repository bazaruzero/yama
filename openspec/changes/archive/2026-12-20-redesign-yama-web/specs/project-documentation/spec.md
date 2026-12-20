## MODIFIED Requirements

### Requirement: First run from the repository home page

The root README SHALL display the YAMA logo, introduce the PostgreSQL agent
and optional web dashboard, provide a self-contained Quick Start and link to the full
documentation. Detailed reference material SHALL live in Markdown under
`docs/`.

#### Scenario: Identify the project

- **WHEN** a reader opens the repository home page
- **THEN** the compact YAMA logo serves as the page heading and the product description follows it directly
- **AND** the heading SHALL show the A5 chart, YAMA and the expansion Yet Another Monitoring Agent with colors suited to the reader’s light or dark theme
- **AND** the logo's alternative text gives the full project name when images are unavailable

#### Scenario: Check collection without the dashboard

- **WHEN** a reader with a fresh checkout and a reachable PostgreSQL database follows the Quick Start
- **THEN** they can identify prerequisites, build the programs, prepare the sample configuration, supply connection settings, start the agent, verify a stored sample and stop the process without starting the dashboard

#### Scenario: View the same metric in a browser

- **WHEN** the reader continues with the optional dashboard
- **THEN** the Quick Start explains how to run it alongside the agent and which agent, category and graph to open with the supplied examples

#### Scenario: The first request has no samples

- **WHEN** the example history request returns an empty array
- **THEN** the Quick Start explains how to retry and where to look if collection has failed
