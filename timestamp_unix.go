//go:build linux || darwin

package ping

import (
	"os"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// timestampSpace is the size of the control message buffer for the
// kernel's receive timestamp.
var timestampSpace = unix.CmsgSpace(timestampSize)

// enableTimestamps makes the kernel attach the receive time to every
// packet read from conn.
func enableTimestamps(conn syscall.Conn) error {
	raw, err := conn.SyscallConn()
	if err != nil {
		return err
	}

	var sockErr error
	err = raw.Control(func(fd uintptr) {
		sockErr = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, timestampOption, 1)
	})
	if err != nil {
		return err
	}
	return os.NewSyscallError("setsockopt", sockErr)
}

// parseTimestamp returns the kernel's receive timestamp from the control
// messages in oob.
func parseTimestamp(oob []byte) (time.Time, bool) {
	if len(oob) == 0 {
		return time.Time{}, false
	}
	msgs, err := unix.ParseSocketControlMessage(oob)
	if err != nil {
		return time.Time{}, false
	}
	for _, msg := range msgs {
		if msg.Header.Level == unix.SOL_SOCKET && msg.Header.Type == timestampType && len(msg.Data) >= timestampSize {
			return decodeTimestamp(msg.Data), true
		}
	}
	return time.Time{}, false
}
