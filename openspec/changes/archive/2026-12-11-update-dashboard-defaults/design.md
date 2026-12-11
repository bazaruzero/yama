## Context

The frontend resolves time ranges and cadence in Go before rendering both dashboard and standalone views. The browser timer uses the effective cadence sent with the page.

## Goals / Non-Goals

Apply a rolling 15-minute window and a five-second cadence on an unconfigured visit. Preserve valid explicit dashboard and panel ranges, URL cadences and YAML cadence overrides. The agent's own data window and collection interval are outside this change.

## Decisions

- Use one default preset in `internal/web/server/ranges.go` for both range fallback and compact panel URLs. `1h` must travel in a panel URL when selected, even though it remains an available preset. Each rolling request still ends at the request time.
- Change the fallback in `internal/web/config/config.go`. The existing precedence is valid URL value, explicit positive YAML value, then `5s`. Keep strict YAML parsing and the startup error that identifies the file and `refresh.interval` for invalid settings. The current HTML and browser scheduler already consume the resolved values.
- Update `configs/webui.yaml.example` and `sandbox/webui.yaml` because both set the interval explicitly.

## Risks / Trade-offs

A five-second cadence can increase the number of frontend requests. The 15-minute window reduces the history retrieved per default request. Operators can retain a slower configured cadence.

## Migration Plan

Deploy the updated `yama-web` binary. Sites that explicitly set `refresh.interval` keep that value and can omit it to inherit the default. Rolling back to the previous binary restores its implicit defaults.

## Open Questions

None.
