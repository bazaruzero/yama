# Series label discussion

The operator wants to scan the series names in the legend and sample tooltip without reading the same prefix in each entry. In the sandbox, Transactions uses `tx.total`, `tx.commits` and `tx.rollbacks`. Wait Event Types uses `wet.CPU`, `wet.IO` and other columns from the same query. The operator approved the before-and-after examples showing `total`, `commits`, `rollbacks` and `CPU`, `IO`, `Lock`.

The existing named column layout recognizes a group by comparing the part before the last dot in every configured name. Apply that same grouping to labels on both line and column charts. Require at least two configured series with a common nonempty parent and a nonempty suffix in every name. Use that configured set throughout filtering and redraws. Preserve the case and contents of the suffix.

The selected approach keeps one automatic rule for all panels. A per-series YAML label would support editorial names at the cost of a new setting for every override. Taking the last component of every dotted name would yield ambiguous labels for mixed lists such as `tx.total` and `io.total`. The common-parent rule keeps mixed lists and single configured series identifiable by their full names. Dynamic family categories use their original keys as labels.

Use shortened labels in legends, reading tooltips, and their accessible names. Use full series names for agent reads, persisted selection and links. The operator will inspect the implementation after Apply. Archive and the single commit follow their approval.
