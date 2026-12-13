# YAMA logo

![YAMA — Yet Another Monitoring Agent](png/yama-331x136.png)

[Download the SVG](yama.svg) for the dashboard, documentation and other uses. The mountain ridge and **YET ANOTHER MONITORING AGENT** share the same left and right edges. The SVG has a transparent background and includes all letter outlines, so it works without installed fonts.

## Coffee and copper

| Element | Color | Dashboard token |
| --- | --- | --- |
| Ridge and lettering | Coffee `#493B30` | `--text` |
| Sun | Copper `#C56D3A` | `--accent` |

## Transparent PNGs

| Dimensions in pixels | Suggested use |
| --- | --- |
| [117 × 48](png/yama-117x48.png) | Short chart windows |
| [166 × 68](png/yama-166x68.png) | Standard dashboard size |
| [331 × 136](png/yama-331x136.png) | Dashboard size at double pixel density |
| [190 × 78](png/yama-190x78.png) | Larger header |
| [380 × 156](png/yama-380x156.png) | Larger header at double pixel density |
| [1247 × 512](png/yama-1247x512.png) | Documents and slides |
| [2494 × 1024](png/yama-2494x1024.png) | Large displays and print |

## Browser tabs

![YAMA tab icon](favicon.svg)

The [tab icon](favicon.svg) uses a geometric Y and a copper sun on a
coffee-colored tile. The shape stays legible at 16 pixels without a
font dependency. The directory, dashboard and standalone chart all
reference the same icon.

## Dashboard use

Both `yama.svg` and `favicon.svg` are embedded in `yama-web`. The full
logo links to the agent directory. Its standard height matches two rows
of controls with an 8 px gap. When updating either SVG, bump its URL
version in both `internal/web/server/templates/agents.tmpl` and
`internal/web/server/templates/dashboard.tmpl`. For the tab icon, update
the version in `internal/web/server/assets.go` too. Then rebuild `yama-web`.
For the full logo, also keep the viewport tight and refresh the PNGs.
