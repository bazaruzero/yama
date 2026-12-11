# Dense column grid checks

The operator requested a test-only correction after reviewing the diagnosis and intent. At device scale 1, the existing assertion samples a weak antialiased row of a visible line. Moving the plot up by a quarter CSS pixel selects the stronger row and leaves the total paint across the two rows identical.

The open-space check samples the bottom of the painted band and a pixel below it. It passed with the grid hidden. Comparing screenshots at the same coordinates, with the selected grid lines shown and temporarily hidden, isolates the grid's paint. Sampling the stroke footprint and choosing an exposed line above the columns covers both findings.

The operator selected the short OpenSpec cycle with `skip_specs: true`, direct work in `main`, and one final commit after verification and archival.
