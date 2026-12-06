# Retrospective: add-dashboard-date-time-picker

> Written: 2026-12-04, after verification and operator acceptance.
> Base: `7d580e31fc956167f6154c7b5bab958673007f94`.
> Checkout: `ui-enhancements-p2`; one final commit includes implementation, specification sync, and archive.

## 0. Evidence

- **Commit count:** zero intermediate commits; one final UI-02 commit is authorized after archive. `git log 7d580e3..HEAD` was empty at verification. The enclosing commit is the delivery record.
- **Diff size:** +1851 / -28 lines across 18 files, measured from the final staged diff before commit.
- **Tasks done:** 12/12 in `tasks.md`.
- **Active hours:** not measured. Work and operator review spanned December 3–4; elapsed review time is not active implementation time.
- **Subagent dispatches:** five distinct agents contributed implementation, design, task, whole-change, and final scoped review. Resumed-turn count was not tracked.
- **New external dependencies:** none in the application. Node, Playwright, and Chromium were development-only verification tools; runtime assets remain embedded.
- **Bugs encountered post-merge:** not applicable; no merge was performed. Three material review findings were corrected before acceptance.
- **OpenSpec validation:** all 7 active change/spec items passed before archive, and all 6 main specifications passed after synchronization. Archive validation was enabled; after archive all 6 remaining main specifications passed and no active UI-02 change remained.
- **Test coverage signal:** final fresh run passed Go lint, 9 tested Go packages, both native builds, a Windows build, and 30 real-browser checks. The targeted HTTP suite had 9 passing subtests. No coverage percentage was measured.
- **Evidence paths:** committed `verify.md`, `tasks.md`, `plan.md`, `internal/web/server/date_time_picker_test.go`, and `internal/web/server/testdata/date_time_picker.cjs`. Raw RED/GREEN logs and review reports remain in the ignored `.superpowers/sdd/plan/` workspace, including `finalization-go.txt` and `finalization-browser.txt`.

Commit chain: `7d580e3` → one enclosing `feat(web): add custom calendar time ranges` commit. No intermediate commit or push was requested.

## 1. Wins

- Native controls supplied a familiar calendar without adding runtime dependencies. The browser tests assert actual server-to-agent bounds in Moscow, UTC, Kolkata, New York, and Lord Howe.
- Tests exercise gaps, explicit overlap occurrences, fractional precision, history, inherited versus overridden panels, and live timezone changes at the observable request boundary.
- Negative request assertions use fresh observation windows. Three delayed-redraw mutations demonstrated that unwanted draft, invalid-submit, and overridden-panel requests are detected; matching hashes confirmed restoration.
- Operator feedback stayed within one enhancement: the dropdown entry, preset dismissal, and actual refresh pause were all verified before the single commit.
- Native keyboard interaction exposed the same-preset dismissal edge that a synthetic change event would have missed.

## 2. Misses

- 🟡 Painful: initial review found stale fractional precision after consecutive occurrence-only Apply actions. The preservation baseline now advances after each successful Apply, with a browser regression.
- 🟡 Painful: cached browser network-idle state weakened initial no-request assertions. Fresh observation windows and delayed-redraw mutation checks replaced that assumption.
- 🟡 Painful: cached candidates could mix timezones after a live browser timezone change. Three regressions now enforce a sticky reload guard and current timezone feedback.
- 🟡 Painful: an initial timezone-emulation fixture error was a tooling failure, not a valid behavior RED. The corrected fixture reproduced the intended failure before the fix; the reports distinguish both results.
- 📌 Nit: the four accepted non-blocking observations remain in `verify.md`: native local year-zero feedback, fresh-checkout Playwright setup guidance, an optional independent Close action, and optional Start-field focus on opening.
- No blocking findings remain.

## 3. Plan deviations

| Planned area | Final adjustment | Reason |
| --- | --- | --- |
| Client calendar | Supply canonical fixed bounds through existing server view data | Reuse accepted URL parsing and preserve exact instants without duplicating validation. |
| Entry point | Custom period immediately after Last 24h in Dashboard range | Explicit operator review request replaced the standalone button. |
| Draft dismissal | Keep Custom period selected as editing mode; standard presets hide the form | Native same-value selection otherwise emits no change event. Applied range remains separate. |
| Polling | Reuse the existing Off path when entering Custom period | The operator requested both visible Off and actual panel/banner timer cancellation before Apply. |
| Timezone changes | Require reload once a changed browser timezone is detected | Avoid mixing cached candidates or silently reinterpreting the draft. |
| Delivery | Named checkout and one final commit after operator acceptance | Explicit user instructions override new-branch and intermediate-commit defaults. |

## 4. Skill / workflow compliance

| Skill | Used |
| --- | --- |
| superpowers:brainstorming | ✓; operator selected native controls with explicit DST choices. |
| superpowers:writing-plans | ✓; plan and tasks stayed in this OpenSpec change. |
| superpowers:using-git-worktrees | ✓; workspace inspection, adapted to the explicitly requested fresh checkout and branch. |
| superpowers:subagent-driven-development | ✓; implementation and independent review agents, with scoped correction rounds. |
| superpowers:test-driven-development | ✓; intended failures observed before implementation and review corrections. |
| superpowers:requesting-code-review | ✓; task, whole-change, and revision reviews. |
| superpowers:finishing-a-development-branch | ✓; fresh checks and the user's explicit commit-on-current-branch choice. |

Systematic debugging, receiving-code-review, and verification-before-completion were also used for the review corrections and final evidence.

### Deliberately Skipped Skills

No complete required skill was skipped. These sub-steps were adapted to explicit user instructions:

- **Worktree creation:** the user required all work in the freshly cloned `ui-enhancements-p2` checkout. Creating another branch would contradict that instruction. Apply a scope-judgment rule next cycle: inspect isolation, then retain an explicitly selected branch and workspace.
- **Intermediate commits and commit-before-verify precheck:** the user required review first and exactly one commit per enhancement. Uncommitted diff snapshots, passing checks, and independent reports supplied verification evidence. Apply the same explicit review gate next cycle.
- **Finishing menu and automatic integration:** the user already selected archive and one commit on the current branch. No merge, PR, push, or workspace deletion was authorized. Treat an explicit integration choice as the menu answer rather than asking again.

## 5. Surprises

- Wall-clock ordering differs from instant ordering during repeated hours; an earlier displayed end time can still define a valid later instant.
- A native select does not necessarily emit change when the operator confirms its current value. Real popup keyboard behavior mattered for hiding the form.
- Pausing the cadence label alone would leave scheduled banner and panel requests running. The final tests wait beyond the former timer deadline.
- Native calendar month names and Today/Clear labels follow browser/platform localization; the application strings remain English.

## 6. Promote candidates → long-term learning

- [ ] 🟡 **Invalidate timezone-dependent drafts as a unit.** → **Promote to skill**
  > **Why**: separately cached bounds can resolve in different browser timezones.
  > **How to apply**: detect timezone changes during editing and Apply; block until an explicit coherent recovery path.

- [ ] 🟡 **Prove no-request assertions with fresh windows and mutations.** → **Promote to skill**
  > **Why**: a previously idle browser can hide a later unintended request.
  > **How to apply**: register observers before actions, wait a fresh interval, and test a deliberately delayed mutation when absence is a core contract.

- [ ] 📌 **Exercise native popup keyboard events.** → **Promote to project guidance**
  > **Why**: synthetic selection bypassed the unchanged-option edge.
  > **How to apply**: use actual keyboard opening and confirmation for native select behavior that controls editing state.

- [ ] 📌 **Keep operator-approved delivery gates explicit.** → **Promote to schema guidance**
  > **Why**: default intermediate commits and archive prompts conflict with the requested one-commit review cycle.
  > **How to apply**: retain the explicit user sequence in each change, and distinguish historical review handoffs from current acceptance.
