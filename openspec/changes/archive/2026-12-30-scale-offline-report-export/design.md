## Context

[The investigation](brainstorm.md) reproduced independent input and
whole-report failures. The maintainer chose a lossless, single-file
reader and approved private temporary staging and configurable guardrails.
Both binaries use Go 1.27.1. Keep the embedded assets, standard library,
current build targets and existing dependencies.

## Goals / Non-Goals

Offer any retained interval in one offline HTML, including paired runs.
Bound acquisition and decoding by manageable pieces while preserving the
live chart semantics. Avoid changes to SQL, retention, agent API, live
budgets, logging policy, saved reports and browser navigation.

## Decisions

### Traverse bounded windows

Use export-specific traversal over the existing verified client. Follow
typed and table pages beyond the interactive budgets. Keep an opening
state, a closing state and continuity checks across pages. On a verified
size refusal, retry disjoint smaller ranges. For inclusive series use
[start, middle] followed by [middle + 1 ns, end]. For paged history use
(start, middle] and (middle, end], preserve ties and verify the shared
cutoff. Discard failed attempts. Bound each HTTP call and check cancellation
before each piece. Scope one diagnostic per logical read and keep expected
splits out of outages. Keep ordinary optional absence distinct from size
and identity failures.

Split before an input can grow to the size of the report. Preserve
counter pairs, resets, unmatched ratios and gaps across cuts. Compute
lookback evidence with its lead-in and export only in-range results.
For sums carry baselines into the next block. For rankings use a global
eligible identity set and remove permanently excluded inputs before
publication. Do not use the live renderer limits as export quotas.

### Assemble a portable file

Store a versioned manifest with bounds, panel declarations, preferences,
colors and block references. Independently gzip compact lossless data
blocks, encode safely for HTML and share equal blocks. Never share
calculation state across periods. A small report stays in memory.
Larger data spills to private OS temporary storage with exclusive creation,
immediate unlink or delete-on-close. Close on every exit. Track the
exact finished size including base64 and the embedded reader. Validate
before sending headers, then copy the prepared parts with a bounded
buffer and renew the idle write deadline. A failed delivery must not
produce a successful dashboard download. Include the decoded byte count
in `Yama-Report-Bytes` so a proxy can change the HTTP transfer encoding.
Check both the decoded size and the end of the document before download.

The review identified a temporary storage risk when a chart needs
provisional inputs before eligibility is known. Bound this second spool
to `export.max_size` independently of the final file budget and report
its overflow separately. Each spool starts in memory and spills after
8 MiB. At most one provisional chart is staged per active export.

### Replay on demand

Open the manifest and embedded WebAssembly first. Fetch compressed blocks
from local inert elements as needed. Constrain decompression, validate
references and sequence and reject corruption. Check the index metadata
on open and verify the digest of each compressed block on use. Iterate the selection
through the chart accumulators, carrying boundaries and statistics and
replaying blocks for ranking and comparison scales. Keep local table
cutoff and 25-record history access indexed. Do not retain the entire
expanded period. Preserve existing CSP, offline-only behavior, saved
state and all navigation. Supersede stale work on a newer selection.

### Bound the operation

After existing system settings validate the optional strict `export`
mapping, then its size and time. Fail startup naming the configuration
file and field on invalid syntax, types, bounds or overflow. Default
`max_size` to 1GB of final HTML and `timeout` to 30m of preparation.
Use the same settings across all agents. Hold one of two shared slots
until delivery ends. Bound the request to 64 KiB with its 10 s read
deadline. Keep the existing 10 s shutdown grace period and cancel long
exports during shutdown. Surface safe, specific failures in the editor
before offering a file. Leave both logging contracts unchanged.

## Risks / Trade-offs

- Large browser documents still cost memory. Keep compressed blocks
  separate, release expanded data and document practical capacity.
- Temporary data is sensitive. Use a private filesystem, bound writes,
  clean up and test error exits. Do not log temporary paths or readings.
- Retries can change incident counts or duplicate a boundary. Test splits,
  cancellation and partial failures with pinned source and OS identities.
- Increasing only the limits would preserve the full-document memory
  spike. Saving display summaries alone would lose original detail.

## Migration Plan

Rebuild with `make build`. Deploy the dashboard with a writable temporary
directory and check a real offline download. Existing YAML and agents
remain usable. Check proxy deadlines for longer captures. To roll back,
remove any new export settings and restore the previous binary. Previously
saved files have their own loaders.

## Open Questions

None.
