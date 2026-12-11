## Purpose

Make the series in related PostgreSQL readings easier to scan on the dashboard and standalone charts.

## ADDED Requirements

### Requirement: Display labels for named chart series

A graph with two or more configured named series SHALL use the part after the last dot as each series' display label when all configured series have a nonempty suffix and the same nonempty parent before their last dot. Matching SHALL be case-sensitive and labels SHALL preserve the suffix text. Eligibility SHALL use the full configured list, including hidden, empty, and unavailable series. Other named graphs SHALL display their configured names. Dynamic family graphs SHALL display the recorded category names.

The legend, sample tooltip, and accessible reading and legend descriptions SHALL use the same display label across line, adjacent column, and stacked column charts, for original readings and interval means. This SHALL apply on the dashboard and standalone chart on initial render, refresh, series selection, local redraw, and fetched zoom. Fetching data, selecting series, and sharing URLs SHALL use the full configured names.

#### Scenario: Grouped transactions and wait types

- **WHEN** the Transactions line graph uses `tx.total` and `tx.commits` and Wait Event Types stacks `wet.CPU` and `wet.IO`
- **THEN** their legends and reading descriptions show `total`, `commits`, `CPU`, and `IO`, preserving the case

#### Scenario: Isolating a series

- **WHEN** the operator isolates `tx.total` in the Transactions graph and opens the standalone chart from its link
- **THEN** the active series and the dimmed legend rows keep their short labels and the full name `tx.total` selects the same series in the shared URL

#### Scenario: Different metric groups and single-series graphs

- **WHEN** a graph mixes `tx.total` with `io.total` or with a plain `total`, or a graph configures a single named series `tx.total`
- **THEN** each legend and reading uses its full name

#### Scenario: Dotted parents and dynamic categories

- **WHEN** a named panel uses `db.stats.CPU` and `db.stats.IO` and a dynamic panel reports the keys `db.stats.CPU` and `db.stats.IO`
- **THEN** the named panel shows `CPU` and `IO` while the dynamic panel shows both keys in full

#### Scenario: Sparse data and redrawing an interval

- **WHEN** only one series in a configured named group has readings, the graph refreshes, and the operator zooms from aggregated intervals into individual samples
- **THEN** the tooltip and accessible sample descriptions identify the series by the same short label at both resolutions and any available legend rows use their configured group's short labels
