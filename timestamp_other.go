//go:build !linux && !darwin

package ping

import (
	"syscall"
	"time"
)

// Kernel receive timestamps are only implemented for Linux and Darwin.
// Elsewhere, packets are timestamped after reading them.
const timestampSpace = 0

func enableTimestamps(syscall.Conn) error {
	return nil
}

func parseTimestamp([]byte) (time.Time, bool) {
	return time.Time{}, false
}
