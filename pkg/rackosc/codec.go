// Package rackosc reaches the rack over Open Sound Control: a UDP server
// whose addresses are the rack's controls (docs/osc.md), and the codec for
// OSC 1.0's messages and bundles that it speaks.
//
// The codec is OSC 1.0 as its specification has it
// (https://opensoundcontrol.stanford.edu/spec-1_0.html): an address, a type
// tag string, and the arguments, each padded to four bytes, big-endian.
package rackosc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
)

// Message is one OSC message. Its arguments are int32, float32, string,
// []byte, int64, float64, bool and nil, as their type tags i, f, s, b, h,
// d, T or F, and N say.
type Message struct {
	Address string
	Args    []any
}

// bundleTag starts a bundle (OSC 1.0, "OSC Bundles").
const bundleTag = "#bundle"

// Encode is m as an OSC packet.
func (m Message) Encode() ([]byte, error) {
	var b bytes.Buffer
	writeString(&b, m.Address)
	tags := []byte{','}
	var body bytes.Buffer
	for _, a := range m.Args {
		switch v := a.(type) {
		case int32:
			tags = append(tags, 'i')
			binary.Write(&body, binary.BigEndian, v) //nolint:errcheck,gosec // a bytes.Buffer does not fail
		case int:
			if v < math.MinInt32 || v > math.MaxInt32 {
				tags = append(tags, 'h')
				binary.Write(&body, binary.BigEndian, int64(v)) //nolint:errcheck,gosec // a bytes.Buffer does not fail
				continue
			}
			tags = append(tags, 'i')
			binary.Write(&body, binary.BigEndian, int32(v)) //nolint:errcheck,gosec // within int32, checked above
		case float32:
			tags = append(tags, 'f')
			binary.Write(&body, binary.BigEndian, v) //nolint:errcheck,gosec // a bytes.Buffer does not fail
		case float64:
			tags = append(tags, 'd')
			binary.Write(&body, binary.BigEndian, v) //nolint:errcheck,gosec // a bytes.Buffer does not fail
		case int64:
			tags = append(tags, 'h')
			binary.Write(&body, binary.BigEndian, v) //nolint:errcheck,gosec // a bytes.Buffer does not fail
		case string:
			tags = append(tags, 's')
			writeString(&body, v)
		case []byte:
			tags = append(tags, 'b')
			binary.Write(&body, binary.BigEndian, int32(len(v))) //nolint:errcheck,gosec // a packet is far smaller than 2 GB
			body.Write(v)
			pad(&body)
		case bool:
			if v {
				tags = append(tags, 'T')
			} else {
				tags = append(tags, 'F')
			}
		case nil:
			tags = append(tags, 'N')
		default:
			return nil, fmt.Errorf("osc: an argument of type %T", a)
		}
	}
	writeString(&b, string(tags))
	b.Write(body.Bytes())
	return b.Bytes(), nil
}

func writeString(b *bytes.Buffer, s string) {
	b.WriteString(s)
	b.WriteByte(0)
	pad(b)
}

func pad(b *bytes.Buffer) {
	for b.Len()%4 != 0 {
		b.WriteByte(0)
	}
}

// Decode is the messages in packet p: the one message, or every message in
// a bundle and the bundles inside it, in order. Time tags are not kept: a
// bundle's messages are for now.
func Decode(p []byte) ([]Message, error) {
	if len(p) == 0 || len(p)%4 != 0 {
		return nil, fmt.Errorf("osc: a packet of %d bytes", len(p))
	}
	if p[0] == '#' {
		return decodeBundle(p)
	}
	m, err := decodeMessage(p)
	if err != nil {
		return nil, err
	}
	return []Message{m}, nil
}

func decodeBundle(p []byte) ([]Message, error) {
	r := reader{p: p}
	if tag, err := r.string(); err != nil || tag != bundleTag {
		return nil, errors.New("osc: not a bundle")
	}
	if _, err := r.take(8); err != nil { // the time tag
		return nil, err
	}
	var out []Message
	for r.i < len(r.p) {
		n, err := r.int32()
		if err != nil {
			return nil, err
		}
		el, err := r.take(int(n))
		if err != nil {
			return nil, err
		}
		ms, err := Decode(el)
		if err != nil {
			return nil, err
		}
		out = append(out, ms...)
	}
	return out, nil
}

func decodeMessage(p []byte) (Message, error) {
	r := reader{p: p}
	addr, err := r.string()
	if err != nil {
		return Message{}, err
	}
	if !strings.HasPrefix(addr, "/") {
		return Message{}, fmt.Errorf("osc: address %q does not start with /", addr)
	}
	m := Message{Address: addr}
	if r.i == len(r.p) {
		return m, nil // no type tags: an old sender's message with no arguments
	}
	tags, err := r.string()
	if err != nil {
		return Message{}, err
	}
	if !strings.HasPrefix(tags, ",") {
		return Message{}, fmt.Errorf("osc: type tags %q do not start with a comma", tags)
	}
	for _, t := range tags[1:] {
		var a any
		switch t {
		case 'i':
			a, err = r.int32()
		case 'f':
			var u uint32
			u, err = r.uint32()
			a = math.Float32frombits(u)
		case 'h':
			var u uint64
			u, err = r.uint64()
			a = int64(u) //nolint:gosec // OSC's int64 is two's complement
		case 'd':
			var u uint64
			u, err = r.uint64()
			a = math.Float64frombits(u)
		case 's', 'S':
			a, err = r.string()
		case 'b':
			var n int32
			if n, err = r.int32(); err == nil {
				var blob []byte
				blob, err = r.take(int(n))
				a = blob
				r.i = (r.i + 3) &^ 3
			}
		case 'c', 'r', 'm':
			a, err = r.int32()
		case 't':
			var u uint64
			u, err = r.uint64()
			a = int64(u) //nolint:gosec // a time tag, kept as its bits
		case 'T':
			a = true
		case 'F':
			a = false
		case 'N', 'I':
			a = nil
		case '[', ']':
			continue // arrays are flattened into their elements
		default:
			return Message{}, fmt.Errorf("osc: type tag %q", t)
		}
		if err != nil {
			return Message{}, err
		}
		m.Args = append(m.Args, a)
	}
	return m, nil
}

// reader walks a packet.
type reader struct {
	p []byte
	i int
}

var errShort = errors.New("osc: the packet ends early")

func (r *reader) take(n int) ([]byte, error) {
	if n < 0 || r.i+n > len(r.p) {
		return nil, errShort
	}
	b := r.p[r.i : r.i+n]
	r.i += n
	return b, nil
}

func (r *reader) uint32() (uint32, error) {
	b, err := r.take(4)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(b), nil
}

func (r *reader) int32() (int32, error) {
	u, err := r.uint32()
	return int32(u), err //nolint:gosec // OSC's int32 is two's complement
}

func (r *reader) uint64() (uint64, error) {
	b, err := r.take(8)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(b), nil
}

// string reads a NUL-terminated string and its padding.
func (r *reader) string() (string, error) {
	end := bytes.IndexByte(r.p[r.i:], 0)
	if end < 0 {
		return "", errShort
	}
	s := string(r.p[r.i : r.i+end])
	r.i = (r.i + end + 4) &^ 3
	if r.i > len(r.p) {
		return "", errShort
	}
	return s, nil
}
