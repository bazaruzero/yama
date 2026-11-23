# Chart zoom verification

The baseline ignored an actual mouse drag. Chrome against the completed binary verified reverse drag from 10:20 to 10:35, precise URL-to-agent bounds, 900 second-resolution readings, re-fitted extrema and a sibling panel left untouched. Tiny and out-of-plot gestures did not alter the URL. Fixed bounds survived five-second polls, while a drag prevented its chart swapping and allowed the sibling to update.

Nested zoom, reload, Reset to an explicit prior hour, Back and Forward passed. A full-day chart with 1,000 rendered samples drilled through an intermediate range to five minutes with all 300 readings. Localized India ticks and hover inspection remained correct. The Reset control uses the themed thirty-pixel height and eight-pixel radius. At 390 pixels it fits alongside the range control without page overflow.

Repository lint, tests, standalone build and all OpenSpec items passed. The zoom HTTP tests also passed under the race detector. The local dashboard serves the rebuilt gesture script and stylesheet. User verification precedes archive.
