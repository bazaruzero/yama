# Retrospective: open-chart-in-new-tab

> Written: 2026-12-05, after verified apply and operator acceptance.
> Base: `6a380601ec2f9a7b4611e1bbd7d95a5c16a44050` (UI-03).
> Checkout: `ui-enhancements-p2`; one final commit includes implementation, specification sync and archive.

## 0. Evidence

- **Commit count:** zero intermediate UI-04 commits; one final enclosing commit is authorized after archive.
- **Diff size:** +2002 / -38 lines across 21 files, measured from the final staged diff before commit.
- **Tasks done:** 6/6 OpenSpec tasks and 12/12 implementation-plan steps.
- **Active hours:** not measured; timestamped implementation and review evidence is from 2026-12-05. Wall time is not active work time.
- **Subagents:** five distinct implementation and review agents; resumed turns were not separately counted.
- **New external dependencies:** none. Existing Go, Node, Playwright and Chromium installations were development tools.
- **Post-merge bugs:** not applicable; no merge occurred. Independent reviews corrected four material issues before acceptance: malformed query projection, malformed duplicate identifiers, HTML-normalized names and unusable narrow numeric gutters.
- **OpenSpec:** all 7 items validated before archive; all eight artifacts were complete. Archive validation was enabled, and all six remaining main specifications passed afterward. Automatic spec writing was skipped after explicit verified main-spec synchronization.
- **Test signal:** 35 chart-tab, 30 calendar and 43 zoom browser checks passed. Go lint, nine tested packages, asset delivery/order, Linux and Windows builds, syntax and whitespace passed. Closeout refreshed Go lint/tests/native builds and confirmed all eleven accepted source hashes unchanged. No coverage percentage was measured.
- **Evidence:** `verify.md`, `tasks.md`, `plan.md`, `chart_view_test.go`, `server_test.go` and `testdata/chart_tab.cjs`. Raw evidence and review reports are retained in the ignored `plan-open-chart-in-new-tab` workspace.

Commit chain: `6a38060` → one enclosing `feat(web): open charts in independent tabs` commit. No push or merge is included.

## 1. Wins

- The selected page and HTMX fragment reuse existing range, series, rendering and connectivity behavior and query only the selected graph.
- Native anchors support copying and keyboard activation before scripts initialize; browser tests observe a real new page, null opener, exact bounds and source-tab isolation.
- Independent reviews turned malformed query, exact-name and narrow-axis probes into genuine RED/GREEN regressions rather than accepting only ordinary input coverage.
- The operator's screenshot led to a focused layout adapter that fits measured desktop viewports while preserving original samples, precise hover/zoom and stable screen text.
- Source snapshots and hashes kept the complete uncommitted result reviewable and allowed reuse of unchanged passing evidence, following the prior cycle's coordination-cost lesson.

## 2. Misses

- 🟡 Uniform SVG scaling initially produced oversized labels and page overflow. The operator requested viewport-height fit and an icon instead of the visible link. A screenshot-driven presentation check earlier in design would have reduced rework.
- 🟡 Browser query parsing accepted malformed pairs that Go discarded, silently changing a copied period. Compatibility filtering and raw-pair preservation now cover initialization and cadence-only writes.
- 🟡 HTML normalized a carriage return in a valid graph name. Recovering identity from the encoded server anchor fixed both links and existing state handlers.
- 🟡 Long decimal labels initially consumed nearly all of a narrow plot. Width budgeting and compact display-only ticks now retain at least 96px of plot, distinct labels and exact accessible values.
- 📌 A tooltip fixture expected `30` instead of the existing `30.00`; its expectation was corrected before counting the intended layout RED. A flex overflow and URL-field ordering regression were also caught before final runs.
- 📌 Invalid source geometry for tick strings of 63+ characters remains an explicit pre-existing renderer limit. Other engines and physical devices were not tested; the operator accepted the Chromium-tested result.
- No blocking findings remain.

## 3. Plan deviations

| Area | Adjustment | Reason |
| --- | --- | --- |
| Presentation | Add a second coherent task for an icon, viewport fit and stable axes | Explicit operator feedback after inspecting the initial implementation. |
| Layout | Add `chart-layout.js` and its explicit embed/route | Separate plot adaptation from data rendering and preserve dense server SVGs as well as local redraws. |
| Identity and URL handling | Restore the encoded name and preserve Go-compatible raw pairs | Review probes exposed normalization changing the selected graph or period. |
| Numeric gutter | Scientific display text only when needed | A valid fractional series left less than the minimum drag width at 320px. |
| Delivery | Existing checkout, uncommitted snapshot reviews and one final commit | Explicit user branch and review sequence. |

## 4. Skill / workflow compliance

| Skill | Used |
| --- | --- |
| superpowers:brainstorming | ✓; short written design approved with "go", then updated for explicit operator feedback. |
| superpowers:writing-plans | ✓; two tasks, exact private interfaces, TDD steps and review focus. |
| superpowers:using-git-worktrees | ✓; retained the expressly selected checkout and branch. |
| superpowers:subagent-driven-development | ✓; fresh task implementers/reviewers, whole-change reviews and scoped fixes. |
| superpowers:test-driven-development | ✓; missing routes/links, live state, geometry, identity, malformed input and accessibility RED/GREEN evidence. |
| superpowers:requesting-code-review | ✓; independent task, integration and scoped review gates. |
| superpowers:finishing-a-development-branch | ✓; fresh closeout Go checks and the user's chosen archive/single-commit outcome. |

Systematic debugging, receiving-code-review and verification-before-completion supported the corrections. The schema's manual verification fallback replaced the unavailable standalone `openspec-verify-change` skill.

### Deliberately Skipped Skills

No complete required skill was skipped. New-worktree creation, intermediate commits, commit-before-verify and the finishing menu were adapted to the user's explicit named-branch, manual-review and single-final-commit instructions. The prevention rule is to preserve those declared choices rather than ask for them again. The schema's numbered verification checks were performed directly because its standalone wrapper was unavailable. No merge, push, PR or unrelated cleanup was inferred.

## 5. Surprises

- Two standard query parsers can disagree on malformed pairs, and re-encoding can turn a discarded field into an active duplicate.
- An encoded native URL preserves a name that an HTML attribute normalizes before JavaScript sees it.
- A 13px CSS font declaration does not imply 13px screen text inside a scaled SVG; actual screen geometry must be measured.
- An exact `aria-label` on bare SVG text did not replace its compact caption in Chromium's accessibility tree; the regression now tests the exposed exact name.

## 6. Promote candidates → long-term learning

- [ ] 🟡 **Show a realistic viewport before treating reuse as finished presentation.** → **Promote to workflow guidance**
  > **Why**: whole-SVG scaling met width goals but failed the operator's height and typography expectations.
  > **How to apply**: inspect a full desktop page and a narrow page, including wrapped legends, before the apply handoff.

- [ ] 🟡 **Round-trip the actual encoded state across server and browser parsers.** → **Promote to project guidance**
  > **Why**: malformed pairs and normalized identifiers changed the graph or effective period.
  > **How to apply**: compare initial native links, initialized links and later history writes using exact values and observed requests.

- [ ] 📌 **Budget space for interaction as well as text.** → **Promote to project guidance**
  > **Why**: fitting every full decimal label left a plot narrower than a valid drag gesture.
  > **How to apply**: assert a usable plot width and a real gesture, with exact values retained outside compact captions.

- [ ] 📌 **Carry forward bounded coordination and unchanged-evidence reuse.** → **Promote to workflow guidance**
  > **Why**: the previous retrospective records excessive time/token cost, and source hashes avoided redundant suite runs here.
  > **How to apply**: keep focused fix packets and name the precise unchanged checks being reused. Earlier request-ownership, no-swap and focus candidates remain valid and are not re-promoted in this cycle.

## Rulings I made

| Decision | Cost if wrong |
| --- | --- |
| Retain the requested checkout and use uncommitted snapshots until acceptance. | Untracked files could escape review without complete snapshot packets. |
| Proceed from approved design through apply without another planning-only approval. | A misunderstood design could require rework at the preserved operator gate. |
| Align browser query syntax with Go while preserving raw accepted pairs. | A copied link could silently select a different period. |
| Let explicit presentation feedback replace uniform scaling and visible link text. | A geometry-only adapter could regress pointer mapping or short-window readability. |
| Permit compact scientific axis captions when a full label consumes plot width. | Captions could become ambiguous without distinct-label and exact-value checks. |
| Accept Chromium fixture evidence while retaining the operator's live acceptance gate. | Other engines, devices or monitor settings could expose differences. |
| Leave invalid original renderer geometry outside the focused adapter. | Metrics with tick strings of 63+ characters still need a separate renderer correction. |
