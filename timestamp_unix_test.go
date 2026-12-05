//go:build linux || darwin

package ping

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Plain UDP sockets support the same timestamp option as ICMP sockets,
// but need no privileges.
func TestReadPacketKernelTimestamp(t *testing.T) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	require.NoError(t, enableTimestamps(conn))

	before := time.Now()
	_, err = conn.WriteTo([]byte("ping"), conn.LocalAddr())
	require.NoError(t, err)

	// let the packet wait in the socket's receive queue
	time.Sleep(10 * time.Millisecond)

	rb := make([]byte, 1500)
	oob := make([]byte, timestampSpace)
	n, ip, tRecv, err := readPacket(ProtocolICMP, conn, rb, oob)
	after := time.Now()
	require.NoError(t, err)
	require.Equal(t, "ping", string(rb[:n]))
	require.True(t, ip.Equal(net.IPv4(127, 0, 0, 1)))

	// the receive time is the arrival in the kernel, not the read
	require.Less(t, tRecv.Sub(before), 10*time.Millisecond)
	require.GreaterOrEqual(t, after.Sub(tRecv), 10*time.Millisecond)
	require.Contains(t, tRecv.String(), "m=", "monotonic clock reading lost")
}

func TestParseTimestamp_NoControlMessage(t *testing.T) {
	_, ok := parseTimestamp(nil)
	require.False(t, ok)

	_, ok = parseTimestamp([]byte{1, 2, 3})
	require.False(t, ok)
}
