## 1. Native dashboard HTTPS

- [x] 1.1 Update VERSION once from HEAD 0.35.0 to 0.36.0 before the full suite and verify with `make check-version`.
- [x] 1.2 Add failing strict mapping, path and protected-input tests in internal/web/config and startup, real connection, diagnostic and shutdown tests in cmd/yama-web. Verify each red result before implementing its behavior.
- [x] 1.3 Implement strict loading in internal/web/config and TLS startup and serving in cmd/yama-web. Verify HTTP compatibility, HTTPS and errors with the affected Go tests and review the diff.

## 2. Sandbox and user guidance

- [x] 2.1 Add isolated provisioning tests for sandbox/run.sh and update the existing example checks in grouped_examples_test.go, cmd/yama, cmd/yama-web and internal/config for sandbox/configs. Verify failure before enabling HTTPS.
- [x] 2.2 Configure sandbox/configs/webui.yaml, prepare certificates in sandbox/run.sh and ignore sandbox/tls/ in .gitignore. Verify issuer reuse, SANs, renewal, key permissions and failed provisioning without starting shared services.
- [x] 2.3 Update README.md, configs/webui.yaml.example and docs for HTTPS, logging, client trust, deployment and rollback. Verify examples against the built dashboard and review the diff.

## 3. Review and handoff

- [x] 3.1 Run `make build`, `make check-version`, `make lint`, `make test`, web race and browser checks. Verify an isolated HTTPS connection with explicit trust and an HTTP rejection.
- [x] 3.2 Verify OpenSpec schema, strict validation, English-only additions, whitespace and complete independent review. Leave the change active and unstaged for maintainer review. Repeat `make check-version` after edits and immediately before approved archival.
- [x] 3.3 Apply maintainer feedback to name the TLS section `https` in the parser, diagnostics, examples, sandbox and guides. Verify strict key handling and repeat the affected checks and independent review.
