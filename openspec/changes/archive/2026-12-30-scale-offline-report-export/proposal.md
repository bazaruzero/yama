## Why

DBAs cannot reliably save even one day of PostgreSQL history. The dashboard
rejects a single typed series at page 129 and also rejects highly
compressible reports above 64 MiB of JSON. Both failures look the same.
Investigating an incident requires the complete period, including spikes
and previously hidden series, in one portable file.

## What Changes

- Traverse long histories in bounded pieces and preserve the complete
  selected detail across pieces. Replace whole-report JSON loading with
  indexed, compressed data that the offline reader opens on demand.
- Stage larger downloads in private temporary storage and clean them up
  when the request ends. Offer one validated HTML attachment.
- Replace fixed aggregate limits with optional dashboard controls for
  final HTML size and preparation time. Explain the specific failure.
- Preserve single and paired exploration, comparison trimming, table
  history, all saved view choices and offline privacy.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` changes complete report capture, offline investigation
  and the applicability of live ranked history limits.
- `ui-config` adds optional dashboard export settings.
- `project-documentation` extends the offline dashboard guide.

## Impact

Version impact: minor

The compatible dashboard capability and optional YAML keys move both
programs from 1.0.7 to 1.1.0. Existing YAML remains valid. The dashboard
export route, request shape, attachment type and naming remain compatible.
Each file contains its own reader. Agent HTTP routes and JSON, CLI flags,
stored data and metric meanings remain unchanged. Agents supporting the
configured histories continue to work. No new dependencies or changes to
either binary's logging policy are required.

## Non-goals

No new agent API, collection changes, persistent reports, lossy sampling,
separate files, changes to live limits or guarantees about recipient
hardware. Do not reconstruct missing or expired history.
