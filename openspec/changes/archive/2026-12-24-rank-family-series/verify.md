# Verification Report

**Change** `rank-family-series`

**Verified at** 2026-12-24 12:49 UTC

**Verifier** Codex, using the Superpowers bridge with maintainer authorization for local completion.

## 1. Structural validation

- [x] `openspec validate --all --json` returned valid results for every item.
  Strict validation and the superpowers-bridge schema check passed.
- [x] With the proposal active, `make check-version` confirmed the minor
  change from 0.26.0 to 0.27.0.

## 2. Task completion

- [x] All 7 tasks and 4 plan steps are complete.
- [x] The build, lint, Go test and scoped race checks passed.
- [x] Independent implementation and whole-change reviews completed.
  The task and complete integration received independent reviews covering
  configuration, original-value scoring, replay and both chart views.

## 3. Delta spec sync state

Compared with the published specifications before archive.

| Capability | State | Scope |
| --- | --- | --- |
| ui-config | Needs sync | 1 added, 0 revised. Validate range ranking and literal label filters. |
| web-dashboard | Needs sync | 2 added, 4 revised. Rank verified members and preserve interaction and rendering rules. |
| project-documentation | Needs sync | 1 added, 0 revised. Explain stable identities and table, index and query examples. |

## 4. Design and specification checks

- Offline tests covered wrong rank shapes, fields, limits, source kinds
  and combinations. Existing graphs keep the unranked path.
- Bounded ranking checks covered exact identities, labels and equal
  scores, real zero and no usable pair. The displayed filter and the
  ranking filter operate at different stages. Dense selection precedes
  reduction and retains the chosen series' own history.
- Verified both chart routes, inspection, selection, changed ranges,
  Reset and refresh. Over-limit input does not present partial rankings.
- All 48 selected Chrome checks passed on the final dashboard binary.
  The full Go suite was run uncached with additional dashboard race checks.

This change adds no PostgreSQL probe or diagnostic event. History and
source errors follow existing dashboard policies. No SQL, raw samples,
query text, labels or connection details were found in the two logs.

No unresolved design drift blocks archival.

## 5. Implementation evidence

The [isolated commit procedure](../../../../docs/development.md#isolated-commit-evidence)
verified one commit and 7 checked tasks in a clean disposable local
clone. Its merge base with origin/main matched the starting revision.
The complete diff and contents of all 38 files including 15 additions
matched the reviewed checkout. The private template was excluded.
The clone was removed. The approved local commit includes the archive.

- Disposable range `d99e72cf9582d99c59aa0017fc416f15d2a21f50..ac89ecb1f0408e6e32259f11ffeedcc7973aa5da`
- Reviewed tree `8323569196bd0c50a14cadbc872cdaed7ba1c36b`

## 6. Artifact locations

All design artifacts stayed in this change. No design files appeared under
`docs/superpowers/specs/`.

## 7. Deferred manual checks

No plan step was deferred. The example ran under an unprivileged PostgreSQL 17.6
role in a temporary cluster. A 999-row table outside the name filter
was excluded. The first eligible relation reported 100 rows and then
three after a rename. It won by maximum. A different table with five,
90 and 70 rows won by mean and also by maximum in a narrower window.
Dropping and recreating the first relation under the same name gave it
a new identity and only the new observations. The dashboard panel and
standalone view agreed.

## Overall decision

**PASS.** Proceed to the retrospective and archive.
