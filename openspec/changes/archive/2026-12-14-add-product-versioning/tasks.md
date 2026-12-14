## 1. Build identity and command behavior

- [x] 1.1 Add failing clean, modified and unknown revision cases in `version_test.go` and flag and startup cases in `cmd/yama` and `cmd/yama-web`. Verify the focused tests fail for the missing behavior.
- [x] 1.2 Add root `VERSION` and `version.go`. Verify that the same numeric version drives both commands and the build cases pass.
- [x] 1.3 Wire the flag and startup log in `cmd/yama/main.go` and `cmd/yama-web/main.go`. Verify both command packages, offline binaries, help and normal failure handling.

## 2. Automated check and contributor workflow

- [x] 2.1 Add failing table tests for the policy in `version_policy_test.go`. Verify the baseline, format, declaration and increment cases.
- [x] 2.2 Implement the check in the root test package and add `make check-version` in `Makefile`. Verify the real active change and failure cases without changing the baseline.
- [x] 2.3 Update `AGENTS.md`, `openspec/config.yaml` and `docs/development.md`. Verify that generated OpenSpec instructions carry the decision and check through review.

## 3. Operator guidance and apply checks

- [x] 3.1 Update `README.md`, `docs/agent.md` and `docs/dashboard.md`. Check the examples against the built programs and verify that YAML examples remain applicable.
- [x] 3.2 Run `make build`, `make check-version`, `make lint` and `make test`. Verify CLI output and startup logs for both binaries.
- [x] 3.3 Validate the bridge and all OpenSpec items in strict mode. Check language, links, whitespace, independent reviews and the full diff. Leave the change open and unstaged for review.
