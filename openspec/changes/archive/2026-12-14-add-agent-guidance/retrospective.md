# Retrospective

**Change** `add-agent-guidance` on 2026-12-14

## 0. Evidence

- Local `main` stayed at `c0563ae` through review. The isolated check
  covered `c0563ae` → `dd20273` with nine files, 346 insertions and one
  deletion. The final local commit includes the archive and synced spec.
- All six [tasks](tasks.md) and eight [plan steps](plan.md) passed.
  Creation to verification took about 21 minutes including review.
  Active time was not measured separately.
- Eight assistants took part, with one follow-up assignment for fixes.
  No dependencies were added. Post-release outcomes are unknown.
- The [verification report](verify.md) records eight valid OpenSpec items,
  twelve passing Go test packages and 46 valid local links before archive.

## 1. Wins

The initial handoff trial proposed two commits. With `AGENTS.md`, a new
assistant kept the change open for review and described one local commit
after approval. A separate trial found the guide from `docs/README.md`
without automatic instruction loading.

## 2. Misses

- 📌 The first draft assumed a single checkout. Review added
  `git worktree list` before creating another change.
- 📌 The original whitespace check missed staged and untracked files.
  The guide now covers all three file states.

## 3. Plan deviations

Maintainer review limited the English requirement to repository content
and commit messages. The guide and [delta](specs/project-documentation/spec.md)
now agree on that scope.

## 4. Skill and workflow compliance

| Practice | Evidence |
| --- | --- |
| Brainstorming and writing plans | The [alternatives](brainstorm.md) led to one root guide and one link from the development guide. |
| Using Git worktrees | The maintainer chose the current main checkout. A disposable clone isolated the commit check. |
| Subagent-driven development | An independent writer and reviewers handled the task, full change and corrections. |
| Test-driven development | Fresh assistants tried the same handoff before and after the guide was added. |
| Requesting and receiving code review | Both findings in section 2 passed a focused review. |
| Verification before completion and finishing a development branch | The maintainer approved local completion after apply. Tests and the reviewed file comparison passed. |

### Deliberately Skipped Skills

None. The bridge checklist supplied the verification steps because the
optional OpenSpec verification integration was unavailable.

## 5. Surprises

The assistant in the initial trial already knew to avoid the shared
sandbox launcher. The gap was the order of verification, archive and
commit after review.

## 6. Promote candidates

- [ ] 📌 Test workflow edits with a fresh assistant. → **Promote to** contributor guidance.
  > **Why** A reader can find every command and still propose the wrong commit sequence.
  > **How to apply** Ask what happens before and after approval when an unrelated commit is already present.
