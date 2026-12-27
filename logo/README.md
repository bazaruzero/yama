# YAMA artwork

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="yama-github-on-dark.svg">
    <img src="yama-github-on-light.svg" width="256" alt="YAMA — Yet Another Monitoring Agent">
  </picture>
</p>

The A5 mark uses two bands of a monitoring chart. The lower band is
copper (`#C56D3A`). The upper band and wordmark are white on graphite
or graphite (`#2B2725`) on white. All lettering is drawn as paths, so
the images work without installed fonts.

## Dashboard and browser tabs

| Use | SVG | PNG |
| --- | --- | --- |
| Graphite header | [YAMA](yama.svg) | [808 × 208](png/yama-on-graphite.png) |
| White background | [YAMA](yama-on-white.svg) | [808 × 208](png/yama-on-white.png) |
| Browser tab | [Chart](favicon.svg) | [16](png/favicon-16.png) · [32](png/favicon-32.png) · [48](png/favicon-48.png) · [64](png/favicon-64.png) · [128](png/favicon-128.png) px |

The browser tab shows the chart alone on a graphite tile. An
[ICO file](favicon.ico) is also available for other applications.

## GitHub

The [repository heading](../README.md) shows **Yet Another Monitoring
Agent** below the wordmark. Each version has a transparent background.
Choose the version for the background it will appear on.

| Background | SVG | PNG widths in pixels |
| --- | --- | --- |
| Light | [Logo](yama-github-on-light.svg) | [256](png/yama-github-on-light-256.png) · [512](png/yama-github-on-light-512.png) · [1024](png/yama-github-on-light-1024.png) · [2048](png/yama-github-on-light-2048.png) |
| Dark | [Logo](yama-github-on-dark.svg) | [256](png/yama-github-on-dark-256.png) · [512](png/yama-github-on-dark-512.png) · [1024](png/yama-github-on-dark-1024.png) · [2048](png/yama-github-on-dark-2048.png) |

- Social preview — [SVG](yama-social-preview.svg) or [1280 × 640 PNG](png/yama-social-preview.png)
- Square logo — [SVG](yama-square.svg) or [1024 × 1024 PNG](png/yama-square.png)

## Updating the dashboard

`yama-web` embeds only `yama.svg` and `favicon.svg`. When either changes,
refresh its PNG exports and bump the corresponding URL version under
`internal/web/server/templates/`. The header uses `load-button.tmpl`.
The tab icon uses `agents.tmpl` and `dashboard.tmpl`. Keep the icon
cache version in `internal/web/server/assets.go` in sync and rebuild
`yama-web`.
