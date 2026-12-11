## Why

A DBA switching between dashboards or standalone charts needs to recognize the PostgreSQL database behind the readings quickly. The current header gives all three addresses equal emphasis. Its Web UI hostname alone also makes frontend instances on different ports on one machine look identical.

## What Changes

- Give Metrics source the prominent left section of a compact header panel. Place Web UI and Agent in two aligned rows on the right.
- Show the process hostname and bound TCP port for Web UI in the dashboard and standalone chart.
- Stack the source and service rows at narrow widths and display full addresses without hover.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` updates **Deployment context in chart headers** to specify the source-first layout and Web UI endpoint.

## Non-Goals

The scope is the frontend deployment header. Agent discovery, collection, APIs, storage, and configuration contracts remain outside this change.

## Impact

The existing dashboard template and stylesheet serve both views. The frontend obtains its bound port from the HTTP server and documents the endpoint in the README.
