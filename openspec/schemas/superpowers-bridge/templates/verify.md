# Verification Report

> After implementation and maintainer approval, check the completed work against
> the specs, design and tasks. Use `openspec-verify-change` if available or run
> the checks below manually. Correct blocking findings and rerun verification.

**Change**: `<change-name>`
**Verified at**: `YYYY-MM-DD HH:mm`
**Verifier**: `<person or agent>`

---

## 1. Structural Validation (`openspec validate --all --json`)

- [ ] Every item reports `"valid": true`.

**Result**

```text
<validation summary>
```

Record the ID and issues for each failed item.

| Item | Type | Issues |
|---|---|---|
| — | — | — |

---

## 2. Task Completion (`tasks.md`)

- [ ] Every task is checked (`- [x]`).

| Incomplete task | Reason | Blocks archive? |
|---|---|---|
| — | — | — |

---

## 3. Delta Spec Sync State

Compare each capability under `openspec/changes/<name>/specs/` with
`openspec/specs/<capability>/spec.md`. Record N/A if there are no delta specs.

| Capability | Sync state | Notes |
|---|---|---|
| — | ✓ Already synced / ✗ Needs sync / N/A | — |

---

## 4. Design / Specs Coherence Spot Check

Compare decisions in `design.md` with requirements and scenarios in the change's specs.

| Sample | Design decision | Requirement or scenario | Difference |
|---|---|---|---|
| — | — | — | — |

**Drift warnings** (non-blocking)

- <describe each difference or enter "none">

---

## 5. Implementation Signal

Follow the "Isolated commit evidence" procedure in `docs/development.md`
after maintainer approval. Run the schema's commit precheck in the disposable
local copy and its task precheck against the change's completed checklist.
Both counts must be positive before writing this report.

- [ ] The evidence copy is clean and its comparison base matches the recorded starting commit.
- [ ] The evidence commit contains the approved changes and artifacts. Its full diff and file contents match the reviewed working copy, including additions and deletions.

**Evidence commit range**: `<base-sha>..<evidence-sha>`
**Precheck results**: <commit count and completed task count>
**Comparison evidence**: <how the base, diff and file contents were confirmed>

---

## 6. Front-Door Routing Leak Detector (warning, non-blocking)

Check for design output outside the change directory.

```bash
ls docs/superpowers/specs/*.md 2>/dev/null
```

- [ ] The directory contains no matching files, or every match predates the schema installation and belongs there.

| File | Content captured in the change? | Recommended action |
|---|---|---|
| — | — | — |

Record a warning for misplaced output. Capture it in
`openspec/changes/<name>/brainstorm.md` or `design.md` before removing the misplaced file.

---

## 7. Deferred Manual Dogfood vs Automated Test Equivalence

List every manual smoke or dogfood check marked `[~]` in `plan.md`. A test is
equivalent if its assertions cover every expected outcome of the manual check.
Identify the layers exercised and the assertions that establish coverage.

| Deferred manual check (plan section) | Equivalent automated test | Coverage assessment | Coverage gap? |
|---|---|---|---|
| — | — | — | — |

Record each real gap and its follow-up in retrospective Misses. A documented
gap can still pass. Leave this section empty only when the plan has no
`[~]` entries. Missing analysis of deferred checks requires FAIL.

---

## Overall Decision

- [ ] ✅ PASS — proceed to the retrospective and archive.
- [ ] ⚠️ PASS WITH WARNINGS — proceed with these warnings: `<summary>`
- [ ] ❌ FAIL — correct the affected artifact and rerun verification.

**Next step**: <action to take>
