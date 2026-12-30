//go:build !windows

package server

import "os"

func privateReportFile() (*os.File, error) {
	f, err := os.CreateTemp("", "yama-report-*")
	if err != nil {
		return nil, err
	}
	// Unlink before writing any evidence, including on eventual process exit.
	if err := os.Remove(f.Name()); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
