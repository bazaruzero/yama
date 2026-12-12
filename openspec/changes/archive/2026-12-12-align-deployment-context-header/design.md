## Context

The dashboard and standalone chart share the deployment markup in `internal/web/server/templates/dashboard.tmpl`. The panel and chart grid span the same width on the dashboard.

## Goals / Non-Goals

Center the panel divider above the two-column chart gap while preserving the panel's hierarchy, the stacked layout, and the standalone desktop viewport fit. The change is confined to presentation.

## Decisions

- Use two equal, zero-minimum grid tracks in `.deployment-context`, matching the sizing rule in `main.grid`. The equal chart tracks and their central gap already share the panel's center.
- Keep the existing breakpoints. At 640 CSS pixels and below the header stacks, and at 900 CSS pixels and below the dashboard cards stack. The divider stays centered whenever the header has two sections, including on the standalone chart.
- Update the shared stylesheet URL revision to `deployment-context-alignment-1` so browsers fetch the new rule. Verify the visible geometry using bounding rectangles and a tolerance of one CSS pixel.

## Risks / Trade-offs

The source has less room on side-by-side layouts. The zero minimum and existing address wrapping let long endpoints flow within their sections. The browser suites check the phone layout and the complete desktop chart and legend.

## Migration Plan

Deploy the rebuilt `yama-web` binary with the existing configuration. Deploy the previous binary to restore the former split.
