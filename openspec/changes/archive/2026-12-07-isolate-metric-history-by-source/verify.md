# Verification Report

DATA-01, `isolate-metric-history-by-source`, was verified and accepted by the operator on 2026-12-07 in Europe/Moscow.

## 1. Structural validation

`openspec validate --all --strict --json` passed for the active change and all six main specifications. Existing requirement-length notices are informational. Raw commands, results, and review notes are in the ignored `.superpowers/sdd/plan/` workspace.

Closeout verified all eight artifacts and all ten tasks before archiving. Strict validation passed seven items before the move and all six remaining specs after it. OpenSpec reported zero active changes. The CLI emitted a non-blocking advisory about the number of delta requirements.

## 2. Task completion

- All 10 OpenSpec tasks and 22 implementation-plan steps are complete.
- `make lint`, `make test` across ten tested Go packages, and `make build` passed after the final fix. Both Windows builds passed. All four example YAML files load with the existing configuration readers.
- The four existing Chromium suites passed 117 cases before the final history fix. On the final build, all 11 source-history cases and 11 focused existing calendar, zoom, chart-tab and compact-axis cases passed. The nine Node formatter cases passed.
- The final loopback preview verified a live source switch with refresh off, explicit recovery from an old chart link, and a readable standalone chart at 320 px. Chromium reported zero page errors.
- Changed JavaScript syntax and tracked and untracked file whitespace checks passed.
- Closeout repeated `make lint` and `make test` after confirming the accepted hashes of all 44 implementation paths.

See `apply-final-history-go.log`, `apply-example-configs.log`, `task-4-regressions-green.log`, `task-4-history-source-green.log`, the four focused history logs, `apply-node-formatters.log`, and `preview-final-history-ready.log`.

## 3. Delta specification sync state

| Capability | Status | Synchronized changes |
| --- | --- | --- |
| `agent-config` | Synced | Configured PostgreSQL source identity |
| `metric-collection` | Synced | Source attribution at collection time |
| `metric-storage` | Synced | Scoped time-range retrieval and durable source separation |
| `metric-api` | Synced | Scoped metric data retrieval and current source discovery |
| `ui-config` | Synced | Configured agent endpoint for display |
| `web-dashboard` | Synced | Server-side retrieval, refresh and recovery, deployment context, data ownership and source-aware navigation |

Closeout synchronized eight additions and five modifications, preserving existing purposes, unrelated requirements, and all scenario headings in the revised requirements. Comparison is recorded in `closeout-spec-sync.json`. All six main specifications passed strict validation after synchronization.

## 4. Design and specification coherence

| Contract | Evidence |
| --- | --- |
| Effective PostgreSQL identity | Go tests cover explicit and omitted defaults, distinct tuple fields, exact UTF-8, IPv6, connection argument escaping and invalid inputs. Discovery validates the same descriptor used by the agent. |
| Durable history partition | Real Badger tests cover same-named metrics and overlapping timestamps for separate sources, legacy coexistence, signed timestamp order, supported metric names, registration failures and an A→B→A reopen. Collection tests cover scalar and multi-metric writes. |
| API contract | Tests verify discovery before any point, original point arrays, current-source proof, strict selectors, conflicts before querying, no-store responses, and cancellation. The web client rejects redirects, invalid provenance and absent numeric readings. |
| Header and rendering | Both page types show Web UI, Agent and Metrics source with their respective effective values. HTTP tests cover one source per assembled page, bounded rediscovery, unavailable and mismatch states, recovery without panels, and native pinned links. |
| Browser source ownership | Chromium tests cover held refresh and zoom, cached zoom scope, disabled polling, raw URL preservation, native links, loss of source proof and an exact pinned Back reload. The preview confirmed a visible source change and explicit recovery in a separate chart view. |
| Upgrade and rollback | The README explains ordering, legacy records, rollback from a pre-upgrade backup and the configured tuple boundary. The example configurations parse without additional fields. |

Independent task reviews accepted the storage, API, web server and browser changes. The integrated review found a pending response could unpin a Back destination. Chromium reproduced the second unpinned navigation. The fix suspends the outgoing document before history reload. The scoped re-review accepted the fix and found no new critical or important issues. The saved regression verifies the exact pinned reload, the aborted request, cleared outgoing chart and gesture state, and the mismatch response with zero metric requests for the new source. The same suspension helper serves persisted `pageshow`, which was reviewed by inspection.

## 5. Implementation evidence and operator review

The feature is on `feature/source-aware-metric-history` at implementation base `0f984a532e9174a8e84ad4c4773ed932cfcdddd1`. Apply used uncommitted snapshots for operator review. The accepted manifest matches all 44 changed source, test and README paths, including files first introduced by this change.

The tested Windows web binary and the loopback preview have matching SHA-256 `64bd506609a6a8c5be513c589e10193bd0e56757510e1ecc4fd3a4cf7d0155ca`. The preview uses a fixed period with generated observations on either side of a source switch. The operator authorized OpenSpec closeout and one feature commit containing implementation, specification sync and the archive.

## 6. Artifact routing

Design, implementation plan, verification and retrospective are under `openspec/changes/archive/2026-12-07-isolate-metric-history-by-source/`. The archive retained all fourteen artifact files. Test logs, binaries, source manifests and generated preview files are outside the source change. The standalone `openspec-verify-change` skill was unavailable, so verification used the schema's numbered manual fallback.

## 7. Evidence boundaries

The Go coverage uses real Badger storage and collection and HTTP fixtures. Browser and preview checks use generated PostgreSQL source descriptors and readings. Deployment testing with a live PostgreSQL instance remains part of operator verification. Two preview layouts were inspected in Chromium.

The pre-fix Back regression captured the invalid navigation before a test cleanup timeout. An earlier source test timed out when browser suites ran concurrently and passed in isolation. The final source and focused Chromium runs completed with zero failures, cancellations or skips.

## Overall decision

- [x] PASS. Operator review accepted.
- [ ] PASS WITH WARNINGS.
- [ ] FAIL.
