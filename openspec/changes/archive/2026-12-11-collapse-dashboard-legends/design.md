## Context

Go produces the initial chart and refreshed fragments. The browser can also render named and dynamic charts from local samples. These paths already supply the same series identities, summary classes and buttons. The focused view measures the remaining height for the plot.

## Goals / Non-Goals

Implement variant D for all graph types. Keep summary arithmetic, selection semantics, chart links, polling and source identity unchanged. This work adds no YAML fields, saved preferences or runtime dependencies.

## Decisions

### Share the presentation step

Enhance the existing legend in the common panel restoration path for initial, fetched and local views. Reuse its series nodes and event delegation. One layout avoids separate implementations in four renderers. Keep the server's labeled content readable if scripting is disabled. Use the existing field classes to identify statistics, retain the formatted values and provide accessible column context. Leave gaps for unavailable statistics as explicit dashes. Never interpret a series key as markup.

### Keep disclosure on the page

Associate the choice with the stable panel, independent of the replaced body contents. Use a real button with an accessible name, expansion state and connection to the controlled content. Gate it on dashboard mode and the presence of entries. Restore the presentation before focus restoration and layout. Preserve direct access to warnings and recovery controls. URL parameters would leak a temporary reading preference into shared links.

### Preserve reading space

Use the approved thin divider, borderless compact rows, aligned numbers and wrapping for narrow panels. Keep the standalone plot usable with long lists. Preserve access to every row, ordinary desktop viewport fit and the existing scrolling fallback for short viewports. Avoid horizontal clipping or hiding precision.

## Risks / Trade-offs

The divider intentionally gives no indication of selected counts. Opening it reveals dimmed rows. Polling can replace focused elements, so resolve focus by identity only when appropriate. Repeated restoration of one fragment must not duplicate headers or toggles. Test both named and dynamic local redraws because they bypass the server template.

## Migration Plan

Rebuild and deploy the embedded WebUI. Existing configurations, API contracts, runtime failure handling and shutdown behavior are unchanged. Redeploying the prior binary restores the former presentation.

## Open Questions

None.
