package ping

import (
	"net"
	"time"
)

// readPacket reads one ICMP message into rb and returns its length, source
// address and receive time. Where supported, the receive time is the
// kernel's timestamp, which excludes the delay until the receiving
// goroutine gets scheduled.
func readPacket(proto int, conn net.PacketConn, rb, oob []byte) (n int, ip net.IP, tRecv time.Time, err error) {
	var oobn int

	switch c := conn.(type) {
	case *net.IPConn:
		if timestampSpace == 0 {
			return readFrom(conn, rb)
		}
		var addr *net.IPAddr
		n, oobn, _, addr, err = c.ReadMsgIP(rb, oob)
		if addr != nil {
			ip = addr.IP
		}
		if err == nil && proto == ProtocolICMP {
			// unlike ReadFrom, ReadMsgIP keeps the IPv4 header
			n = stripIPv4Header(rb[:n])
		}

	case *net.UDPConn:
		if timestampSpace == 0 {
			return readFrom(conn, rb)
		}
		var addr *net.UDPAddr
		n, oobn, _, addr, err = c.ReadMsgUDP(rb, oob)
		if addr != nil {
			ip = addr.IP
		}

	default:
		return readFrom(conn, rb)
	}

	now := time.Now()
	if ts, ok := parseTimestamp(oob[:oobn]); ok {
		return n, ip, kernelTime(now, ts), err
	}
	return n, ip, now, err
}

// readFrom reads a packet without kernel timestamp.
func readFrom(conn net.PacketConn, rb []byte) (n int, ip net.IP, tRecv time.Time, err error) {
	n, source, err := conn.ReadFrom(rb)
	switch addr := source.(type) {
	case *net.IPAddr:
		ip = addr.IP
	case *net.UDPAddr:
		ip = addr.IP
	}
	return n, ip, time.Now(), err
}

// kernelTime converts the kernel's receive timestamp ts into a time with
// the monotonic clock reading of now. Kernel timestamps use the wall
// clock, so subtracting the request's start time from them would include
// any clock adjustment in between. Instead, we subtract the time the
// packet waited in the kernel from now.
func kernelTime(now, ts time.Time) time.Time {
	if wait := now.Round(0).Sub(ts); wait > 0 {
		return now.Add(-wait)
	}
	// the wall clock was set back after the packet arrived
	return now
}

// stripIPv4Header removes the IPv4 header from the packet b, if present,
// and returns the remaining length. It follows net.IPConn.ReadFrom, which
// does the same. Darwin already strips the header (IP_STRIPHDR).
func stripIPv4Header(b []byte) int {
	if len(b) < 20 || b[0]>>4 != 4 {
		return len(b)
	}
	l := int(b[0]&0x0f) << 2
	if l < 20 || l > len(b) {
		return len(b)
	}
	return copy(b, b[l:])
}
