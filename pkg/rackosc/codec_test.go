package rackosc

import (
	"bytes"
	"encoding/binary"
	"reflect"
	"testing"
)

func TestMessageRoundTrip(t *testing.T) {
	m := Message{Address: "/chaosrack/camera-zoom", Args: []any{
		int32(-7), float32(0.25), "lorenz", []byte{1, 2, 3}, int64(1 << 40), 2.5, true, false, nil,
	}}
	b, err := m.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if len(b)%4 != 0 {
		t.Fatalf("a packet of %d bytes", len(b))
	}
	got, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !reflect.DeepEqual(got[0], m) {
		t.Errorf("got %#v, want %#v", got, m)
	}
}

// The bytes of a message as the specification's own example has them
// (OSC 1.0, "Examples"): /oscillator/4/frequency 440.0.
func TestMessageEncodesAsTheSpecification(t *testing.T) {
	b, err := Message{Address: "/oscillator/4/frequency", Args: []any{float32(440)}}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	want := append([]byte("/oscillator/4/frequency\x00,f\x00\x00"), 0x43, 0xdc, 0x00, 0x00)
	if !bytes.Equal(b, want) {
		t.Errorf("got % x\nwant % x", b, want)
	}
}

func TestBundleDecodesEveryMessage(t *testing.T) {
	one := encoded(t, Message{Address: "/a", Args: []any{int32(1)}})
	two := encoded(t, Message{Address: "/b", Args: []any{"x"}})
	inner := bundle(two)
	p := bundle(one, inner)
	got, err := Decode(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Address != "/a" || got[1].Address != "/b" || got[1].Args[0] != "x" {
		t.Errorf("got %#v", got)
	}
}

func bundle(elements ...[]byte) []byte {
	b := append([]byte("#bundle\x00"), 0, 0, 0, 0, 0, 0, 0, 1)
	for _, e := range elements {
		b = binary.BigEndian.AppendUint32(b, uint32(len(e))) //nolint:gosec // a test packet is small
		b = append(b, e...)
	}
	return b
}

func TestDecodeRefusesWhatIsNotOSC(t *testing.T) {
	for _, p := range [][]byte{nil, []byte("abc"), []byte("nope\x00\x00\x00\x00"), []byte("/a\x00\x00,z\x00\x00")} {
		if _, err := Decode(p); err == nil {
			t.Errorf("% x decoded", p)
		}
	}
}

func encoded(t *testing.T, m Message) []byte {
	t.Helper()
	b, err := m.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return b
}
