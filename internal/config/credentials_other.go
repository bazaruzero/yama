//go:build !linux

package config

import "errors"

// PasswordImport is unavailable outside Linux.
type PasswordImport struct{}

var errImportUnsupported = errors.New("password import requires Linux")

// PreparePasswordImport rejects imports outside Linux.
func (cfg *AgentConfig) PreparePasswordImport() (*PasswordImport, error) {
	return nil, errImportUnsupported
}

// Commit rejects imports outside Linux.
func (*PasswordImport) Commit() error { return errImportUnsupported }

// Close is a no-op outside Linux.
func (*PasswordImport) Close() {}
