## Why

Operators use graph descriptions to explain what a panel measures. A description displayed under every title takes vertical space even when the operator already knows what the graph shows.

## What changes

- Put a circled **i** immediately after the title of a graph with a description. Show the configured text in a popover beside the trigger on demand.
- Support hover and keyboard focus for a preview. Activation keeps the text open and a repeated activation, Escape, or an outside click dismisses it.
- Apply the same behavior on the dashboard and the standalone chart page, with one open description per page.
- Describe the presentation in the README and graph configuration example.

## Capabilities

- `web-dashboard` modifies **Dashboard page from graphs config** to specify the placement and behavior of the description control.
- `ui-config` modifies the **Graph with all fields** scenario under **Graphs configuration file** to reflect the rendering of the existing field.

## Non-goals

Graph schema changes, new chart types, metrics and history requests, and storage and agent interfaces.

## Impact

The shared yama-web header, embedded web assets, rendering tests, and documentation are affected. Existing `graphs.yaml` descriptions supply the text as written.
