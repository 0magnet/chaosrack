package omt

import (
	"context"
	"errors"
	"net"
	"sync"
	"testing"
	"time"
)

// memHub is a multicast group in memory: a packet to the group reaches
// every member, the sender too, as multicast loopback does.
type memHub struct {
	mu      sync.Mutex
	members []*memConn
	port    int
}

type memPacket struct {
	b    []byte
	from net.Addr
}

type memConn struct {
	hub    *memHub
	addr   *net.UDPAddr
	in     chan memPacket
	closed chan struct{}
	once   sync.Once
}

func (h *memHub) join() *memConn {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.port++
	c := &memConn{hub: h, addr: &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: mdnsPort}, in: make(chan memPacket, 64), closed: make(chan struct{})}
	h.members = append(h.members, c)
	return c
}

func (c *memConn) ReadFrom(b []byte) (int, net.Addr, error) {
	select {
	case p := <-c.in:
		return copy(b, p.b), p.from, nil
	case <-c.closed:
		return 0, nil, net.ErrClosed
	}
}

func (c *memConn) WriteTo(b []byte, to net.Addr) error {
	c.hub.mu.Lock()
	defer c.hub.mu.Unlock()
	for _, m := range c.hub.members {
		if to == nil || m.addr.String() == to.String() {
			select {
			case m.in <- memPacket{append([]byte(nil), b...), c.addr}:
			default:
			}
		}
	}
	return nil
}

func (c *memConn) Addresses() []net.IP { return []net.IP{net.IPv4(127, 0, 0, 1)} }

func (c *memConn) Close() error {
	c.once.Do(func() { close(c.closed) })
	return nil
}

func TestDNSMessage(t *testing.T) {
	inst := dnsName{"HOST.LAN (Cam. 1)", "_omt", "_tcp", "local"}
	m := dnsMessage{flags: dnsFlagResponse, answers: []dnsRecord{
		{name: serviceName, typ: dnsTypePTR, class: dnsClassIN, ttl: 10, target: inst},
		{name: inst, typ: dnsTypeSRV, class: dnsClassIN | dnsCacheFlush, ttl: 10, target: dnsName{"h", "local"}, port: 6400},
		{name: dnsName{"h", "local"}, typ: dnsTypeA, class: dnsClassIN, ttl: 10, ip: net.IPv4(10, 1, 2, 3)},
	}}
	got, err := dnsUnpack(m.pack())
	if err != nil {
		t.Fatal(err)
	}
	if len(got.answers) != 3 || !got.answers[0].target.equal(inst) || got.answers[1].port != 6400 || !got.answers[2].ip.Equal(net.IPv4(10, 1, 2, 3)) {
		t.Fatalf("got %+v", got.answers)
	}
	// A compressed name: the PTR's target points back into the question.
	q := []byte{0, 0, 0x84, 0, 0, 1, 0, 1, 0, 0, 0, 0}
	q = dnsAppendName(q, serviceName)
	q = append(q, 0, 12, 0, 1)
	q = append(q, 0xC0, 12, 0, 12, 0, 1, 0, 0, 0, 10, 0, 6, 3, 'a', ' ', 'b', 0xC0, 12)
	got, err = dnsUnpack(q)
	if err != nil {
		t.Fatal(err)
	}
	if want := append(dnsName{"a b"}, serviceName...); !got.answers[0].target.equal(want) || !got.answers[0].name.equal(serviceName) {
		t.Errorf("compressed: %v %v", got.answers[0].name, got.answers[0].target)
	}
	if _, err := dnsUnpack(q[:len(q)-3]); err == nil {
		t.Error("a truncated message unpacked")
	}
}

func TestMDNS(t *testing.T) {
	hub := &memHub{}
	b := browseOn(hub.join())
	defer b.Close()
	ad := advertiseOn(hub.join(), "HOST (Rack.1)", 6401)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	s, err := b.Find(ctx, "host (rack.1)")
	if err != nil {
		t.Fatal(err)
	}
	if s.Port != 6401 || len(s.Addresses) != 1 || s.URL() != "omt://127.0.0.1:6401" {
		t.Errorf("source %+v", s)
	}
	// A browser started later asks, and the responder answers.
	late := browseOn(hub.join())
	defer late.Close()
	if _, err := late.Find(ctx, "HOST (Rack.1)"); err != nil {
		t.Fatal(err)
	}
	ad.Close()
	eventually(t, "the goodbye", func() bool { return len(b.Sources()) == 0 })
	short, cancelShort := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancelShort()
	if _, err := b.Find(short, "HOST (Rack.1)"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("found after goodbye: %v", err)
	}
}

func TestDiscoveryServer(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := DiscoveryServe(l)
	defer srv.Close() //nolint:errcheck // test
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	a, err := DiscoveryConnect(ctx, l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	a.Register("HOST (One)", 6400)
	b, err := DiscoveryConnect(ctx, l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close() //nolint:errcheck // test
	eventually(t, "the source at the second client", func() bool {
		s := b.Sources()
		return len(s) == 1 && s[0].Name == "HOST (One)" && s[0].Port == 6400 && len(s[0].Addresses) == 1 && s[0].Addresses[0].Equal(net.IPv4(127, 0, 0, 1))
	})
	b.Register("HOST (Two)", 6401)
	eventually(t, "both sources at the first client", func() bool { return len(a.Sources()) == 2 })
	_ = a.Close() //nolint:errcheck // test
	eventually(t, "the first client's source removed", func() bool {
		s := b.Sources()
		return len(s) == 1 && s[0].Name == "HOST (Two)"
	})
	if x := addressMarshal(Source{Name: "H (n)", Port: 1, Addresses: []net.IP{net.IPv4(1, 2, 3, 4)}}, true); x != "<OMTAddress><Name>H (n)</Name><Port>1</Port><Removed>True</Removed><Addresses><IPAddress>::ffff:1.2.3.4</IPAddress></Addresses></OMTAddress>" {
		t.Errorf("address XML %s", x)
	}
}

// Nothing the advertisement had in hand when it closed goes out after its
// goodbye: an answer or announcement then would put the source back.
func TestMDNSNothingAfterGoodbye(t *testing.T) {
	hub := &memHub{}
	ear := hub.join()
	ad := advertiseOn(hub.join(), "HOST (Late)", 6402)
	ad.Close()
	ad.announce(mdnsTTLShared)
	var last dnsMessage
	for {
		select {
		case p := <-ear.in:
			m, err := dnsUnpack(p.b)
			if err == nil && m.flags&0x8000 != 0 {
				last = *m
			}
			continue
		default:
		}
		break
	}
	if len(last.answers) == 0 || last.answers[0].ttl != 0 {
		t.Errorf("the last packet out was not the goodbye: %+v", last.answers)
	}
}
