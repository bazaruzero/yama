# Deployment header alignment

The deployment panel introduced in `91f0756` divides its width 60/40. The chart cards use equal columns. On the operator's 1826 × 671 screenshot, the divider appears about 180 pixels to the right of the center of the chart gap.

The operator approved the mockup with a single panel and an even split. The divider meets the center of the gap between the cards, and the **Web UI** and **Agent** rows move with it. The tinted source section, database icon, prominent source address and service rows retain their styling. The standalone chart uses the same even split. The narrow layout keeps all three fields stacked in source-first order.

The chart cards keep their present size and position. The operator directed Apply to run in the existing `main` checkout and reserved archive and the single commit for after review.
