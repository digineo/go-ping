package ping

import (
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// Linux reports receive timestamps with nanosecond resolution.
const (
	timestampOption = unix.SO_TIMESTAMPNS
	timestampType   = unix.SCM_TIMESTAMPNS
	timestampSize   = int(unsafe.Sizeof(unix.Timespec{}))
)

// decodeTimestamp decodes a SCM_TIMESTAMPNS control message. The caller
// ensures that data holds at least timestampSize bytes.
func decodeTimestamp(data []byte) time.Time {
	ts := (*unix.Timespec)(unsafe.Pointer(&data[0]))
	return time.Unix(ts.Unix())
}
