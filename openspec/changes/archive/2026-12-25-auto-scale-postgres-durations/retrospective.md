# Retrospective for automatic PostgreSQL durations

## 0. Evidence

The work started at `09dee752ec6d4f4a83628e03fa7c2fa567be77f9` on main.
The local range from that base to HEAD contains zero interim commits.
[Verification](verify.md) records one disposable evidence commit
(`1281a244e002c4e4ad2fbdf410e06444fb90c167`), 29 files changed, 869 insertions(+), 60 deletions(-).
The change took about 23 minutes through verification. All seven tasks
and five plan steps are checked. All ten OpenSpec items validated.

Five agents handled design review, implementation, task review,
whole-change review and corrective work. Both code reviewers checked
the corresponding fixes. No new dependencies were added. There is no post-release
observation window. The single planned commit after archival is
`feat: scale PostgreSQL durations across chart selections`.

## 1. Wins

- One scale per visible selection kept the chart, inspection, thresholds
  and statistics consistent. Browser checks exercised selection and zoom.
- The optional job passed on both sides of the PostgreSQL 17 statistics
  change. The default template kept its original four jobs and ten panels.

## 2. Misses

- 🟡 Decimal midpoints drifted in both directions. Independent review
  and signed regression cases caught the errors in values and thresholds.
- 🟡 Extreme inputs exposed overflow and labels wider than the plot.
  Fallback and width tests now cover those cases.
- 📌 A missing conversion target initially reported the wrong field.

## 3. Plan deviations

The design gained an explicit fallback to the source unit for a view
where promotion to a finer unit would yield infinity. Checked examples
and the compatibility decision stayed within the approved scope.

## 4. Skill and workflow compliance

| Superpowers skill | Use |
| --- | --- |
| brainstorming | ✓ Compared options and recorded the chosen approach in [brainstorm.md](brainstorm.md). |
| writing-plans | ✓ Connected [plan.md](plan.md), the design and the task checklist. |
| using-git-worktrees | ✓ Checked existing worktrees and followed the main checkout policy. |
| subagent-driven-development | ✓ Assigned the vertical task separately from design, code and integration reviews. |
| test-driven-development | ✓ Observed rejected settings and failing chart, browser and example cases before implementation. |
| requesting-code-review | ✓ Independent task and whole-change review, including follow-up on findings. |
| verification-before-completion | ✓ Ran the tests and compared commit evidence with all reviewed files. |
| finishing-a-development-branch | ✓ Followed the requested single local commit on main after archival. |

## 5. Surprises

The same formatting rule must handle both 0.5005 ms in microseconds
and 71.1 seconds in minutes. Rounding the quotient after binary floating
point division can change the last displayed digit.

## 6. Candidates for future guidance

- [ ] 🟡 **Check decimal ties on both sides of the source unit.**
  → **Promote to** dashboard testing guidance.
  > **Why** A conversion can shift a decimal tie just below the rounding boundary.
  > **How to apply** Test both signs in readings and threshold labels at zero and nonzero precision.
- [ ] 📌 **Test extreme finite limits separately from the visible peak.**
  → **Promote to** chart rendering guidance.
  > **Why** A limit can exceed every observation by hundreds of orders of magnitude.
  > **How to apply** Assert finite geometry and a positive plot width for the full panel.
