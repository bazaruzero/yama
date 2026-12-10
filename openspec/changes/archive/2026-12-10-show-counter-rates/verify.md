# Verification

**Change** `show-counter-rates`

**Implementation** `c909298` on local `main`, based on `71aadf8`

**Verified** 2026-12-10

## Behavior

- Configuration tests cover omission, explicit false, scalar and list counter references, a YAML alias, malformed values, and rejection of rate mode on a dynamic family.
- Chart tests exercise the first reading inside the bounds, reset gaps, explicit zero rates, fractional and nanosecond intervals, a non-finite rate, dense interval means, and omission of a reset segment while another counter continues.
- Server tests cover the dashboard, standalone chart, and refresh fragments. Zoom coverage retains source-bound counter samples and the rate setting.
- Four Chromium scenarios passed for local line and stacked column zoom, exact fetched zoom from an interval view, inspection, and source transitions. The local zoom tests check both the resulting values and the absence of a fetch. The rate tests first failed for the targeted missing behavior and passed after implementation.
- Independent review reproduced a dense line crossing a reset and large whole-second delta rounding. Each case was reproduced with a test and verified after correction.

## Repository checks

- `make lint`, `make test`, and `make build` passed in Debian WSL.
- The complete dashboard test run passed 213 of 213 cases with the Windows frontend build and Chromium.
- Strict OpenSpec validation passed all seven items before archive. Application status is `all_done` with five completed tasks.
- Archive added two requirements and updated one. Strict validation passed all six main specs after synchronization.
- The delta adds requirements to `ui-config` and `web-dashboard` and updates the existing interval means requirement. The selected named-series scope, reset behavior, and original coverage rules are consistent with the design.
- The implementation commit was checked on a clean local checkout. Design and planning files are in the OpenSpec change directory.

## Decision

PASS. The verified deltas are in the main specs.
