# Feedback for manual dashboard requests

Starting commit `125b75ea5421d3ac33a96104ae792ef96271826e` on main.

A DBA checking agent availability or a slow historical period needs to
see which action is still running. Agents currently shows arrows even
at rest and spins on periodic checks. The metrics controls keep their
labels throughout a load.

## Decisions with the maintainer

- Show only Refresh at rest on Agents, the dashboard and the standalone
  chart. On manual refresh, replace it with the existing spinning arrows
  centered in the button. Restore the label when the work ends.
- Use the same behavior for Apply next to Start and End in Custom period.
  The other Apply changes the automatic interval without loading metrics.
- Keep each button's current dimensions and appearance. Keep background
  activity quiet, including the first directory check and scheduled polls.

## Approaches

Always spinning during a check would draw attention every five seconds
on a default dashboard. The maintainer chose manual feedback only.
Showing the icon beside the label uses extra space and was rejected.
Keeping the label in the layout under a centered icon preserves the
footprint and accessible name.

Follow the requests associated with the action. A fixed timer could
finish before a slow panel or linger after a fast response. Show no
activity for a rejected period or one with no eligible panels. Keep
existing request and error behavior and respect reduced motion.

Proceed through implementation and testing, then wait for maintainer
review before verification, archival and one approved commit.
