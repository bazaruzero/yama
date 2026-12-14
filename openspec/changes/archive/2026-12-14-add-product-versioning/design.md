## Context

YAMA builds two static Go programs from one module. Operators may run
them on different hosts. Each command already parses flags before loading
configuration. The repository uses one active change and holds its single
commit until the maintainer has reviewed the implementation.

## Goals / Non-Goals

Identify either executable offline, including review builds. Check that
each functional change advances the shared number exactly once. Leave
network protocols, the dashboard UI and release publishing alone.

## Decisions

1. Embed the root `VERSION` in a small root Go package imported by both
   commands. This keeps direct builds and Make builds consistent without
   generated files or linker arguments. The bridge's own version is
   unrelated. Keep the supported API generation separately at `v1`.
2. Read Go's embedded build settings for the Git revision and modified
   flag. Show the first seven hex digits. Mark local changes with both
   `-dev` and `dirty`. When no revision is available, show `unknown`
   and retain any recorded modification flag. Share the formatting and
   structured startup fields. Handle the flag immediately after parsing,
   before startup logging or any external access.
3. Put one plain `Version impact: <kind>` line in the active proposal.
   A Go repository test checks the version format and, with an active
   proposal, derives the expected target from the committed `HEAD:VERSION`.
   HEAD stays at the starting commit until archival. Expose the uncached
   check as `make check-version` and include it in the normal test suite.
   Check again before archival while the proposal is active. With no
   active proposal, validate the file without requiring Git history.
4. Use `initial` only for the absent baseline, `none` for unchanged
   behavior, `patch` for fixes, `minor` for features and `breaking` for
   incompatible changes. Breaking changes increment minor in 0.x and
   major thereafter. Use `stable` only for an approved transition from
   0.x to 1.0.0. Reset lower fields on every increment. Document the
   rationale and the operator action for incompatible changes.

## Risks / Trade-offs

- A changed dashboard may leave the agent behavior identical. Describe
  the affected components and required capabilities so that operators
  can upgrade selectively.
- The automatic check covers version arithmetic. Reviewers check the
  declared impact against the diff and compatibility
  requirements. Reject ambiguous proposals or an unreadable Git baseline
  during active development. Run the check before the proposal is moved.
- Builds without Go VCS metadata lose traceability. Retain the embedded
  version and document the fallback. A dirty revision identifies the
  base commit, so the exact review code also needs the working diff.

## Migration Plan

Rebuild either binary and check `--version`. Deploy or restore the previous
executable independently. This change needs no data or config migration.
After approval and the final commit, rebuild from a clean checkout for
the unmarked number. Creating a tag requires separate authorization.

## Open Questions

None.
