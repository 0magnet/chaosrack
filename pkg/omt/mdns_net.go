//go:build !js

package omt

import (
	"errors"
	"net"

	"golang.org/x/net/ipv4"
)

// mdnsGroup is the IPv4 mDNS group (RFC 6762 section 3).
var mdnsGroup = &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: mdnsPort}

// mdnsNet is the IPv4 mDNS group joined on every multicast interface.
type mdnsNet struct {
	conn *net.UDPConn
	pc   *ipv4.PacketConn
	ifs  []net.Interface
}

// mdnsListen joins the mDNS group on port 5353, beside any Avahi or
// Bonjour daemon there: the port is shared with SO_REUSEADDR, which
// net.ListenMulticastUDP sets.
func mdnsListen() (mdnsTransport, error) {
	conn, err := net.ListenMulticastUDP("udp4", nil, mdnsGroup)
	if err != nil {
		return nil, err
	}
	pc := ipv4.NewPacketConn(conn)
	m := &mdnsNet{conn: conn, pc: pc}
	ifs, _ := net.Interfaces() //nolint:errcheck // none found is the error below
	for _, ifi := range ifs {
		if ifi.Flags&net.FlagUp == 0 || ifi.Flags&net.FlagMulticast == 0 {
			continue
		}
		// The default interface is joined already and refuses a second
		// join; sending on an interface needs no join either way.
		_ = pc.JoinGroup(&ifi, mdnsGroup) //nolint:errcheck,gosec // the default interface refuses a second join
		m.ifs = append(m.ifs, ifi)
	}
	if len(m.ifs) == 0 {
		_ = conn.Close() //nolint:errcheck // the error said is the one above
		return nil, errors.New("omt: no multicast interface for mDNS")
	}
	_ = pc.SetMulticastTTL(255)       //nolint:errcheck // best effort, the defaults work on a LAN
	_ = pc.SetMulticastLoopback(true) //nolint:errcheck // best effort, the defaults work on a LAN
	return m, nil
}

func (m *mdnsNet) ReadFrom(b []byte) (int, net.Addr, error) { return m.conn.ReadFrom(b) }

func (m *mdnsNet) WriteTo(b []byte, to net.Addr) error {
	if to != nil {
		_, err := m.conn.WriteTo(b, to)
		return err
	}
	var last error
	sent := false
	for i := range m.ifs {
		if err := m.pc.SetMulticastInterface(&m.ifs[i]); err != nil {
			last = err
			continue
		}
		if _, err := m.pc.WriteTo(b, nil, mdnsGroup); err != nil {
			last = err
			continue
		}
		sent = true
	}
	if sent {
		return nil
	}
	return last
}

// Addresses are the IPv4 addresses of the joined interfaces, loopback last
// and only when there is no other. IPv6 link-local addresses are left out,
// as OMTAddress.AddAddress leaves them out (OMTAddress.cs:79).
func (m *mdnsNet) Addresses() []net.IP {
	var out, loop []net.IP
	for _, ifi := range m.ifs {
		addrs, _ := ifi.Addrs() //nolint:errcheck // an interface that fails has no addresses to give
		for _, a := range addrs {
			n, ok := a.(*net.IPNet)
			if !ok || n.IP.To4() == nil {
				continue
			}
			if n.IP.IsLoopback() {
				loop = append(loop, n.IP)
			} else {
				out = append(out, n.IP)
			}
		}
	}
	if len(out) == 0 {
		return loop
	}
	return out
}

func (m *mdnsNet) Close() error { return m.conn.Close() }
