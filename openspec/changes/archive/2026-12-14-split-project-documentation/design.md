## Context

One long README serves new users, DBAs configuring two processes, API
clients and contributors. The four checked-in YAML examples already pair
a single enabled metric with a working panel.

## Goals / Non-Goals

Provide a short first run and direct routes to complete reference material.
Keep the project usable from a checkout and on GitHub without a site
generator. Leave the binaries, examples and workflow rules alone.

## Decisions

1. Start the agent first and verify a stored sample with curl. Offer the
   web UI as an optional second process. Use the shipped defaults for
   filenames and identify the local-only listen settings. A directory
   health check alone cannot verify collection.
2. Organize `docs/README.md` by task. Separate agent settings, metric SQL,
   API usage, dashboard setup, graph definitions, chart controls and
   development. A single manual would retain the long navigation path.
   Use relative links to the original examples and related sections.
3. Keep configuration and runtime failure advice beside the relevant
   settings. Explain when a failure stops startup, skips one collection
   or leaves a panel empty. Move contributor setup and design tokens to
   the development guide and link there from the bridge.

## Risks / Trade-offs

- Moving headings breaks old section bookmarks. Update live inbound links
  and check file names and fragments from each linking page.
- Splitting examples can separate a graph from its query. Walk through a
  matching pair and compare the guides with the current loaders and examples.
- Runtime defaults may differ from a local trial. Distinguish the supplied
  bind addresses from the suggested loopback settings.

## Migration Plan

Publish the pages together. Existing installations need no action.
Reverting the documentation change restores the old page layout.

## Open Questions

None.
