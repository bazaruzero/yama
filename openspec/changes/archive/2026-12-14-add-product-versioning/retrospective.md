# Retrospective

**Change** `add-product-versioning` on 2026-12-14 in the existing `main` checkout.

## 0. Evidence

- The [verification report](verify.md) records the temporary local chain
  `a076fec` → `13426b0`. One verification commit covered 24 files with
  1,169 insertions and 16 deletions. The primary range `a076fec..HEAD`
  had zero commits before finalization, preserving the single-commit workflow.
- All nine [tasks](tasks.md) and eleven [plan steps](plan.md) passed.
  Active time was approximately half an hour. Seven subagents covered
  implementation, independent reviews, corrections and rechecks.
- All eight OpenSpec items passed strict validation before archive.
  Fourteen Go packages passed uncached tests. Two had no test files.
- No external dependencies were added. Post-release outcomes are unknown.

## 1. Wins

Embedding `VERSION` gave both commands a shared identity. The isolated
commit in [verification](verify.md) produced two clean `0.1.0` outputs
while the primary checkout still reported `0.1.0-dev`. Running the flag
with the services already listening also exercised the early return
while the agent held its storage lock.

## 2. Misses

- 🟡 The first proposal search accepted a file in place of the changes
  directory and ignored a directory with denied access. Explicit directory
  reads and `TestVersionPolicyProposalDiscovery` fixed the issue. Both
  invalid layouts now fail the check.
- 📌 The initial dashboard upgrade instructions assumed every installed
  binary understood `--version`. The pre-change command tests had already
  shown otherwise. The guide now points older installations to API checks.

## 3. Plan deviations

The two command packages share a black-box test helper in
`cmd/internal/cmdtest`. This kept the assertions for streams, configuration
errors and an untouched directory identical across executables. The
[scope](brainstorm.md) stayed unchanged.

## 4. Skill and workflow compliance

| Skill | Use in this change |
| --- | --- |
| Brainstorming | ✓ Captured the shared version and one change per increment in the [decision record](brainstorm.md). |
| Writing plans | ✓ Mapped the two implementation tasks to executable checks. |
| Using Git worktrees | ✓ Followed the project policy to reuse the existing main checkout. |
| Subagent-driven development | ✓ Used distinct implementers for the two tasks. |
| Test-driven development | ✓ Reproduced missing CLI behavior and incorrect version decisions before implementation. |
| Requesting code review | ✓ Reviewed each task, the complete diff and both corrections independently. |
| Verification before completion | ✓ Repeated the checks after approval and verified committed bytes in isolation. |
| Finishing a development branch | ✓ Applied the maintainer's choice of one local commit on main. Publishing requires separate authorization. |

### Deliberately Skipped Skills

None. The documented CLI verification procedure covered the optional
editor integration.

## 5. Surprises

An empty proposal search could indicate a filesystem failure. The
before-and-after check in section 2 distinguished this from the normal
case of a repository containing only archived proposals.

## 6. Promote candidates

- [ ] 📌 Check upgrades from the last unversioned binaries when introducing new inspection commands. → **Promote to** operator documentation review.
  > **Why** Operators may need to inspect a deployed agent before they replace it.
  > **How to apply** When a new command supports upgrade planning, include a check available on older installations.
