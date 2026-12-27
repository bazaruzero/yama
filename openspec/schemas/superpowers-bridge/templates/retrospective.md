# Retrospective: <change-name>

> Written: <YYYY-MM-DD> (after verification passed)
> Commit range: `<base-sha>..<head-sha>`
> Worktree: <path or "merged to main">

---

## 0. Evidence

Use the commit log and messages, `tasks.md` and `verify.md` to record the
figures below. Refer to these figures in Wins and Misses. When using isolated
commit evidence, identify the reviewed range recorded in `verify.md`.

- **Commit range**: `<base-sha>..<head-sha>` (<n> commits)
- **Diff size**: <lines added and removed, number of files>
- **Tasks done**: <completed>/<total> (count completed tasks, including indented subtasks, with `grep -cE '^\s*- \[x\]' tasks.md`)
- **Active hours**: <estimate>
- **Subagent dispatches**: <count or "n/a">
- **New external dependencies**: <list with licenses and versions, or "none">
- **Bugs encountered post-merge**: <count and one line per bug, "none" or "not yet merged">
- **OpenSpec validate state at archive**: <pass / fail / not-run>
- **Test coverage signal**: <test count, coverage percentage or "n/a">

Commit chain in chronological order:

```text
<base-sha> <starting point>
...
<head-sha> <latest reviewed commit summary>
```

---

## 1. Wins

- [evidence: <section 0 figure, commit, file or test>] <what worked>

## 2. Misses

- 🔴 [blocking | evidence: ...] <description>
- 🟡 [painful  | evidence: ...] <description>
- 📌 [nit      | evidence: ...] <description>

## 3. Plan deviations

| Plan task | What changed | Why |
|-----------|--------------|-----|
| 1.2       | ...          | ... |

## 4. Skill / workflow compliance

| Skill                                            | Used |
|--------------------------------------------------|------|
| superpowers:brainstorming                        |      |
| superpowers:writing-plans                        |      |
| superpowers:using-git-worktrees                  |      |
| superpowers:subagent-driven-development          |      |
| (transitive) superpowers:test-driven-development |      |
| (transitive) superpowers:requesting-code-review  |      |
| superpowers:finishing-a-development-branch       |      |

> Mark each skill ✓ or ✗. The schema expects all skills to be used.
> Explain every ✗ below.

### Deliberately Skipped Skills

Leave this subsection empty if all skills were used. For each exception, answer
all three questions.

- **`<skill name>`**
  - **What was skipped**: <the whole skill or the specific step>
  - **Why this cycle**: <identify the trigger with a commit, log line or observed behavior>
  - **How to prevent recurrence**: choose one and give the requested detail.
    - `schema graph fix` — identify the section of schema.yaml to change.
    - `skill description tightening` — identify the skill and frontmatter or instruction to revise.
    - `project guidance trigger` — specify the rule to add to the project's guidance.
    - `scope-judgment rule` — explain how to assess the scope of similar changes.
    - `one-off — schema boundary case, no prevention possible` — explain the boundary and why prevention is infeasible.

If multiple cycles skip the same skill and identify the same remedy, record
the pattern in section 6 and propose the corresponding schema or skill change.

## 5. Surprises

- <which assumption proved wrong and what showed it>

## 6. Promote candidates → long-term learning

Use one unchecked item per candidate. Give its severity (🔴, 🟡 or 📌), a short
rule, a destination (memory, project guidance, schema, skill or one-off), the
reason and when to apply it. Mark it complete when promoted.

Review unchecked items from earlier cycles with
`grep -A 5 '^- \[ \]' openspec/changes/archive/*/retrospective.md`. Carry a
candidate forward, promote it or record why it is stale.

- [ ] 🔴 **<short rule>** → **Promote to memory** (type: feedback)
  > **Why**: <incident or preference behind the rule>
  > **How to apply**: <file, phase or decision where it applies>

- [ ] 🟡 **<another candidate>** → **Promote to project guidance** (`<file and section>`)
  > **Why**: <evidence for the rule>
  > **How to apply**: <when the rule applies>

- [ ] 📌 **<one-off observation>** → **One-off**
  > **Why**: <what makes this case specific to the cycle>
  > **How to apply**: <where to retain the observation>
