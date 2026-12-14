# project-documentation Specification

## Purpose
Help a PostgreSQL operator run YAMA for the first time and find the
settings and procedures needed to operate it.

## Requirements

### Requirement: First run from the repository home page

The root README SHALL display the YAMA logo, introduce the PostgreSQL agent
and optional web dashboard, provide a self-contained Quick Start and link to the full
documentation. Detailed reference material SHALL live in Markdown under
`docs/`.

#### Scenario: Identify the project

- **WHEN** a reader opens the repository home page
- **THEN** the compact YAMA logo serves as the page heading and the product description follows it directly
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

### Requirement: Navigable operating and development guides

The English documentation index SHALL link to topic guides covering the
agent, collection, HTTP API, dashboard, graph configuration, chart use and
development. Local documentation links SHALL resolve from their own pages.

#### Scenario: Configure a metric and a panel

- **WHEN** an operator follows the guides to add a SQL query and display its result
- **THEN** they can find the four example configuration files, relevant fields and defaults, supported result shapes, validation rules and restart instructions
- **AND** the guides show how a metric name maps to a graph and an API request

#### Scenario: Investigate unexpected readings

- **WHEN** a reader investigates missing, stale or unexpected values
- **THEN** the guides explain source selection and history, time windows, API responses and limits, refresh and visibility, and how to distinguish an empty result from a measured zero

#### Scenario: Set up a development checkout

- **WHEN** a contributor starts from the documentation index or the bridge setup link
- **THEN** they can reach the build, test, browser and OpenSpec setup instructions and locate the main project directories
