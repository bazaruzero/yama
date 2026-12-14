## Why

Development assistants start without the DBA's chat history. Existing
documentation covers setup, but the English-only rule for repository
content, the review boundary and the single-commit workflow are easy to
miss during a handoff.

## What Changes

- Add a concise, tool-independent `AGENTS.md` in the repository root with a
  map of YAMA, a way to resume an OpenSpec change and safe testing guidance.
- Link to it from `docs/development.md` for assistants without automatic
  discovery. Explain how to keep review and finalization separate.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `project-documentation` gains a requirement for portable development
  instructions and a handoff that preserves the maintainer's review.

## Non-Goals

Leave the product Quick Start, workflow schema, assistant integrations
and implementation unchanged. Do not introduce new tools or dependencies.

## Impact

Only contributor documentation and this OpenSpec change are affected.
No changes to CLI flags, YAML fields, API responses or on-disk data.
