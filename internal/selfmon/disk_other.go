//go:build !linux

package selfmon

import (
	"context"
	"errors"
)

// DiskUsage requires Linux file allocation metadata.
func DiskUsage(context.Context, string) (map[string]float64, error) {
	return nil, errors.ErrUnsupported
}

// AllocatedBytes never substitutes file lengths for unavailable allocation data.
func AllocatedBytes(context.Context, string) (int64, error) {
	return 0, errors.ErrUnsupported
}
