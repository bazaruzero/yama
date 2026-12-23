# Retrospective

**Change** `protect-local-postgres-password` on 2026-12-23

## 0. Evidence

- All 12 [tasks](tasks.md) and 20 [plan steps](plan.md) passed. About
  2 hours and 12 minutes elapsed from change creation to verification,
  including maintainer review. Active hours were not tracked separately.
- Twelve distinct worker and reviewer assignments covered design, four
  tasks, their reviews, two full reviews and the first full review fixes.
- The [verification report](verify.md) records 39 files, 2,503 insertions
  and 37 deletions in the approved implementation before the archive.
  The disposable check had one commit. The working repository had zero
  commits in `d154f66..HEAD` at verification, as required for a single
  local commit with the archive.
- The evidence chain was `d154f66` (query selection by version and role)
  to `d3e9624` (disposable approved snapshot). The original checkout
  remained on `main`.
- All ten OpenSpec items passed before archival. The Go suite, targeted
  race tests, Windows checks and 31 loopback smoke checks passed. The
  documentation check resolved 300 internal links.
- No external dependencies changed. Post-merge observations were
  unavailable at verification.

## 1. Wins

- The login fixture in `cmd/yama/credentials_linux_test.go` captured the
  password sent to the server and counted physical login attempts.
  `TestCredentialLifecycle` verified replacement pools and distinguished
  a partial pair from complete removal.
- `TestLocalCredentialHousekeeping` and `TestSegmentDiskUsage` caught
  separate ownership and accounting failures. The store and the disk
  sampler now recognize the same reserved names.
- A byte comparison against the example in `TestPasswordImportExample`
  made the maintainer's requirement measurable. Only the inserted line
  disappears from ordinary block YAML.

## 2. Misses

- 🟡 The first implementation could replace a working password before
  pgx rejected invalid SSL settings. `TestCredentialInvalidConnectionSettings`
  now checks unchanged files, zero logins and exit 78 for first import
  and rotation.
- 🟡 An alias could expose a password through a reported YAML field name.
  `TestPasswordAliasDiagnostics` covers that case. The companion tests
  preserve valid legacy input and unrelated session parameters.
- 📌 The YAML decoder omitted a comment after an opening brace in an
  unrelated mapping. `TestPasswordImport` and the CLI fixture now check
  that the comment survives the fallback rewrite.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| 2 | Bound local password and envelope reads to the documented 16 MiB payload limit | A damaged sparse file could otherwise exhaust memory. |
| 3 | Parse connection settings before Linux import | A configuration error must leave the previous credential available. |
| 4 | Use only `.pg.k` and `.pg.e` for the saved pair and remove the password entry without adding a setting | The maintainer wanted no storage hint in the YAML. Complete removal of both files restores ordinary authentication when no stage remains. |

## 4. Skill and workflow compliance

| Skill | Use in this change |
| --- | --- |
| superpowers:brainstorming | Applied to deployment choices and host binding |
| superpowers:writing-plans | Applied to the four tasks in the change directory |
| superpowers:using-git-worktrees | Checked workspaces and retained the existing main checkout under the repository policy |
| superpowers:subagent-driven-development | Separate implementation and review assignments |
| superpowers:test-driven-development | Failing cases preceded fixes for each task |
| superpowers:requesting-code-review | Independent task reviews and full reviews before and after maintainer feedback |
| superpowers:finishing-a-development-branch | Scheduled after archival under the bridge sequence and the maintainer's local commit instruction |

### Deliberately skipped skills

No required apply skill was skipped. The optional OpenSpec verification
helper was unavailable. The prescribed manual checks and isolated evidence
procedure are recorded in [verify.md](verify.md).

## 5. Surprises

- `TestCredentialPoolSelection` showed that pgx retained the supplied
  connection string. Assigning the selected password after parsing and
  suppressing passfile lookup for explicit input kept it out of that
  string. A blocking passfile fixture confirmed the lookup was skipped.
- Removing the last credential file also removes the agent's evidence
  of prior local use. [The operator guide](../../../../docs/agent.md#local-postgresql-passwords)
  describes both intentional removal and accidental loss.

## 6. Candidates for future guidance

- [ ] 🟡 **Check failure side effects.** A correct exit status can hide an unwanted credential change.

  → **Promote to** project test guidance

  > **Why** The invalid SSL mode case initially returned 78 after rewriting the files.
  >
  > **How to apply** For startup migrations, compare file contents and count connection attempts on each rejected input.

- [ ] 📌 **Test configuration rewrites with real templates.** Include surrounding settings in preservation checks.

  → **Promote to** project configuration guidance

  > **Why** A parsed tree can omit comments that operators rely on.
  >
  > **How to apply** For a one-line edit, compare all remaining bytes of an example and add a separate flow-style fixture.
