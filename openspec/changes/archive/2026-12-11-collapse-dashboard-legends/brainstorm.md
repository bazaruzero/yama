# Reading dense legends

The operator's Wait Events example has seven categories across four rows. Only four have a current reading. A dashboard with several such panels makes it hard to compare plots at a glance.

## What should start closed?

The operator wants every dashboard legend collapsed, including a single named metric. Counting rows or categories would make the default depend on screen width and on which users or events appeared during the latest refresh. An individual chart opened in a tab should always show the full legend and have no collapse control.

## Which layout?

We tried four interactive mockups using the same seven categories. A retained the wrapping chips. B used a thin divider around a label, count and chevron, with two columns of entries. C grouped colors and a count into a bar above a table. The operator first removed the label and count from B, then chose C's table below the resulting divider. That combination is the approved D.

A single down or up chevron leaves the plot visually dominant. The full divider is a click target. Without a count there is no filter summary when collapsed, so filtering must remain apparent in the open rows and recovery actions must stay accessible. The table uses more height for many series but makes corresponding values easy to compare.

## What stays stable?

A five-second poll must not close a legend while the operator reads it. Keep disclosure local to the loaded page and independent of series selection, which is already shared through URLs. Keep the established statistics, precision and units. A missing value gets a dash and a measured zero remains visible. No graph configuration or new runtime dependency is needed.
