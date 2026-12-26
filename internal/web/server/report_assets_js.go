package server

import "embed"

// The browser only replays data. Never embed the module into itself.
var reportFiles embed.FS
