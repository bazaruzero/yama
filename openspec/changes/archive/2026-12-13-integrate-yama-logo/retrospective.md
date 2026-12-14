# Retrospective for the YAMA dashboard logo

Written on 2026-12-13 after [verification](verify.md) on the logo integration branch.

## 0. Evidence

- `b702677` → `feat(web): integrate the YAMA logo and align dashboard controls`. One local commit before adding the closing reports, 25 files with 595 insertions and 50 deletions. The implementation, artwork and user documentation account for 17 files.
- All 11 tasks passed. About 2.5 hours elapsed from the change scaffold to the last task update, including design review. Active time was not tracked separately.
- Four rounds of implementation, task review and final review involved 12 recorded agent assignments. No external dependencies were added. Post-merge results are unavailable while the branch remains local.
- Seven OpenSpec items passed strict validation. Twelve Go packages ran tests. All 273 browser cases passed across the full run and the isolated retry described in [verify.md](verify.md).

## 1. Wins

Using the same SVG for the web binary and downloads kept the in-page and standalone designs consistent. Every PNG retained its alpha channel through the palette change. A normal reload updated both tabs.

## 2. Misses

- 🟡 Review caught a 38 px shift when the interval editor wrapped at 540 × 640. The compact layout now anchors the logo to the two primary rows. A regression test in `chart_tab.cjs` covers the editor and its error message.
- 📌 The final SVG newline used a different line ending. The staged diff check caught it and all seven PNGs reproduced byte for byte after normalization.

## 3. Plan deviations

The DBA refined the artwork, control layout and palette during review. [The plan](plan.md) incorporated the smaller two-row header and the coffee and copper colors. The category delta updates only the bulk action's position. No manual checks remain deferred.

## 4. Skill and workflow compliance

| Skill | Evidence |
| --- | --- |
| Brainstorming | [Design choices](brainstorm.md) record the selected artwork and the control arrangement. |
| Writing Plans | [The implementation plan](plan.md) separates embedding, two-row controls and the palette. |
| Using Git Worktrees | The existing checkout was retained on a dedicated feature branch. |
| Subagent-Driven Development | Each implementation round had task and final reviews. |
| Test-Driven Development | Tests first exposed the missing SVG, previous control order and old asset URL. |
| Requesting Code Review | The compact alignment issue was reproduced, fixed and reviewed again. |
| Verification Before Completion | The checks and retry are recorded in [verify.md](verify.md). |
| Finishing a Development Branch | The DBA requested a local commit after acceptance. The branch stays available for review. |

### Deliberately skipped steps

A second checkout was omitted. The plan kept the reviewed assets and dashboard in the current feature checkout. For a separate checkout in a future change, resolve the preview and build paths against that checkout before comparing screenshots.

## 5. Surprises

Aligning the image box initially left visible space below the lettering. Tightening the SVG viewport fixed that gap without changing the paths. The approved 68 px height then matched two 30 px control rows and an 8 px gap.

## 6. Promote candidates

- [ ] 📌 Include wrapped input errors in compact header checks. → **Promote to** the web dashboard review checklist.
  > **Why** — A normal header fit at 540 × 640 while the interval editor moved the logo.
  >
  > **How to apply** — After changing header spacing, compare control positions before editing, during editing and with a validation message.
