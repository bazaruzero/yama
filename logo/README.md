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

## Dashboard use

Only `yama.svg` is embedded in `yama-web`. The standard height matches two rows of controls with an 8 px gap. When replacing the artwork, keep the viewport tight, refresh the PNGs, bump the logo URL version in `internal/web/server/templates/dashboard.tmpl` and rebuild `yama-web`.
