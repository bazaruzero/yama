# Retrospective for `add-dynamic-metric-series`

Written on 2026-12-08 after verification and operator acceptance on `feature/dynamic-metrics`.

> **Update 2026-12-08**. The operator requested that the enabled sandbox metric and graph be included in the single feature commit. See [final verification](verify.md#5-implementation-signal-and-operator-gate).

## 0. Evidence

- The implementation base is `a2eac415216f271cdb4b33dd6c188697061746ba`. Apply used zero intermediate commits. The enclosing `feat: add dynamic metric families` commit carries the implementation, main specs, and archive.
- The accepted implementation spans 54 files with 6,982 additions and 322 removals. Specification synchronization spans six files with 247 additions and 19 removals.
- All 14 OpenSpec tasks completed. Active working time is unmeasured. The Apply ledger records six implementation scopes, six associated reviews, and an integrated review with follow-ups.
- The feature adds zero external dependencies. This record captures the branch before integration.
- Strict validation accepted the active change and all six main specs before sync, then accepted all six main specs after syncing six new and ten modified requirements.
- The closeout evidence includes 11 Go packages, lint and Linux builds, 72 Chromium checks against the verified Windows binary, three detached renderer vectors, and the two-mode preview. See [verification](verify.md).

## 1. Wins

- The real Badger tests exercise a complete family result across restart. The shared sample vectors and browser fixture distinguish an absent category, a successful empty query, and a measured zero throughout retrieval and rendering.
- Applying the existing source proof to family history kept the pinned and live chart behaviors consistent with named metrics. The held-response Chromium case verifies that an old-source fragment cannot replace the current view.
- Comparing the reviewed source manifest during closeout allowed the sandbox examples to stay opt-in in the feature commit while preserving the operator's local dashboard setup.

## 2. Misses

- 🟡 The first area renderer interpolated individual layers across category membership changes. Operator screenshots and the painted-geometry browser test exposed holes. Moving the whole stack at a shared boundary fixed the gaps while retaining gaps for successful empty results.
- 🟡 The integrated review found that the family name representation could change in HTML and that an oversized name could reach the browser encoder before the URL limit check. The NUL-name and long-family browser cases now cover both boundaries.
- 📌 The held-source test timed out on earlier runs. The latest complete Chromium run passed the same case alongside the zoom and compact-axis suites.

## 3. Plan deviations

| Area | Adjustment | Reason |
| --- | --- | --- |
| Dynamic rendering | Rank each sample by reading and align shared boundaries when membership or rank changes | Operator review called for continuous stacks and the largest categories at the bottom. |
| Graph configuration | Add the default-off `column_chart` setting for each panel | The operator wanted a separate presentation choice for each graph. The earlier preview options remain readable. |
| Chart inspection | Highlight and list the selected readings at the same timestamp and round means to two decimal places | Operator review showed the need to inspect several readings together and scan shorter legend values. |
| Delivery | Review the working tree at a fixed base and commit once after acceptance | The operator requested one feature commit. |

## 4. Skill and workflow compliance

| Skill | Evidence |
| --- | --- |
| Superpowers brainstorming | The approved design defines dynamic row semantics, source ownership, gaps, and chart selection. |
| Superpowers writing plans | The implementation plan maps storage, collection, API, renderers, browser, and closeout to test evidence. |
| Superpowers using Git worktrees | The selected independent clone isolated the requested branch. |
| Superpowers subagent-driven development | The Apply ledger records implementation scopes, corresponding reviews, and an integrated review. |
| Superpowers test-driven development | RED and GREEN logs cover row validation, storage publication, source proof, chart geometry, hover, and presentation. |
| Superpowers requesting code review | Scoped and integrated reviews found and verified corrections before operator handoff. |
| Superpowers finishing a development branch | The full Go suite and scoped browser suites ran at closeout under the operator's single-commit decision. |

### Deliberately skipped steps

The independent clone provided the requested branch isolation. The review-before-commit instruction took precedence over intermediate task commits and the integration menu.

## 5. Surprises

- A category leaving the stack can affect the apparent geometry of every layer above it. Verifying the shared boundary in both renderers catches issues that point-value assertions miss.
- A family name can survive configuration and URL decoding while changing during HTML parsing. Exact identity needs a round-trip check through the browser.

## 6. Candidates for future changes

- [ ] 🟡 **Exercise stack membership and rank transitions in both renderers.** → **Workflow guidance**
  > **Why** The initial chart returned correct readings but painted gaps when lower categories disappeared.
  > **How to apply** Assert both the observed values and the painted boundaries before and after local redraw whenever stacked categories can change.
- [ ] 📌 **Compare example files with the reviewed snapshot at closeout.** → **Project guidance**
  > **Why** Operator verification can enable an opt-in sample in a tracked sandbox file.
  > **How to apply** Compare hashes before staging reviewed examples and preserve local settings independently.
