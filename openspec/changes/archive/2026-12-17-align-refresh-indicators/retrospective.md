# Retrospective for align-refresh-indicators

Written on 2026-12-17 after verification and maintainer approval in the
existing `main` checkout.

## 0. Evidence

- `git log 125b75e..HEAD` was empty in the working repository pending
  archive. The isolated check in [verify.md](verify.md) covered one
  commit with 568 insertions and 53 deletions across 23 files.
- All 8 tasks and 11 plan steps passed. Two implementers and three
  independent reviewers handled two tasks and the complete diff.
- Active time was approximately half an hour from the first design
  artifact through handoff and verification, excluding review waits.
- No new external dependencies. Post-merge issues cannot be assessed
  before the final local commit.
- Strict OpenSpec validation passed for 10 of 10 items before archive.
  The Go suite, web race tests and all 304 Chrome tests passed.

Isolated verification history

```text
125b75e add sleep to sandbox startup script
f63c9a4 fix(web): show progress for manual refresh and custom period loads
```

## 1. Wins

- Keeping the label in `templates/load-button.tmpl` preserved its
  accessible name and size. All 25 geometry comparisons passed.
- Holding the banner and panel separately in `graph_categories.cjs`
  confirmed that Refresh follows the last outstanding request. The
  period tests also check that Apply can finish independently.

## 2. Misses

- 📌 The first asset update missed a version in `TestChartScriptOrder`.
  The Go package test caught it before review.
- 🟡 Two one-shot Playwright routes released held responses early.
  An XHR trace identified the test setup as the cause. The concurrent
  test now keeps interception active while both requests are held.

## 3. Plan deviations

Task 2 added the interception safeguard to the browser test. Production
timeouts and request scheduling stayed unchanged. No scope was deferred.

## 4. Skill and workflow compliance

| Superpowers skill | Used |
| --- | --- |
| brainstorming | ✓ Agreed on manual actions and period Apply. |
| writing-plans | ✓ Recorded two implementation tasks and handoff checks. |
| using-git-worktrees | ✓ Checked existing worktrees and followed the project rule to stay on main. |
| subagent-driven-development | ✓ Separate implementation and review for both tasks. |
| test-driven-development | ✓ Observed four directory and eight chart browser failures before fixes. |
| systematic-debugging | ✓ Traced the concurrent response issue. |
| requesting-code-review | ✓ Independent task reviews and full review passed. |
| verification-before-completion | ✓ Recorded build, tests and isolated commit checks in verify.md. |
| finishing-a-development-branch | ✓ Followed the approved single local commit workflow in AGENTS.md. |

### Deliberately Skipped Skills

None.

## 5. Surprises

The last queued htmx event for a panel can be rejected after the panel
closes. It then has no request of its own to finish. The `loadend`
handler in `assets/app.js` checks the target after the queue drains.

## 6. Promote candidates

- [ ] 📌 **Keep interception active when holding concurrent responses.**
  → **Promote to** the dashboard browser testing guide if this recurs.
  > **Why** Removing the last one-shot route can release requests early.
  >
  > **How to apply** When two responses must finish in a specific order,
  > assert that the second is still outstanding after releasing the first.
