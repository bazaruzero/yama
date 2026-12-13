# Retrospective for support-multiple-web-agents

Written on 2026-12-13 after [verification](verify.md) passed.

## 0. Evidence

- The accepted implementation occupies one local commit on main above `e4b3f2e`. Before adding the two completion reports the diff covered 51 files with 3,371 insertions and 285 deletions.
- All 15 tasks passed. The plan covered four implementation tasks with independent reviews. Active hours and the exact dispatch count were not tracked.
- No dependencies were added. No post-merge observations were available at local closeout.
- Strict OpenSpec validation passed seven items before archive. The browser and renderer suite passed 288 tests. Go tests, builds and race checks passed.

`e4b3f2e` → `feat(web): support multiple YAMA agents in one dashboard`

## 1. Wins

- Agent-specific paths kept two tabs independent even when both backends reported the same source ID. The two-tab case in `agent_directory.cjs` exercises this collision.
- Bounded discovery kept responsive agents visible while slower requests timed out. The 100-agent check reproduced both limits in the design.
- Native disclosure kept the list closed before JavaScript started and preserved bookmark selection without scripts.

## 2. Misses

- 🟡 Review uncovered invalid host handling, disappearing keyboard focus and loss of known metadata after a transport error. The configuration and directory regressions now cover those cases.
- 📌 One browser run passed 287 of 288 tests. Delaying the replacement script by 750 ms reproduced an early URL assertion. Waiting for the deferred setup in `dynamic_history.cjs` fixed it.

## 3. Plan deviations

The operator refined the column order during implementation and added task group 5 after testing. The revised directory starts fully collapsed and gives the home link and browser tab distinct visual cues.

## 4. Skill and workflow compliance

| Skill | Use |
| --- | --- |
| Brainstorming | Compared directory layouts and captured decisions. |
| Writing plans | Produced the implementation and review steps in plan.md. |
| Using Git worktrees | Checked the workspace and retained main by explicit request. |
| Subagent-driven development | Used scoped implementation tasks and independent reviews. |
| Test-driven development | Recorded failing checks before implementation and reran them after fixes. |
| Requesting code review | Ran task and integration reviews with targeted follow-ups. |
| Finishing a development branch | Rechecked the accepted local checkout and used the requested single-commit closeout. |

### Deliberately skipped steps

The operator required the existing main checkout and a single local commit after acceptance. That excluded separate worktrees, intermediate task commits and publication. For future changes with the same constraint, use scoped working-tree comparisons through Apply and verify the final range against the starting commit.

## 5. Surprises

Chrome reports browser-managed icon lookups on history changes even when a loopback HTTP observer sees no extra requests. The shared fixture recognizes only the exact same-origin icon lookup. Application requests remain visible to tests.

## 6. Promote candidates

- [ ] 📌 Synchronize history assertions with deferred initialization → **Promote to** browser testing guidance
  > **Why** — Server-rendered identity can appear before the browser has recorded the new URL.
  > **How to apply** — Wait for the replacement document and its deferred initialization before checking the pin.
