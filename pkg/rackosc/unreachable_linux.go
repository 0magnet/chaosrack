package rackosc

import (
	"encoding/binary"
	"errors"
	"net"
	"syscall"

	"golang.org/x/sys/unix"
)

// unreachableAsk has the kernel keep the ICMP errors of what conn sends,
// with the address each was sent to (ip(7), IP_RECVERR).
func unreachableAsk(conn *net.UDPConn) {
	rc, err := conn.SyscallConn()
	if err != nil {
		return
	}
	_ = rc.Control(func(fd uintptr) { //nolint:errcheck // without it a follower only stays
		_ = unix.SetsockoptInt(int(fd), unix.IPPROTO_IP, unix.IP_RECVERR, 1)     //nolint:errcheck,gosec // as above
		_ = unix.SetsockoptInt(int(fd), unix.IPPROTO_IPV6, unix.IPV6_RECVERR, 1) //nolint:errcheck,gosec // refused on an IPv4 socket
	})
}

// unreachable are the addresses that nothing listened at when conn last
// sent to them.
func unreachable(conn *net.UDPConn) []*net.UDPAddr {
	rc, err := conn.SyscallConn()
	if err != nil {
		return nil
	}
	var out []*net.UDPAddr
	_ = rc.Control(func(fd uintptr) { //nolint:errcheck // closed: nothing to say
		oob := make([]byte, 512)
		for range 64 {
			_, n, _, to, err := unix.Recvmsg(int(fd), nil, oob, unix.MSG_ERRQUEUE|unix.MSG_DONTWAIT) //nolint:gosec // a descriptor
			if err != nil {
				return
			}
			if !refused(oob[:n]) {
				continue
			}
			switch a := to.(type) {
			case *unix.SockaddrInet4:
				out = append(out, &net.UDPAddr{IP: net.IP(a.Addr[:]), Port: a.Port})
			case *unix.SockaddrInet6:
				out = append(out, &net.UDPAddr{IP: net.IP(a.Addr[:]), Port: a.Port})
			}
		}
	})
	return out
}

// refused reports whether an error queue's message, a sock_extended_err,
// is of a port nothing listens on rather than of a network that is down.
func refused(oob []byte) bool {
	ms, err := unix.ParseSocketControlMessage(oob)
	if err != nil {
		return false
	}
	for _, m := range ms {
		if len(m.Data) >= 4 && syscall.Errno(binary.NativeEndian.Uint32(m.Data)) == unix.ECONNREFUSED {
			return true
		}
	}
	return false
}

// unreachableError reports whether err is an ICMP error about something
// sent before, one of those Linux makes of them (net/ipv4/icmp.c).
func unreachableError(err error) bool {
	for _, e := range []syscall.Errno{unix.ECONNREFUSED, unix.EHOSTUNREACH, unix.ENETUNREACH, unix.EHOSTDOWN, unix.ENONET, unix.ENOPROTOOPT, unix.EOPNOTSUPP, unix.EMSGSIZE, unix.EACCES, unix.EPROTO} {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}
