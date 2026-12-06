# Retrospective: toggle-compact-axis-labels

> Written: 2026-12-06, after verified apply and operator acceptance.
> Base: `284535364f88a43e358d444897eacb483cedd5c9` (UI-04).
> Checkout: `ui-enhancements-p2`; one enclosing final commit includes implementation, specification sync and archive.

## 0. Evidence

- **Commit count:** zero intermediate UI-05 commits; one final enclosing commit is authorized.
- **Diff size:** +1669 / -77 lines across 30 files, measured from the final staged diff before commit.
- **Tasks done:** 6/6 OpenSpec tasks and 8/8 implementation-plan steps.
- **Active hours:** not measured; wall time is not active work time.
- **Subagents:** six distinct implementation/review agents, including the worker interrupted by a service usage limit; resumed turns are not counted separately.
- **New external dependencies:** none; existing Go, Node, Playwright and Chromium installations were development tools.
- **Post-merge bugs:** not applicable; no merge occurred. No blocking review findings remain.
- **OpenSpec:** all seven items validated and all eight artifacts completed before archive. Main-spec synchronization preserves all unrelated requirements and existing summary scenarios; one modified and one added requirement produce 17 Web requirements. Archive validation remained enabled; automatic spec writing was skipped after verified explicit synchronization. All six remaining main specifications validate afterward, with no active changes. Exact outputs are named in `verify.md`.
- **Test signal:** Go lint, nine tested packages, Linux/Windows builds and 126 Node/Chromium checks passed during implementation: 9 formatting, 9 compact-toggle, 35 chart-tab, 43 zoom and 30 calendar cases. Each visual refinement repeated the server package, embedded builds and all nine compact-toggle cases. The final disposable probe verifies a centered 30 × 30 px button, absent checkmark, keyboard use and distinct neutral/orange borders on hover. No coverage percentage was measured.
- **Evidence:** `verify.md`, `tasks.md`, `plan.md`, shared `axis_labels.json`, Go tests and `testdata/compact_axis_toggle.cjs`. The ignored `plan-toggle-compact-axis-labels` workspace retains raw logs, scoped reviews, screenshots and the twenty-file accepted hash manifest.

Commit chain: `2845353` → one enclosing `feat(web): add per-chart compact axis labels` commit. No push or merge is included.

## 1. Wins

- The operator replaced configuration and unit fields with a default-off per-chart view. The strict YAML loader and examples remain unchanged.
- Shared explicit vectors keep Go/browser captions consistent while raw tick metadata preserves original domains, paths, full readings and local coverage.
- Real browser tests cover independent panels, URL/history/new-tab restoration, stale responses, dense/local zoom, errors, narrow layout and interrupted gestures.
- Hash manifests and scoped re-reviews retained complete uncommitted evidence while allowing unchanged passing suites to be reused.

## 2. Misses

- 🟡 The initial `1K` caption was functionally clear but did not suit the operator. Option A's arrows were accepted after a visual comparison.
- 🟡 Retaining an invisible checkmark reserved width and shifted the arrows left. The measured button was 50.75 × 30 px with a 6.375 px offset. Explicit feedback replaced the checkmark with the original orange pressed styling and a centered square button.
- 📌 A history fixture observed same-document navigation before the existing reload finished. Pre-arming the load fixed synchronization without changing production history behavior.
- 📌 The first numeric worker hit a service usage cap. Its partial tests and genuine RED logs were preserved and resumed with an available worker; no verification gate was omitted.

## 3. Plan deviations

| Area | Adjustment | Reason |
| --- | --- | --- |
| Original intent | Per-panel URL-backed toggle; no config/unit fields | Explicit operator instructions replaced the attached intent. |
| Presentation | Inward arrows, then a square button with orange active styling and no checkmark | Operator review of the actual UI. |
| Hover | Keep the inactive border neutral | Without a checkmark, hover must remain distinguishable from On. |
| Execution | Resume the interrupted numeric task with an available model | Preserve saved RED evidence through a service limit. |
| Delivery | Existing branch, source snapshots and one final commit | Explicit user review and commit sequence. |

## 4. Skill / workflow compliance

| Skill | Used |
| --- | --- |
| superpowers:brainstorming | ✓; revised short design and URL persistence approved, then updated for explicit visual feedback. |
| superpowers:writing-plans | ✓; two implementation tasks, shared interfaces, TDD steps and review focus. |
| superpowers:using-git-worktrees | ✓; retained the user's expressly selected checkout and branch. |
| superpowers:subagent-driven-development | ✓; independent task/whole-change reviews and scoped visual re-reviews. |
| superpowers:test-driven-development | ✓; numeric, metadata, URL/control and redraw RED/GREEN evidence. Disposable before/after measurements covered the reversible style refinement without new committed tests. |
| superpowers:requesting-code-review | ✓; task, integration and scoped review gates passed. |
| superpowers:finishing-a-development-branch | ✓; accepted source hashes checked and the user's chosen archive/single-commit outcome executed. |

Systematic debugging, receiving-code-review and verification-before-completion supported the corrections. The schema's manual fallback replaced the unavailable standalone verification wrapper.

### Deliberately Skipped Skills

No complete required skill was skipped. New worktrees, intermediate commits, commit-before-verify and the finishing menu were adapted to the user's explicit branch and one-final-commit instructions. Repeated unrelated suites were avoided after matching the accepted source hashes; the amended UI had its own covering runs. The scope rule is to preserve explicit choices and repeat checks when changed behavior warrants them, rather than restart completed phases.

## 5. Surprises

- Hiding a decorative mark preserves its flex width and can visibly displace the main icon.
- The old inactive hover and active borders were identical; removing the checkmark exposed that ambiguity.
- Distinguishing neighboring large ticks requires shared precision escalation, beyond merely dividing each value by 1000.

## 6. Promote candidates → long-term learning

- [ ] 🟡 **Review both states of an icon control at actual size.** → **Promote to workflow guidance**
  > **Why**: the caption and reserved checkmark passed functional checks but required two operator refinements.
  > **How to apply**: inspect Off/On, hover, focus and narrow layouts before apply handoff; measure icon centering when decorative content changes.

- [ ] 📌 **Keep numbers independent of formatted captions.** → **Promote to project guidance**
  > **Why**: layout and local redraws must never interpret `12K` as original metric data.
  > **How to apply**: preserve raw metadata and shared cross-language vectors whenever presentation formatting changes.

- [ ] 📌 **Carry forward scoped review and unchanged-evidence reuse.** → **Promote to workflow guidance**
  > **Why**: prior cycles identified excessive coordination cost; the final visual fixes touched only four and five source files.
  > **How to apply**: retain complete snapshots, compare hashes and name covering checks; do not repeat unrelated passing suites. Earlier viewport and exact-URL lessons remain valid.
