## Context

A DBA should be able to check the license from a clone, even offline.
The maintainer chose GNU AGPL version 3 only for YAMA. The source tree
includes htmx and an adapted OpenSpec schema. The two Go programs also
incorporate third-party packages at build time.

## Goals / Non-Goals

Make the grant unambiguous and keep upstream notices available alongside
it. Leave the first-run instructions, binaries and dependencies intact.
This change does not implement a download endpoint or publish a release.

## Decisions

- Use the [GNU text](https://www.gnu.org/licenses/agpl-3.0.txt) verbatim.
  Its appendix illustrates a different version choice. State the actual
  version-3-only grant and collective attribution in the README, outside
  the license. Mention sections 6 and 13 without adding terms.
- Add one navigable notices file. Separate bundled assets and tooling from
  the Go build inventory. Include upstream texts locally, sharing identical
  terms across entries so the file works without external links.
- Check pinned versions against the two static builds and their package
  licenses, including nested notices. A list of direct dependencies alone
  would miss material shipped in the binaries.
- Keep license maintenance in `AGENTS.md`. Changes to third-party inputs
  trigger checks. Routine edits need no new license audit.
- Use `AGENTS.md` as the authority for branch selection. The bridge
  should follow that choice during apply, avoiding a second checkout or
  an automatic branch switch when resuming an active change.

## Risks / Trade-offs

- The sample in the GNU appendix may confuse readers. The README names
  version 3 only in words and gives the matching SPDX identifier.
- Dependencies can change. Recheck the inventory and applicable upstream
  terms when updating bundled files, modules or the Go toolchain.

## Migration Plan

No runtime migration. Review the grant and notices together before
publication. Editing a later release cannot revoke rights already granted
to compliant recipients of an earlier release.

## Open Questions

None for implementation. The maintainer can check the collective credit
and rights to the original material during review.
