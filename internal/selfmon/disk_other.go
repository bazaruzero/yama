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
