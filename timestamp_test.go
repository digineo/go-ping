package ping

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestKernelTime(t *testing.T) {
	now := time.Now()

	t.Run("packet waited", func(t *testing.T) {
		got := kernelTime(now, now.Round(0).Add(-70*time.Microsecond))
		require.Equal(t, -70*time.Microsecond, got.Sub(now))
		require.Contains(t, got.String(), "m=", "monotonic clock reading lost")
	})

	t.Run("clock set back", func(t *testing.T) {
		got := kernelTime(now, now.Round(0).Add(time.Second))
		require.Equal(t, now, got) // including the monotonic clock reading
	})
}

func TestStripIPv4Header(t *testing.T) {
	icmp := []byte{0, 0, 0xf7, 0xff, 0, 0, 0, 0} // echo reply

	t.Run("with header", func(t *testing.T) {
		header := make([]byte, 24)
		header[0] = 0x46 // version 4, 24 bytes header length
		b := append(header, icmp...)
		n := stripIPv4Header(b)
		require.Equal(t, icmp, b[:n])
	})

	t.Run("without header", func(t *testing.T) {
		b := append([]byte(nil), icmp...)
		n := stripIPv4Header(b)
		require.Equal(t, icmp, b[:n])
	})

	t.Run("header length exceeds packet", func(t *testing.T) {
		b := make([]byte, 20)
		b[0] = 0x4f // 60 bytes header length
		require.Equal(t, 20, stripIPv4Header(b))
	})
}
