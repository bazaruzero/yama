# Refresh control verification

Repository lint and tests passed, as did OpenSpec validation and the dashboard build. The original dashboard polled even with refresh=off. Chrome checks against the revised binary confirmed config-default polling, Off without requests, one manual cycle while paused, retained fixed endpoints, sliding five-minute ranges, local Kolkata timestamps, failure retention and recovery, custom 15m/2h, and URL replacement.

The operator requested a timestamp without an elapsed counter. The counter and its timer work were removed. Buttons use the shared theme tokens and the freshness label uses the same detail font size as the two field labels. The localhost service serves the rebuilt assets using its existing configuration.
