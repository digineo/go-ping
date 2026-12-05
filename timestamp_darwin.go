package ping

import (
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// Darwin reports receive timestamps with microsecond resolution.
const (
	timestampOption = unix.SO_TIMESTAMP
	timestampType   = unix.SCM_TIMESTAMP
	timestampSize   = int(unsafe.Sizeof(unix.Timeval{}))
)

// decodeTimestamp decodes a SCM_TIMESTAMP control message. The caller
// ensures that data holds at least timestampSize bytes.
func decodeTimestamp(data []byte) time.Time {
	tv := (*unix.Timeval)(unsafe.Pointer(&data[0]))
	return time.Unix(tv.Unix())
}
