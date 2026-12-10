//go:build !unix

package config

import "os"

const sqlOpenFlags = os.O_RDONLY

const sqlDirSuffix = ""
