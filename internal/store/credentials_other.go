//go:build !linux

package store

import (
	"os"

	"github.com/bazaruzero/yama/internal/config"
)

func credentialFile(string) bool              { return false }
func safeCredential(os.FileInfo, string) bool { return false }

// ResolvePassword preserves the legacy inline and environment paths outside Linux.
func (*Segments) ResolvePassword(p config.PostgresConfig) (string, error) {
	return p.Password, nil
}
