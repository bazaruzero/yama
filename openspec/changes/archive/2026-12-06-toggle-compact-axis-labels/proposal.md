## Why

An operator needs readable Y-axis captions during an investigation without editing configuration or changing original metric values. Compact display is a per-chart viewing preference. The operator replaced the initial UI-05 configuration/unit proposal with an on-page toggle and approved URL persistence and the revised short design on 2026-12-06.

## What Changes

- Add a default-off square inward-arrow icon button to every chart, with orange active styling, accessible pressed state and label.
- Persist the chosen panel's mode in `p.<graph name>.compact=1`, including reload, history and copied/new-tab links.
- Format only Y-axis captions using decimal suffixes and enough precision to distinguish neighboring ticks.
- Change display immediately without a metric request, preserving samples, axis domains, tooltip/legend values and all existing investigation controls.
- Keep the current mode through local zoom, fetched redraws, pending responses and standalone resize.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard`: add per-panel compact-axis view state and make the existing decimal-value requirement explicit about unchanged tooltips and summaries.

`ui-config` is unchanged: no new YAML fields, units or conversion behavior are included.

## Impact

Changes affect the existing Go chart renderer, embedded browser formatting/layout, panel controls, frontend query handling, tests and README. Existing agent API, configuration, storage, CLI and dependency contracts remain unchanged. Deployment continues to replace only `yama-web`.
