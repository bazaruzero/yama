//go:build unix

package config

import (
	"os"
	"syscall"
)

// A FIFO substituted after Lstat must not block startup.
const sqlOpenFlags = os.O_RDONLY | syscall.O_NONBLOCK

// Require a directory during open even if the path changed after Stat.
const sqlDirSuffix = "/."
