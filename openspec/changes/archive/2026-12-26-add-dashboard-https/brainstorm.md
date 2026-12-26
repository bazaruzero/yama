# Direct HTTPS for yama-web

The operator wants to open the dashboard on a server over HTTPS and run
the same setup locally with a private CA. Architecture decisions were
delegated. Review follows implementation. Work starts on main at
`e7fb3332a95cedf71cf5e89f66440d14a4d48a47`.

The browser has one origin. Keep UI pages, assets, fragments and data on
it and leave the server-side agent connection alone. A reverse proxy can
already terminate TLS but requires another service. Mandatory certificates
would break existing installations and tests. Use an optional strict
`https` mapping on the existing `ui.listen` socket. Its presence selects
HTTPS only. A missing or bad pair must never select HTTP.

Use `server_cert` for the PEM certificate chain and `server_key` for the
private key. A private deployment can also give `ca_cert` to check the
chain at startup. This cannot establish browser trust. The client needs
its own trusted issuer and a matching DNS or IP subject alternative name.
Keep the CA signing key out of application configuration.

The actual sandbox now uses `sandbox/configs/webui.yaml`, one loopback
dashboard and one Workload agent. The last upstream commit removed
the former two-agent setup and moved the template. Six baseline Go tests
still refer to removed files. Point those checks at the files the launcher
uses and retain the Workload assertions. Keep the public example usable
without generating secrets.

Use the local OpenSSL CLI in the sandbox only. Reuse the issuer across
restarts, renew the leaf when necessary, and make certificate preparation
independently testable without starting services. Never install a root in
the operator's trust store from the launcher. Keep the default listener on
loopback. Allow an explicit deployment name for remote sandbox tests.
