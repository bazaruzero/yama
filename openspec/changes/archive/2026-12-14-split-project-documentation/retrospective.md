# Retrospective

**Change** `split-project-documentation` on 2026-12-14

## 0. Evidence

- The root README went from 1,127 to 68 lines. The 42-line index in
  `docs/README.md` links seven topic guides and four configuration templates.
- All nine [tasks](tasks.md) and eleven [plan steps](plan.md) passed.
  About 33 minutes elapsed from change creation to verification, including
  maintainer review. Active hours were not tracked separately.
- Seven worker and reviewer assignments covered the two writing tasks,
  their reviews, the complete change, final corrections and a second check.
- The [verification report](verify.md) records all seven OpenSpec items
  passing strict validation, twelve passing Go test packages and the
  PostgreSQL 17.12 trial. There are no new runtime dependencies.
- Verification chain: `290ade0` → one temporary local snapshot of the 17
  reviewed paths (+1,601 / −1,100 lines). The project checkout remained
  at the base for one final commit including the archive. Post-release
  outcomes are unknown.

## 1. Wins

The trial followed the same metric from a scheduled query through the API
to the Connectivity panel. Running all eight YAML snippets through the
programs also checked the link between file queries and agent settings.
The navigation check included the contributor link from the bridge.

## 2. Misses

- 📌 The first trial assumed the sample ports were free. Both were occupied.
  The rerun used free loopback ports and left the existing services alone.
- 📌 Review found three inherited gaps in the reference material. The guides
  now explain empty time bounds, logged column differences and fetching
  complete dynamic snapshots.

## 3. Plan deviations

During review the maintainer requested the project logo and then removed
the duplicate heading. The SVG became the heading with the full name as
alternative text. A comparison confirmed that the Quick Start stayed intact.

## 4. Skill and workflow compliance

| Practice | Evidence |
| --- | --- |
| Brainstorming and writing plans | The [approaches](brainstorm.md) led to a short first run and task-based index. |
| Using Git worktrees | The maintainer chose the existing `main` checkout. A disposable local copy isolated the commit check. |
| Subagent-driven development | Two writing assignments received separate reviews and one overall review. |
| Test-driven development | The initial navigation check detected missing entry points. It passed after the split. Runtime examples were exercised without adding prose assertions to the Go suite. |
| Requesting and receiving code review | All three reference corrections passed a focused re-review. |
| Verification before completion and finishing a development branch | The maintainer approved one local commit after apply. The final checks covered the reviewed content and repository state. |

### Deliberately Skipped Skills

None. The bridge's documented verification checklist supplied the checks
because the optional verification integration was unavailable.

## 5. Surprises

The old README described `sandbox/run.sh` as clearing history. That line
was commented out, while the broad process stop was still active. The
development guide now explains the actual behavior.

## 6. Promote candidates

- [ ] 📌 Check the full first run after changing the sample configuration. → **Promote to** contributor guidance.
  > **Why** A successful source check can coexist with missing readings.
  > **How to apply** Verify a recent point and its corresponding graph using a temporary database and available loopback ports.
