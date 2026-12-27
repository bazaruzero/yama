//go:build !linux && !windows

package logging

import "os"

func publishMarker(tmp, marker string) error {
	return os.Link(tmp, marker)
}
