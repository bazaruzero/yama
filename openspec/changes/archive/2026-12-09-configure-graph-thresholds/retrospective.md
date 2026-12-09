# Retrospective for graph thresholds

## 0. Evidence

The development base was `c4ed474`. The operator approved the feature on 2026-12-09. All eight tasks completed and seven agents contributed implementation or review. The implementation, tests and user documentation changed 21 files with 1,209 added lines and 100 removed lines. The feature uses the existing Go packages and embedded frontend assets.

Strict OpenSpec validation, the fresh Go suite and all 11 focused Chromium cases passed. The implementation and OpenSpec closeout form one local commit. See [verify.md](verify.md) for the full verification record.

## 1. Wins

- The config tests exercised defaults, optional fields and strict YAML tags before the parser was implemented. Examples cover a named graph and a dynamic graph.
- Browser checks linked plot geometry to operator interaction. At a crossing, the tooltip keeps both values readable. A tap follows its threshold through a panel replacement, and zoom works from the line.

## 2. Misses

- 🟡 A collector scheduler case and several browser cases failed during earlier runs. Unchanged isolated reruns passed. The closeout Go and focused Chromium runs passed on the approved implementation.

## 3. Plan deviations

Review added three regression cases. A fractional threshold determines the scale of a zero-only stack. A long caption preserves the measured row. A tapped threshold survives live chart replacement. The cases extended the existing rendering and inspection tasks.

## 4. Skill and workflow compliance

- Brainstorming and Writing Plans captured the operator's display choice and the configuration, rendering and inspection tasks.
- Using Git Worktrees identified the existing checkout on the operator's selected branch. That checkout held the implementation and review.
- Subagent-Driven Development, Test-Driven Development and Requesting Code Review produced failing tests first, scoped reviews, and a final review of the integrated change and fixes.
- Finishing a Development Branch repeated verification and applied the operator's local commit decision.

## 5. Surprises

The zero-only stack used a chart fallback of one before threshold values were considered. At that scale, a small configured fractional line could lie almost on the baseline. Combining observations and thresholds first makes the fractional value visible and retains the fallback for an entirely zero range.

## 6. Follow-up

- [ ] 📌 Include zero-only, fractional and unconfigured cases when extending chart scale tests.
  - **Promote to** the chart regression checklist for new scale inputs.
  - **Why** A default domain can obscure a valid configured value.
  - **How to apply** Verify the value's projected position and the baseline in both render paths.
