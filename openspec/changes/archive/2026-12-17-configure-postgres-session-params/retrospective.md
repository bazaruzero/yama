# PostgreSQL session parameter retrospective

Written on 2026-12-17 after [verification](verify.md) passed. The work
stayed in the existing `main` checkout.

## 0. Evidence

- `git log --oneline c0fd8a6..HEAD` returned zero commits before
  archival. The local evidence chain was `c0fd8a6` → `8eae980` in a
  disposable copy. Its 31 files contained 1,403 insertions and 73
  deletions. The final commit also includes the two reports, archived
  change and synchronized specifications.
- All 12 [tasks](tasks.md) and 14 [plan steps](plan.md) were complete.
  About 80 minutes elapsed from change creation to verification,
  including the maintainer review. Estimated active time was 0.75 hours.
- Seven subagent assignments covered two implementations, two task
  reviews, the full review, one follow-up and its scoped review.
- No external dependencies changed. The change was awaiting the
  single approved commit, so post-commit observations were unavailable.
- All 10 OpenSpec items passed strict validation before archival.
  Eleven new top-level Go tests accompanied changes to existing tests.
  The uncached race suite passed. The live checks used PostgreSQL 17.12.

## 1. Wins

- `TestShippedPostgresSessionParams` loads all three real files with a
  different environment name. This catches a missing explicit name
  even when its value happens to match the built-in default.
- The live test in [verification](verify.md) checked settings inside
  two agent sessions and both replacements after restart. It also
  observed the role's parallelism value of 3 when the override was absent.
- `TestSessionLateRejectionStopsWaitingLogins` covers a refusal after
  the caller times out. The process tests show that a rejected
  setting ends collection with exit 78.

## 2. Misses

- 📌 The initial rejection table checked the field and status but
  allowed a generic cause for `22023` and `55P02`. The amended
  `TestSessionSetupFailure` caught both generic and swapped causes in
  temporary test variants.
- 📌 A malformed YAML value initially had only a process check.
  `TestPostgresSessionParamsRedactUnterminatedValue` now preserves the
  filename and privacy assertions in the regular Go suite.

## 3. Plan deviations

The scope stayed as agreed in the [brainstorm](brainstorm.md).
Task 2.5 expanded the troubleshooting advice in
`docs/postgres-connections.md` after a live test of a dotted name with
catalog access revoked. The additional test coverage in section 2
required no changes to runtime behavior.

## 4. Skill and workflow compliance

| Superpowers skill | Used | Evidence |
| --- | --- | --- |
| brainstorming | ✓ | OpenSpec brainstorm and design |
| writing-plans | ✓ | Two implementation tasks and a review handoff in the plan |
| using-git-worktrees | ✓ | Inspected the worktrees and applied the existing-main rule in AGENTS.md |
| subagent-driven-development | ✓ | Seven assignments listed in section 0 |
| test-driven-development | ✓ | New mappings failed strict loading before the loader change. Protocol tests observed zero setup calls before the connection change. |
| requesting-code-review | ✓ | Task, full and scoped follow-up reviews |
| finishing-a-development-branch | ✓ | Repeated the full suite after approval and followed the requested local commit workflow on main |

### Deliberately Skipped Skills

None. The project specifies the checkout and one local commit after
maintainer approval. The bridge's CLI checklist supplied the seven
verification checks.

## 5. Surprises

A session can accept a misspelled dotted setting as an unregistered
placeholder. The check in `internal/postgres/session.go` catches this
before applying it. Both a denied catalog lookup and a denied SET
returned `42501` in the isolated cluster. The guide now covers both
checks for the monitoring role.

## 6. Candidates for future guidance

- [ ] 📌 **Verify pool settings from the monitored connection.** → **Promote to** the development guide when expanding the database smoke checks.
  > **Why** A separate SQL client shows its own session defaults. The live test needed to distinguish the role default of 3 from the requested value of 0.
  >
  > **How to apply** For future changes to connection initialization, use a temporary metric to check effective values and backend IDs before and after a reconnect.
