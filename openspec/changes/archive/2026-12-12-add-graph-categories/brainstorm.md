# Dashboard categories

A large dashboard currently asks for every selected series before the HTML arrives. Hiding those panels after rendering would still read every history. The operator wants a list of investigation areas with the ability to open several independently or all at once. This separates the cost of reading history from background collection.

We compared three interactive designs using the sandbox graphs. The operator selected A, individual rounded panels with a left chevron and a highlighted open row. Compact rules with plus and minus controls saved space. A continuous accordion with folder icons added more contrast. A matches the existing source header and leaves chart widths intact. Category headings have no graph count.

For reopening, fetching again offers a current snapshot at the cost of repeated requests. Showing cached content while revalidating still incurs those requests. The operator chose B for data reuse. Show the previous result immediately until Refresh or the next poll. A new range or source needs matching results. The timestamp must reflect the actual last success.

Default comes first when needed. All other groups follow first occurrence and graphs keep their relative file order. The single bulk control reflects manual expansion as well. Reload closes everything. The selected standalone graph still opens directly.

The implementation will keep the current source check and lightweight panel headers at entry and reuse the existing fragment route on demand. This avoids an extra category endpoint and preserves graph controls and source verification. The operator requested direct work on main and a review pause after Apply before archive and one commit.
