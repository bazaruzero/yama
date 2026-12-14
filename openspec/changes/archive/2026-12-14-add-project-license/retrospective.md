# Retrospective

**Change** `add-project-license` on 2026-12-14

## 0. Evidence

- The [verification report](verify.md) covers the isolated commit chain
  `8bae8ad` → `d008efe` with 1,902 insertions and 14 deletions in 13 files.
  The main checkout remained at the base for a single commit with the archive.
- All nine [tasks](tasks.md) and ten [plan steps](plan.md) passed. Six
  assignments covered two implementation tasks, two task reviews and two
  full reviews. Active time was approximately half an hour.
- All eight OpenSpec items passed strict validation before archive.
  Twelve Go packages passed uncached tests. Two had no tests.
- No dependencies were added. Post-release outcomes are unknown.

## 1. Wins

The license matches the GNU download exactly. Keeping the version choice
in the README made it possible to state the grant explicitly and preserve
the standard appendix. The binary manifests identified 21 modules in
`yama` and one in `yama-web`. Both lists matched the notices.

## 2. Misses

- 📌 A heading containing `2.0` produced different Markdown fragments
  across renderers. After simplifying the heading, all 15 distinct
  internal links in the notices resolved.

## 3. Plan deviations

Maintainer feedback added [Task 2](plan.md) to the original licensing
work. The new branch rule also required a change to the bridge workspace
step. Checking the generated apply instructions verified the fix without
changing the artifact graph.

## 4. Skill and workflow compliance

| Skill | Use in this change |
| --- | --- |
| Brainstorming and writing plans | ✓ The [decision](brainstorm.md) and plan cover the grant, attribution and maintainer feedback. |
| Using Git worktrees | ✓ The maintainer selected the existing `main` checkout. The unused worktree was removed before implementation. |
| Subagent-driven development | ✓ Each task had a separate implementer and reviewer. |
| Test-driven development | ✓ Initial checks detected missing license files, links and conflicting workspace instructions. The same scenarios passed after the edits. |
| Requesting code review | ✓ Both tasks and both full reviews passed. |
| Verification before completion and finishing a development branch | ✓ The maintainer authorized one local commit after review. A disposable clone supplied the bridge evidence. |

### Deliberately Skipped Skills

None. The bridge's documented CLI checks covered verification in the
absence of the optional editor integration.

## 5. Surprises

The top-level module licenses did not cover every notice. For example,
Ristretto includes a separate `z/LICENSE` and YAML ships a `NOTICE`.
The notices document includes both.

## 6. Promote candidates

- [ ] 📌 Retest the generated workspace step after a bridge upgrade. → **Promote to** the bridge upgrade guide.
  > **Why** The upstream default can conflict with the maintainer's branch choice.
  > **How to apply** Inspect the generated apply instructions for new, explicitly targeted and resumed work.
