## Context

The dashboard and standalone chart use the same header template. It renders the process hostname for Web UI, the configured API endpoint for Agent, and verified discovery metadata for Metrics source. The dashboard already has a warm palette and a compact desktop view for standalone charts.

## Goals / Non-Goals

Show the monitored database first and make each service endpoint easy to read and copy. The change covers the shared header's rendering and the Web UI port. Source selection and verification are governed by the existing source history requirements.

## Decisions

- Read the local TCP address already supplied on the HTTP request context. Combine its port with the hostname collected from the process and format the pair with the existing endpoint formatter. This handles explicit and automatically assigned ports and makes the value independent of the incoming HTTP host and proxy headers. Direct handler invocations without a TCP address can display the hostname.
- Use the source as the first item in the shared description list. On wide screens, give it the wider panel with a subtle tint, a decorative database icon and a prominent address. Align the two labeled service rows beside it. On narrow screens, place both service rows beneath the source and wrap long values. Keep the existing source element ID so the verified source and unavailable state continue to display through the same update path.
- Keep row padding compact on narrow screens. On short desktop displays with dense legends, place the timezone beside the date inputs in the existing compact picker layout. This leaves room for the full legend and retains the plot's minimum height.
- Update the versioned stylesheet URL with the shared header styling. Exercise the existing browser fixtures at phone and desktop widths, including the complete standalone plot and legend.

## Risks / Trade-offs

The wider source treatment requires a little more height than the existing text row. Keep the two service rows compact to reserve space for the chart. Descriptions and addresses stay in the document flow so resizing and long values can use additional lines.

## Migration Plan

Deploy the rebuilt `yama-web` binary with the existing configuration. Rolling back the binary restores the previous header.

## Open Questions

None after selection of variant 3.
