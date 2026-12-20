// Package logo provides the YAMA artwork used by the web dashboard.
package logo

import _ "embed"

// SVG is the YAMA chart and wordmark for the graphite header.
//
//go:embed yama.svg
var SVG string

// Favicon is the compact YAMA mark for browser tabs.
//
//go:embed favicon.svg
var Favicon string
