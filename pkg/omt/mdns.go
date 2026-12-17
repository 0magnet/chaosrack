package omt

import (
	"context"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DNS-SD of _omt._tcp over mDNS, in place of the Avahi, Bonjour or Windows
// DNS-SD that libomtnet calls (linux/OMTDiscoveryAvahi.cs). A source is
// the service instance named by its full name, with an empty TXT record,
// as avahi_entry_group_add_service is called there with no TXT
// (OMTDiscoveryAvahi.cs:205).

// The names and lifetimes (RFC 6762 section 10, RFC 6763 section 9).
var (
	serviceName      = dnsName{"_omt", "_tcp", "local"}
	serviceTypesName = dnsName{"_services", "_dns-sd", "_udp", "local"}
)

const (
	mdnsTTLShared = 4500
	mdnsTTLHost   = 120
	mdnsPort      = 5353
)

// mdnsTransport carries mDNS packets: the multicast group on every
// interface, or a test's loopback.
type mdnsTransport interface {
	ReadFrom(b []byte) (int, net.Addr, error)
	// WriteTo sends to an address, the group when to is nil.
	WriteTo(b []byte, to net.Addr) error
	// Addresses are the host's addresses to answer with.
	Addresses() []net.IP
	Close() error
}

// Advertisement answers mDNS queries for one source until closed.
type Advertisement struct {
	t        mdnsTransport
	instance dnsName
	host     dnsName
	port     uint16
	done     chan struct{}
	// sendMu orders every packet against the goodbye: once said, nothing
	// else goes out, or a late answer puts the source back in caches.
	sendMu sync.Mutex
	gone   bool
	wg     sync.WaitGroup
}

// Advertise announces a source, named by its full name "HOST (Name)", on
// port, and answers queries for it until closed.
func Advertise(fullName string, port int) (*Advertisement, error) {
	t, err := mdnsListen()
	if err != nil {
		return nil, err
	}
	return advertiseOn(t, fullName, port), nil
}

func advertiseOn(t mdnsTransport, fullName string, port int) *Advertisement {
	host := strings.ToLower(strings.ReplaceAll(Hostname(), ".", "-"))
	a := &Advertisement{
		t:        t,
		instance: append(dnsName{fullName}, serviceName...),
		// A target of its own, so as not to answer for the host name
		// that Avahi or Bonjour may hold.
		host: dnsName{"omt-" + strconv.Itoa(port) + "-" + host, "local"},
		port: uint16(port), //nolint:gosec // a TCP port
		done: make(chan struct{}),
	}
	a.wg.Go(a.serve)
	a.wg.Go(func() {
		// Two announcements a second apart (RFC 6762 section 8.3).
		for i := range 2 {
			if i > 0 {
				select {
				case <-time.After(time.Second):
				case <-a.done:
					return
				}
			}
			a.announce(mdnsTTLShared)
		}
	})
	return a
}

func (a *Advertisement) records(ttl uint32) (answers, extra []dnsRecord) {
	hostTTL := min(ttl, mdnsTTLHost)
	ptr := dnsRecord{name: serviceName, typ: dnsTypePTR, class: dnsClassIN, ttl: ttl, target: a.instance}
	srv := dnsRecord{name: a.instance, typ: dnsTypeSRV, class: dnsClassIN | dnsCacheFlush, ttl: hostTTL, target: a.host, port: a.port}
	txt := dnsRecord{name: a.instance, typ: dnsTypeTXT, class: dnsClassIN | dnsCacheFlush, ttl: ttl}
	answers = []dnsRecord{ptr}
	extra = []dnsRecord{srv, txt}
	for _, ip := range a.t.Addresses() {
		typ := uint16(dnsTypeAAAA)
		if ip.To4() != nil {
			typ = dnsTypeA
		}
		extra = append(extra, dnsRecord{name: a.host, typ: typ, class: dnsClassIN | dnsCacheFlush, ttl: hostTTL, ip: ip})
	}
	return answers, extra
}

func (a *Advertisement) announce(ttl uint32) {
	ans, extra := a.records(ttl)
	m := dnsMessage{flags: dnsFlagResponse, answers: append(ans, extra...)}
	a.send(m.pack(), nil, ttl == 0)
}

// send writes a packet unless the goodbye has gone, and the goodbye once.
func (a *Advertisement) send(b []byte, to net.Addr, goodbye bool) {
	a.sendMu.Lock()
	defer a.sendMu.Unlock()
	if a.gone {
		return
	}
	a.gone = goodbye
	_ = a.t.WriteTo(b, to) //nolint:errcheck // mDNS is best effort, and a lost packet is asked for again
}

// Close sends the goodbye, TTL 0 (RFC 6762 section 10.1), and stops.
func (a *Advertisement) Close() {
	select {
	case <-a.done:
		return
	default:
	}
	a.announce(0)
	close(a.done)
	_ = a.t.Close() //nolint:errcheck // closing on the way out
	a.wg.Wait()
}

func (a *Advertisement) serve() {
	buf := make([]byte, 9000)
	for {
		n, from, err := a.t.ReadFrom(buf)
		if err != nil {
			return
		}
		m, err := dnsUnpack(buf[:n])
		if err != nil || m.flags&0x8000 != 0 {
			continue
		}
		all, extra := a.records(mdnsTTLShared)
		ptr, srv, txt, addrs := all[0], extra[0], extra[1], extra[2:]
		var reply dnsMessage
		for _, q := range m.questions {
			anyType := q.typ == dnsTypeANY
			switch {
			case q.name.equal(serviceName) && (q.typ == dnsTypePTR || anyType):
				reply.answers = append(reply.answers, ptr)
				reply.additional = append(reply.additional, extra...)
			case q.name.equal(serviceTypesName) && (q.typ == dnsTypePTR || anyType):
				reply.answers = append(reply.answers, dnsRecord{name: serviceTypesName, typ: dnsTypePTR, class: dnsClassIN, ttl: mdnsTTLShared, target: serviceName})
			case q.name.equal(a.instance) && (q.typ == dnsTypeSRV || q.typ == dnsTypeTXT || anyType):
				if q.typ != dnsTypeTXT {
					reply.answers = append(reply.answers, srv)
					reply.additional = append(reply.additional, addrs...)
				}
				if q.typ != dnsTypeSRV {
					reply.answers = append(reply.answers, txt)
				}
			case q.name.equal(a.host) && (q.typ == dnsTypeA || q.typ == dnsTypeAAAA || anyType):
				for _, r := range addrs {
					if anyType || r.typ == q.typ {
						reply.answers = append(reply.answers, r)
					}
				}
			}
		}
		if len(reply.answers) == 0 {
			continue
		}
		reply.flags = dnsFlagResponse
		var to net.Addr
		// A query from a port other than 5353 is a one-shot query, answered
		// to its sender with its ID and questions (RFC 6762 section 6.7).
		if u, ok := from.(*net.UDPAddr); ok && u.Port != mdnsPort {
			reply.id, reply.questions, to = m.id, m.questions, from
		}
		a.send(reply.pack(), to, false)
	}
}

// Source is a source found on the network.
type Source struct {
	// Name is the full name, "HOST (Name)".
	Name      string
	Port      int
	Addresses []net.IP
}

// URL is omt://address:port at the source's first address.
func (s Source) URL() string {
	if len(s.Addresses) == 0 {
		return ""
	}
	return URLPrefix + net.JoinHostPort(s.Addresses[0].String(), strconv.Itoa(s.Port))
}

// Browser finds sources over mDNS until closed.
type Browser struct {
	t    mdnsTransport
	done chan struct{}
	wg   sync.WaitGroup

	mu        sync.Mutex
	instances map[string]time.Time // full name to expiry
	services  map[string]dnsRecord // full name to its SRV
	hosts     map[string][]net.IP  // lower case host to addresses
	changed   chan struct{}
}

// Browse starts looking for sources.
func Browse() (*Browser, error) {
	t, err := mdnsListen()
	if err != nil {
		return nil, err
	}
	return browseOn(t), nil
}

func browseOn(t mdnsTransport) *Browser {
	b := &Browser{
		t:         t,
		done:      make(chan struct{}),
		instances: map[string]time.Time{},
		services:  map[string]dnsRecord{},
		hosts:     map[string][]net.IP{},
		changed:   make(chan struct{}, 1),
	}
	b.wg.Go(b.serve)
	b.wg.Go(b.query)
	return b
}

// query asks for the service at once and then at doubling intervals up to
// an hour (RFC 6762 section 5.2).
func (b *Browser) query() {
	q := dnsMessage{questions: []dnsQuestion{{serviceName, dnsTypePTR, dnsClassIN}}}
	wait := time.Second
	for {
		_ = b.t.WriteTo(q.pack(), nil) //nolint:errcheck // asked again later
		select {
		case <-time.After(wait):
		case <-b.done:
			return
		}
		wait = min(wait*2, time.Hour)
	}
}

func (b *Browser) serve() {
	buf := make([]byte, 9000)
	for {
		n, _, err := b.t.ReadFrom(buf)
		if err != nil {
			return
		}
		m, err := dnsUnpack(buf[:n])
		if err != nil || m.flags&0x8000 == 0 {
			continue
		}
		b.absorb(append(m.answers, m.additional...))
	}
}

func (b *Browser) absorb(rs []dnsRecord) {
	now := time.Now()
	b.mu.Lock()
	defer b.mu.Unlock()
	changed := false
	for _, r := range rs {
		switch {
		case r.typ == dnsTypePTR && r.name.equal(serviceName) && len(r.target) == 4 && r.target[1:].equal(serviceName):
			name := r.target[0]
			if r.ttl == 0 {
				delete(b.instances, name)
			} else {
				b.instances[name] = now.Add(time.Duration(r.ttl) * time.Second)
			}
			changed = true
		case r.typ == dnsTypeSRV && len(r.name) == 4 && r.name[1:].equal(serviceName):
			if r.ttl == 0 {
				delete(b.services, r.name[0])
			} else {
				b.services[r.name[0]] = r
			}
			changed = true
		case (r.typ == dnsTypeA || r.typ == dnsTypeAAAA) && r.ip != nil:
			key := strings.ToLower(r.name.String())
			ips := b.hosts[key]
			switch {
			case r.ttl == 0:
				for i, x := range ips {
					if x.Equal(r.ip) {
						ips = append(ips[:i:i], ips[i+1:]...)
						break
					}
				}
			case !containsIP(ips, r.ip):
				ips = append(ips, r.ip)
			}
			b.hosts[key] = ips
			changed = true
		}
	}
	// Ask for what an answer left out: the SRV of a name, or the address
	// of a target.
	var q dnsMessage
	for name := range b.instances {
		srv, ok := b.services[name]
		switch {
		case !ok:
			q.questions = append(q.questions, dnsQuestion{append(dnsName{name}, serviceName...), dnsTypeSRV, dnsClassIN})
		case len(b.hosts[strings.ToLower(srv.target.String())]) == 0:
			q.questions = append(q.questions, dnsQuestion{srv.target, dnsTypeA, dnsClassIN})
		}
	}
	if len(q.questions) > 0 {
		_ = b.t.WriteTo(q.pack(), nil) //nolint:errcheck // asked again on the next answer
	}
	if changed {
		select {
		case b.changed <- struct{}{}:
		default:
		}
	}
}

func containsIP(ips []net.IP, ip net.IP) bool {
	for _, x := range ips {
		if x.Equal(ip) {
			return true
		}
	}
	return false
}

// Sources are the sources found so far with an address, by name.
func (b *Browser) Sources() []Source {
	now := time.Now()
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []Source
	for name, expiry := range b.instances {
		srv, ok := b.services[name]
		if !ok || now.After(expiry) {
			continue
		}
		ips := b.hosts[strings.ToLower(srv.target.String())]
		if len(ips) == 0 {
			continue
		}
		out = append(out, Source{Name: name, Port: int(srv.port), Addresses: append([]net.IP(nil), ips...)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Find waits for the source of a full name until ctx ends.
func (b *Browser) Find(ctx context.Context, fullName string) (Source, error) {
	for {
		for _, s := range b.Sources() {
			if strings.EqualFold(s.Name, fullName) {
				return s, nil
			}
		}
		select {
		case <-b.changed:
		case <-ctx.Done():
			return Source{}, ctx.Err()
		case <-b.done:
			return Source{}, ErrClosed
		}
	}
}

// Close stops browsing.
func (b *Browser) Close() {
	select {
	case <-b.done:
		return
	default:
	}
	close(b.done)
	_ = b.t.Close() //nolint:errcheck // closing on the way out
	b.wg.Wait()
}
