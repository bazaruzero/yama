# Retrospective for redesign-yama-web

## 0. Evidence

- The working branch remained at `b4d63e3` through verification.
  The isolated chain `b4d63e3 → a8154ab` contained one temporary
  commit with 4,681 insertions and 1,519 deletions across 85 files
  before reports, specification sync and archive. The approved outcome
  is one local commit on `main`.
- All 32 tasks and 32 plan checkboxes are complete. The three
  implementation and review windows took about 2.5 hours in total,
  estimated from task reports and test logs, excluding the waits for
  maintainer feedback. At least 14 distinct implementation, review
  and correction assignments are documented across the five plan
  tasks. Follow-up reviews reused existing reviewers.
- As recorded in `verify.md`, all ten OpenSpec items were valid before
  archive. The build, version check, lint, Go tests and web race tests
  passed. All 451 checks in the 19 JavaScript and browser suites passed.
  The four product views were checked at six widths.
- The change adds no dependencies. Both programs advance to 0.13.0.
  No post-release observations are available at local closeout.

## 1. Wins

- A single shared template in `templates/load-button.tmpl` serves all
  four views. `TestSharedLogo` covers the directory plus three online
  and three offline views. The delivered files matched all 25 A5
  originals. Only two SVGs ship in the web binary.
- `testdata/metric_table.cjs` and `TestTableDetails` distinguish the
  displayed snapshot cutoff from the observation time. The checks
  exercise a pending request, replacement and loss of the snapshot.
- Independent task review caught focus and click handling on the
  remembered source timestamp. The directory fixture now checks
  keyboard scrolling, recovery and pointer interaction.

## 2. Misses

- 🟡 The first combined run after the table details revision passed
  439 of 445 checks. Six navigation failures occurred in
  `date_time_picker.cjs` under load. The file passed 31 of 31 in
  isolation with its original timeouts. The final run scheduled it
  separately and passed all 451 checks.
- 🟡 A shared identity selector affected directory cells. Scoping
  the dashboard selector in `assets/app.css` restored the directory
  layout. The follow-up check covered eight widths.
- 📌 The first A5 catalog reused the repository heading below its own
  title. Review caught the second top-level heading. The preview in
  `logo/README.md` now uses a centered paragraph.

## 3. Plan deviations

| Plan task | Adjustment | Reason |
| --- | --- | --- |
| 2 | Scroll the custom period editor into view on explicit selection. | The calendar could otherwise open above the viewport after scrolling. |
| 4 | Add a feedback round to move the table cutoff into the details popover. | The maintainer wanted to reduce persistent header text while retaining the exact time. |
| 5 | Replace the earlier ridge and tab mark with the A5 chart. Add light and dark README artwork. | The maintainer selected the chart study after reviewing the new interface. |

## 4. Skill and workflow compliance

| Superpowers skill | Use in this change |
| --- | --- |
| brainstorming | ✓ The layout comparisons and maintainer decisions are in `brainstorm.md`. |
| writing-plans | ✓ Five implementation tasks and their checks are in `plan.md`. |
| using-git-worktrees | ✓ The worktree inventory and project policy pointed to the existing `main` checkout. |
| subagent-driven-development | ✓ The five plan tasks and the combined change received independent review. |
| test-driven-development | ✓ New Go and Chromium cases failed on the old UI before the corresponding fixes. |
| requesting-code-review and receiving-code-review | ✓ Review findings were reproduced, corrected and rechecked, including the catalog heading. |
| verification-before-completion | ✓ The seven checks in `verify.md` include a full comparison with the isolated commit. |
| finishing-a-development-branch | ✓ The maintainer selected a local commit on `main`. The verified temporary copy was removed. |

### Deliberately Skipped Skills

None. The project calls for the existing checkout and a single commit
after approval. The available OpenSpec CLI supplied the verification
procedure.

## 5. Surprises

Windows Git reported a clean verification copy while WSL listed 832
modified paths. Each difference was a line ending introduced during
checkout. Matching the copy's Git settings to the Windows checkout
made both status checks clean. Every one of the 918 committed blobs
matched the working repository. No project Git settings changed.

## 6. Promote candidates

- [ ] 🟡 **Keep short navigation timeouts meaningful.** Run the calendar suite separately when a busy test host delays navigation.
  → **Promote to** project guidance in `docs/development.md`.
  > **Why** Six failures preceded any calendar assertion and the same 31 checks passed in isolation.
  > **How to apply** When a browser batch times out on navigation, replay the affected suite alone on the same binary before changing timeouts.
- [ ] 📌 **Check line endings in isolated verification copies.** Use a consistent checkout policy across Git clients.
  → **Promote to** the isolated evidence procedure in `docs/development.md`.
  > **Why** Windows and WSL disagreed on 832 unchanged files in the temporary copy.
  > **How to apply** When two clients share a verification copy, compare their line-ending settings and the committed blobs before attributing differences to the implementation.
