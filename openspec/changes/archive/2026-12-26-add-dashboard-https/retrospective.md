# Retrospective for direct dashboard HTTPS

Written on 2026-12-26 after [verification](verify.md) passed in the
existing `main` checkout.

## 0. Evidence

- **History** The working repository had zero preliminary commits above
  `e7fb333`. The disposable verification range `e7fb333..eb10c61`
  contained one commit.
- **Reviewed diff** 32 files with 1,739 additions and 252 deletions before
  verification, retrospective and archive.
- **Completion** 9/9 [tasks](tasks.md) and 14/14 [plan steps](plan.md).
- **Active time** Approximately one hour, excluding the maintainer review interval.
- **Subagents** Nine distinct implementation and review assignments,
  including the final key validation fix and the naming feedback.
- **Dependencies** No new Go module or bundled asset. The sandbox uses
  the host's OpenSSL 3 CLI, Bash, `flock`, `cmp` and GNU file utilities.
- **Post-merge defects** No observation period at archive time.
- **Validation** All ten OpenSpec items and the bridge schema passed.
- **Coverage** The uncached Go suite, serialized dashboard race checks
  and isolated TLS checks passed. Chrome passed 520/520 checks before
  the naming feedback and 127/127 focused checks on the renamed build.

Local history planned from `e7fb333` to one commit adding dashboard HTTPS,
sandbox certificate provisioning and the complete OpenSpec archive.

## 1. Wins

- `TestHTTPSLifecycle` used real sockets to verify both transports,
  including a successful HTTPS request after a failed TLS handshake.
- Certificate-only preparation allowed `TestCertificates` and
  `TestRepairServer` to exercise the real issuer without starting the
  agent. A one-day certificate was renewed with the same CA.
- `TestHTTPSLogConflicts` and `TestHTTPSArchiveProtection` distinguished
  conflicting active output paths from closed files that maintenance
  must leave alone.

## 2. Misses

- 🟡 Six baseline checks still targeted files removed by `e7fb333`.
  Task 2 aligned the tests with the single Workload sandbox.
- 🟡 The initial loader trusted the first decoded private key and could
  skip an indented certificate. Review added exact chain comparisons and
  single-block key checks in `cmd/yama-web/https.go`.
- 🟡 An inherited `CDPATH` could direct certificate setup into a different
  directory. `TestIgnoreCDPATH` reproduced the problem with a decoy.
- 📌 Concurrent browser and race checks hit timeouts in source history
  and zoom. Separate reruns passed with the original deadlines.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| 1.3 | Checked that the validated chain matches the served chain and that the key file contains one complete block | PEM helpers can skip invalid input |
| 2.2 | Cleared inherited directory search paths before changing directories | Certificate preparation must stay under the intended sandbox |
| 3.3 | Renamed the proposed section to `https` after review | The maintainer wanted the setting to express the enabled protocol directly |

## 4. Skill and workflow compliance

| Skill | Use |
| --- | --- |
| superpowers:brainstorming | ✓ Compared transport and deployment choices in the [brainstorm](brainstorm.md) |
| superpowers:writing-plans | ✓ Broke the design into testable steps in the [plan](plan.md) |
| superpowers:using-git-worktrees | ✓ Inspected worktrees and retained the requested main checkout |
| superpowers:subagent-driven-development | ✓ Assigned implementation and review separately |
| superpowers:test-driven-development | ✓ Observed failing examples before each behavioral change, including the section rename |
| superpowers:requesting-code-review | ✓ Reviewed tasks, fixes and the complete implementation independently |
| superpowers:finishing-a-development-branch | ✓ Selected the maintainer-approved single local commit path and checked the integrated code |

## 5. Surprises

`TestHTTPSStartup` showed that a matching key can hide a truncated second
PEM block. A successful handshake with the first identity alone cannot
establish that the complete file was valid. The final tests also exercise
a broken prefix, two valid keys and surrounding whitespace.

## 6. Candidates for future guidance

- [ ] 🟡 **Test partially valid credential files.** Include valid material
  beside a damaged block when adding a new file loader.
  → **Promote to** project testing guidance.
  > **Why** A library may stop after the first usable block.
  > **How to apply** Verify the complete input before reporting readiness and test that failures hide private values.

- [ ] 📌 **Exercise launchers from a different working directory.**
  Include a decoy directory in the inherited environment.
  → **Promote to** sandbox testing guidance.
  > **Why** The caller's directory search settings can redirect writes.
  > **How to apply** Run a temporary copy with a controlled environment and assert that the decoy remains unchanged.
