## Context

The root README, generated commands, client settings and bridge examples
currently mix workstation setup with YAMA's development process. The six
product specifications describe the collector and dashboard only.

## Goals / Non-Goals

Keep one shared workflow that contributors can discover after cloning.
Preserve the schema graph, templates used by that graph, verification
criteria and all product files. Leave Git history and local installations
alone. Translate the remaining templates separately.

## Decisions

1. Keep the project context and bridge in Git. Document the CLI entry
   points and local skill setup in the README. Remove bundled client files
   instead of relocating them to a different client's directory. Use local
   Git excludes for generated files.
2. Describe required skills and platform capabilities directly. Keep the
   bridge version, upstream reference and the exact dependencies between
   stages. Remove client adoption examples and redundant localized copies.
3. Replace machine paths with repository-relative instructions or existing
   environment variables. Preserve dates, results, evidence identifiers,
   caveats and the meaning of historical reports. Removing whole reports
   would lose the basis for earlier decisions.

## Risks / Trade-offs

- Missing shortcuts after a fresh clone → document local provisioning,
  including verification, and exercise planning and apply instructions in
  a disposable copy with no editor files.
- Removing an explicit cloud integration opt-out leaves that preference
  unset. This checkout has no managed cloud files. Keep setup local and
  check the working tree after generating integration files.
- Future schema upgrades can restore client examples → review upstream
  changes against the local bridge and validate before replacing files.

## Migration Plan

Use the documented local setup for any needed shortcuts. Existing changes
and product installations need no migration. Reverting the documentation
and tooling change restores the previous checkout layout.

## Open Questions

None.
