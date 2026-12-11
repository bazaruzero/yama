## Context

The dashboard server uses one name for each named series in the query, legend, SVG hit regions and zoom data. In the browser, both redraw and sample inspection use that name. The named column layout already recognizes groups using the last dot.

## Goals / Non-Goals

Display consistent short labels wherever operators read a series in an eligible panel, including assistive technology. Keep the configured name as the key for selection, colors and source requests.

## Decisions

- Generalize the existing shared-parent check on the full graph metric list. The returned prefix with its trailing dot drives both short labels and whether column mode stacks. A missing common prefix uses the existing full-name presentation.
- Capture the suffix as a display label on each named chart series. Render it as escaped text in the legend and sample descriptions. Use full names in SVG identity attributes.
- Capture the display labels from the corresponding legend rows during named zoom snapshot setup. Readings and localized interval descriptions find labels by full name. A missing label falls back to the full name. This uses the validated row-to-series correspondence and keeps the browser's coverage payload and dynamic category rules intact.
- The dashboard and standalone chart use the same rendering paths. Deploy with the updated embedded scripts and existing asset query-string versioning.

## Risks / Trade-offs

Checking only selected or populated series would allow labels to change during inspection. The server derives the prefix from the complete graph definition before data requests. Match parents and suffixes case-sensitively and preserve suffix punctuation during escaping. The existing graph naming convention defines the grouping without a metadata request.

## Migration Plan

Deploy the rebuilt `yama-web` binary with the existing configuration. Rolling back the binary restores the earlier label display.

## Open Questions

None identified during the operator's mockup review.
