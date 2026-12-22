# History read allocations and resident memory

## Why the three agents grew together

Three codecs showed the same increase in anonymous RSS during frequent chart refreshes.
Live heap stayed near 85 MiB. An isolated ten-panel replay traced most transient allocation
to growing the page of copied Badger values. Reserving space for self samples reduced
allocation from about 4.44 to 1.65 MiB per refresh in that experiment. This does not
predict an equal change in peak RSS.

## Decisions with the maintainer

- A self-monitoring-only change would target the observed workload. The maintainer
  chose B, covering the common history reader including scalar, text, dynamic, OS
  and self history.
- A shared pool could retain storage across requests and would need an ownership
  and eviction policy. The agreed B1 approach sizes a private buffer from observed
  record width and the page bounds. Reuse it while paging one stream.
- The proposed configuration was intended as a process memory guarantee. An initial
  capacity cannot provide one. Keep the calculation automatic and omit the setting.
  Keep short reads inexpensive and keep large values valid.
- Compare old and new agents with the three codecs under equivalent load in isolated
  directories. Report allocation, CPU, GC, latency and RSS separately. Investigate
  a soft Go memory budget as an external experiment only. Leave the running agents alone.
