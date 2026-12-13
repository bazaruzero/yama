# Retrospective for inline-deployment-context

Written on 2026-12-13 after [verification](verify.md) and operator acceptance.

## 0. Evidence

- The accepted work has zero intermediate commits. The staged implementation, tests, README and main specification cover seven files with 236 insertions and 60 deletions before the archive is added.
- All 9 tasks and 8 plan steps are complete. Two implementation tasks received independent reviews. Active hours and the exact number of agent dispatches were not tracked.
- No dependencies were added. Post-merge observations are unavailable at local closeout.
- Strict OpenSpec validation passed seven items before archive. Go lint, tests and builds passed. The browser suites passed 149 tests, including a source transition case that also passed three isolated repeats.

The single local commit includes the archived records.

`059e376` → `feat(web): fit deployment details and update time in the shared chart header`

## 1. Wins

- The shared template and stylesheet kept both views consistent. The standalone plot gained 33.39px at 1500 by 800 when Last updated moved into Metrics source.
- Keeping the timestamp separate from the address let the existing source and freshness handlers continue to update their own values. The browser tests in `source_history.cjs` cover both placeholders and a full timestamp with a half-hour offset.

## 2. Misses

- 🟡 The first timestamp layout grew to 82px at 1280px because the example address wrapped. Reducing the space around the icon at intermediate desktop widths restored the 68px row.
- 🟡 Observing a conflict response in Chrome could precede the page's own handling of the conflict. Reading the outgoing page during suspended navigation could also time out. The test now records the state after the handler runs and again when the page closes.

## 3. Plan deviations

The operator requested the timestamp adjustment while reviewing the inline panel. After comparing three previews, the operator selected the line under the database address. Task group 3 extended the same header change. The group also covers refresh behavior and error states.

## 4. Skill and workflow compliance

| Skill | Application |
| --- | --- |
| Brainstorming | Compared panel layouts and timestamp placements in the two agent views. |
| Writing plans | Recorded two implementation tasks and the delivery checks in [the plan](plan.md). |
| Using Git worktrees | Checked the workspace and retained the requested main checkout. |
| Subagent-driven development | Used separate implementation and review assignments. |
| Test-driven development | Reproduced placement and spacing failures on the previous builds before changing the template and styles. |
| Requesting code review | Closed task and integration findings with focused checks and independent review. |
| Finishing a development branch | Verified the accepted working tree and prepared one local commit on main. |

### Deliberately skipped steps

The operator requested the existing main checkout and one commit after review. Separate worktrees, intermediate commits and publication were outside that workflow. For future changes under the same instructions, keep the starting revision and compare the accepted files with the final working tree.

## 5. Surprises

A server-rendered database name could appear before the deferred script bound the new source to the URL. The source-history test now waits for document initialization before checking that binding.

## 6. Promote candidates

- [ ] 📌 Capture outgoing state in the document before an intercepted navigation replaces it → **Promote to** browser testing guidance
  > **Why** — The network response alone cannot establish when the user interface cleared stale values.
  > **How to apply** — For a source change, record the state after the application handler and at page hide, then inspect the recorded values after the replacement document loads.
