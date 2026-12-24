# Explicit availability for PostgreSQL measurements

## Decision

Let a DBA distinguish actual zero, successful empty data, absent members
and positively known causes of unavailability. Use explicit opt-in group
metadata for optional inputs. Keep labels and explanations to a closed
set of safe reasons. The group contract remains strict for required data.

## Alternatives

Treating missing values as zero invents activity. Inferring a reason from
a gap confuses missed polls with disabled features. Re-running SQL from a
dashboard adds load and can disagree with what the collector observed.
Use the collection result and the existing version and role decisions.
Label any live status as current, separate from the historical selection.

## Boundaries and acceptance

Test checksums disabled and enabled with zero failures, a size query
missing an inaccessible database, strict corruption or unexpected NULL
in another output, a version gap, role changes, permission errors, poll
failure and recovery. Preserve atomic publication, cancellation, source
isolation, schedules and safe diagnostics in both programs. Unknown stays
unknown. Never interpolate a fabricated observation.

Start from `18691532fb67c48f56adb36088060c44b4b65e30` in the existing main checkout. The
maintainer authorized this change to continue through verification, archive
and one local commit without a separate approval pause. Keep the working
PostgreSQL template separate from tracked files.
