package omt

import (
	"encoding/binary"
	"errors"
	"net"
	"strings"
)

// A small DNS message codec for mDNS (RFC 6762) and DNS-SD (RFC 6763). Names
// are kept as labels, as an instance name such as "HOST (Name)" may hold
// dots of its own (RFC 6763 section 4.3).

var errDNSMessage = errors.New("omt: malformed DNS message")

// The record types and classes used (RFC 1035 section 3.2, RFC 2782,
// RFC 3596).
const (
	dnsTypeA    = 1
	dnsTypePTR  = 12
	dnsTypeTXT  = 16
	dnsTypeAAAA = 28
	dnsTypeSRV  = 33
	dnsTypeANY  = 255
	dnsClassIN  = 1
	// dnsCacheFlush marks a record as the whole set of its name and type,
	// and dnsUnicastResponse asks for a unicast reply (RFC 6762 sections
	// 10.2 and 5.4).
	dnsCacheFlush      = 0x8000
	dnsUnicastResponse = 0x8000
	dnsFlagResponse    = 0x8400 // QR and AA
)

type dnsName []string

func (n dnsName) equal(o dnsName) bool {
	if len(n) != len(o) {
		return false
	}
	for i := range n {
		if !strings.EqualFold(n[i], o[i]) {
			return false
		}
	}
	return true
}

func (n dnsName) String() string { return strings.Join(n, ".") + "." }

type dnsQuestion struct {
	name  dnsName
	typ   uint16
	class uint16
}

type dnsRecord struct {
	name  dnsName
	typ   uint16
	class uint16
	ttl   uint32
	// The decoded data of the types used: a PTR's or SRV's target, an
	// SRV's port, an address.
	target dnsName
	port   uint16
	ip     net.IP
	txt    []string
}

type dnsMessage struct {
	id         uint16
	flags      uint16
	questions  []dnsQuestion
	answers    []dnsRecord
	additional []dnsRecord
}

func dnsAppendName(b []byte, n dnsName) []byte {
	for _, l := range n {
		if l == "" {
			continue
		}
		if len(l) > 63 {
			l = l[:63]
		}
		b = append(b, byte(len(l))) //nolint:gosec // at most 63, above
		b = append(b, l...)
	}
	return append(b, 0)
}

func dnsAppendRecord(b []byte, r *dnsRecord) []byte {
	b = dnsAppendName(b, r.name)
	b = binary.BigEndian.AppendUint16(b, r.typ)
	b = binary.BigEndian.AppendUint16(b, r.class)
	b = binary.BigEndian.AppendUint32(b, r.ttl)
	at := len(b)
	b = append(b, 0, 0)
	switch r.typ {
	case dnsTypePTR:
		b = dnsAppendName(b, r.target)
	case dnsTypeSRV:
		b = append(b, 0, 0, 0, 0) // priority and weight
		b = binary.BigEndian.AppendUint16(b, r.port)
		b = dnsAppendName(b, r.target)
	case dnsTypeTXT:
		if len(r.txt) == 0 {
			b = append(b, 0)
		}
		for _, s := range r.txt {
			s = s[:min(len(s), 255)]
			b = append(b, byte(len(s))) //nolint:gosec // at most 255, above
			b = append(b, s...)
		}
	case dnsTypeA:
		b = append(b, r.ip.To4()...)
	case dnsTypeAAAA:
		b = append(b, r.ip.To16()...)
	}
	binary.BigEndian.PutUint16(b[at:], uint16(len(b)-at-2)) //nolint:gosec // a record is far below 64 KB
	return b
}

func (m *dnsMessage) pack() []byte {
	b := make([]byte, 12, 512)
	be := binary.BigEndian
	be.PutUint16(b[0:], m.id)
	be.PutUint16(b[2:], m.flags)
	be.PutUint16(b[4:], uint16(len(m.questions)))   //nolint:gosec // a handful
	be.PutUint16(b[6:], uint16(len(m.answers)))     //nolint:gosec // a handful
	be.PutUint16(b[10:], uint16(len(m.additional))) //nolint:gosec // a handful
	for _, q := range m.questions {
		b = dnsAppendName(b, q.name)
		b = be.AppendUint16(b, q.typ)
		b = be.AppendUint16(b, q.class)
	}
	for i := range m.answers {
		b = dnsAppendRecord(b, &m.answers[i])
	}
	for i := range m.additional {
		b = dnsAppendRecord(b, &m.additional[i])
	}
	return b
}

// dnsReadName reads a name at off, following compression pointers
// (RFC 1035 section 4.1.4), and returns the offset after it.
func dnsReadName(msg []byte, off int) (dnsName, int, error) {
	var n dnsName
	end := -1
	for jumps := 0; ; {
		if off >= len(msg) {
			return nil, 0, errDNSMessage
		}
		l := int(msg[off])
		switch {
		case l == 0:
			if end < 0 {
				end = off + 1
			}
			return n, end, nil
		case l&0xC0 == 0xC0:
			if off+1 >= len(msg) || jumps > 16 {
				return nil, 0, errDNSMessage
			}
			if end < 0 {
				end = off + 2
			}
			off = int(binary.BigEndian.Uint16(msg[off:]) & 0x3FFF)
			jumps++
		default:
			if off+1+l > len(msg) {
				return nil, 0, errDNSMessage
			}
			n = append(n, string(msg[off+1:off+1+l]))
			off += 1 + l
		}
	}
}

func dnsUnpack(msg []byte) (*dnsMessage, error) {
	if len(msg) < 12 {
		return nil, errDNSMessage
	}
	be := binary.BigEndian
	m := &dnsMessage{id: be.Uint16(msg), flags: be.Uint16(msg[2:])}
	qd, an, ns, ar := int(be.Uint16(msg[4:])), int(be.Uint16(msg[6:])), int(be.Uint16(msg[8:])), int(be.Uint16(msg[10:]))
	off := 12
	for range qd {
		name, next, err := dnsReadName(msg, off)
		if err != nil || next+4 > len(msg) {
			return nil, errDNSMessage
		}
		m.questions = append(m.questions, dnsQuestion{name, be.Uint16(msg[next:]), be.Uint16(msg[next+2:])})
		off = next + 4
	}
	for i := range an + ns + ar {
		name, next, err := dnsReadName(msg, off)
		if err != nil || next+10 > len(msg) {
			return nil, errDNSMessage
		}
		r := dnsRecord{name: name, typ: be.Uint16(msg[next:]), class: be.Uint16(msg[next+2:]), ttl: be.Uint32(msg[next+4:])}
		size := int(be.Uint16(msg[next+8:]))
		data := next + 10
		if data+size > len(msg) {
			return nil, errDNSMessage
		}
		switch r.typ {
		case dnsTypePTR:
			r.target, _, err = dnsReadName(msg, data)
		case dnsTypeSRV:
			if size < 7 {
				return nil, errDNSMessage
			}
			r.port = be.Uint16(msg[data+4:])
			r.target, _, err = dnsReadName(msg, data+6)
		case dnsTypeA:
			if size == 4 {
				r.ip = net.IP(append([]byte(nil), msg[data:data+4]...))
			}
		case dnsTypeAAAA:
			if size == 16 {
				r.ip = net.IP(append([]byte(nil), msg[data:data+16]...))
			}
		}
		if err != nil {
			return nil, errDNSMessage
		}
		off = data + size
		switch {
		case i < an:
			m.answers = append(m.answers, r)
		case i >= an+ns:
			m.additional = append(m.additional, r)
		}
	}
	return m, nil
}
