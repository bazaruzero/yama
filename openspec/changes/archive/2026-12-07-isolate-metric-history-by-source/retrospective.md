# Retrospective for `isolate-metric-history-by-source`

Written on 2026-12-07 after verification and operator acceptance on `feature/source-aware-metric-history`.

## 0. Evidence

- The implementation base is `0f984a532e9174a8e84ad4c4773ed932cfcdddd1`. The closing `feat: isolate metric history by PostgreSQL source` commit includes the code, synchronized specifications and archive. Apply used zero intermediate commits.
- The reviewed implementation added 3,039 lines and removed 282 across 44 code, test and README paths. Spec synchronization added 163 lines and removed 30 across six main specs.
- All 10 OpenSpec tasks and 22 plan steps completed. Active working time was not measured.
- Five implementation dispatches covered four implementation tasks, including one replacement worker. Four task reviews and one integrated review covered the work. Scoped re-reviews confirmed corrections.
- The feature introduced zero external dependencies. This closeout precedes branch integration, so post-merge behavior has no measured results.
- The active change and six main specs passed strict validation before synchronization. All six main specs passed after the eight additions and five modifications. The archive checks are recorded in `verify.md`.
- Final evidence includes ten Go packages, Linux and Windows builds, eleven source-history Chromium cases, eleven focused existing browser cases and nine Node formatter cases. The four full existing browser suites passed 117 cases before the history fix. The generated preview checked live switching, old links and a 320 px layout.

## 1. Wins

- One configured tuple carries through collection, Badger, agent responses and the dashboard. Real Badger reopen tests confirm independent A→B→A histories and preserve legacy observations.
- Matching source proof on all reads keeps points, freshness and reusable zoom samples tied to the same source. The preview exercised the distinction between a live view and an explicitly pinned chart link.
- Source hashes let closeout confirm the exact reviewed implementation while synchronizing specs and preserving a single commit.

## 2. Misses

- 🟡 The integrated review found a late 409 could strip a pin while Back was loading. A real Chromium run captured the extra navigation. The final guard suspends the outgoing page before reloading, and the regression verifies the exact pin, an aborted old request and zero new-source point requests.
- 📌 A held-response test timed out when independent Chromium suites overlapped. The final source and focused history suites passed in sequential runs. The pre-fix regression also recorded a cleanup timeout after capturing the unpinned request.
- 📌 Browser implementation resumed with a replacement worker after a usage limit. Saved tests and snapshots preserved the accepted starting point.
- 📌 Live PostgreSQL deployment falls outside the local verification evidence. The implementation was exercised with real Badger storage, agent HTTP tests and generated browser data.

## 3. Plan deviations

| Area | Adjustment | Reason |
| --- | --- | --- |
| Scoped storage | Register exact metric names separately from the fixed-size digest used in point keys | Preserve the supported metric-name length and reject a mismatched name mapping. |
| Agent client | Reject redirects and absent numeric values before accepting source-bound points | A redirect can change the requested data, and an absent value can otherwise appear as zero. |
| Browser lifecycle | Suspend the outgoing page before an exact history reload | Preserve explicit pins when the agent switches sources during navigation. |
| Delivery | Use the selected checkout, compare uncommitted source hashes, and make one enclosing commit after review | Preserve the operator's requested review-before-commit sequence. |

## 4. Skill and workflow compliance

| Skill | Evidence |
| --- | --- |
| Superpowers brainstorming | The intent and design resolve source identity, three deployment labels and live versus pinned navigation. |
| Superpowers writing plans | The plan records implementation steps, test boundaries and the review gate. |
| Superpowers using Git worktrees | The fresh checkout isolated the requested named branch. |
| Superpowers subagent-driven development | Each implementation area had a review, followed by an integrated review and a scoped re-review. |
| Superpowers test-driven development | Saved RED and GREEN evidence covers storage, the API, server rendering and browser behavior. |
| Superpowers requesting code review | Scoped reviews and the integrated review led to verified corrections. |
| Superpowers finishing a development branch | Closeout ran the full Go suite and took the operator's explicit single-commit option. |

### Deliberately skipped skills

The required workflows were used. The requested single commit replaced the usual intermediate commits and branch-integration menu. The accepted uncommitted snapshot supplied the implementation evidence, and the schema's manual fallback covered verification.

## 5. Surprises

- Back changes the browser location before the new document arrives. A pending response can therefore act on the destination URL while the outgoing live policy still applies.
- A numeric field omitted from a point response can decode as zero unless the client checks its presence. Source attribution and numeric validity need independent checks.

## 6. Candidates for future changes

- [ ] 🟡 **Test history navigation while old async work is pending.** → **Workflow guidance**
  > **Why** The held Back request exposed a race after the ordinary conflict, reload and chart-tab cases passed.
  > **How to apply** Gate a real navigation and response when a feature combines browser history with asynchronous data ownership.
- [ ] 📌 **Check record size limits when extending storage keys.** → **Project guidance**
  > **Why** Inlining the scope in a key reduced the previously supported name length.
  > **How to apply** Exercise existing maximum-size names and legacy data with a real store when changing the storage layout.
