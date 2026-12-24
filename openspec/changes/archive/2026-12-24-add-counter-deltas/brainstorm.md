# Observed event counts

An operator investigating deadlocks needs to see how many occurred between
two observations. A jump from 7 to 8 over five seconds means one deadlock.
Dividing by time, averaging a dense bucket or multiplying a displayed rate
by the configured interval can all change that count.

Use an explicit delta flag beside the current rate flag. Derive a count
at the end of each valid observation pair. Keep a measured zero and
exclude the first reading, decreases and any known reset. A missed poll
lengthens the interval. Preserve each dynamic key and drop its baseline
when a successful snapshot no longer contains it.

The chart should show the observed bounds when inspected. Dense views
sum counts and identify incomplete coverage instead of inventing work for
gaps. Local selections must drop incoming pairs and agree with fresh reads.
Reusing the existing grouped counter and source checks needs no extra
database poll. Begin with the existing aggregate deadlocks counter.
Reliable partial resets across databases need per-database counters and
membership evidence in the next change.

Start from `478dbe7fb568161bd22312feff68da700a013b27` in the existing main checkout. The
maintainer authorized this change to continue through verification, archive
and one local commit without a separate approval pause. Keep the working
PostgreSQL template separate from tracked files.
