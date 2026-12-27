//go:build !js

package server

import "embed"

// The tracked bootstrap lets a plain go test or go build work before
// make report. Only a complete bundle can produce an attachment.
//
//go:embed reader
var reportFiles embed.FS
