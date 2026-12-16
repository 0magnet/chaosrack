package rackosc

import (
	"math"
	"os"
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackhost"
)

func loudest(r *rackhost.Rack, secs float64) float64 {
	n := int(secs * 48000)
	l, rt := make([]float32, n), make([]float32, n)
	r.Fill(l, rt)
	peak := 0.0
	for _, v := range l {
		peak = max(peak, math.Abs(float64(v)))
	}
	return peak
}

// Notes, drums and a MIDI file over UDP, on the rack itself.
func TestPlayMusicOverUDP(t *testing.T) {
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	c := dialServer(t, serve(t, r))
	loudest(r, 0.1)
	// Messages are carried out in order: a reply to the last says all
	// before it were.
	sync := func() {
		t.Helper()
		c.send(Message{Address: "/chaosrack/camera-zoom"})
		if m := c.read(); m.Address != "/chaosrack/camera-zoom" {
			t.Fatalf("got %v", m)
		}
	}

	c.send(Message{Address: "/chaosrack/drum", Args: []any{int32(38), int32(127)}})
	sync()
	if loudest(r, 0.1) == 0 {
		t.Error("/drum 38 is silent")
	}
	loudest(r, 2)
	c.send(Message{Address: "/chaosrack/note", Args: []any{int32(60), float32(100), float32(0.2)}})
	c.send(Message{Address: "/chaosrack/note", Args: []any{int32(64), int32(100)}})
	sync()
	if loudest(r, 0.1) == 0 {
		t.Error("/note 60 and 64 are silent")
	}

	b, err := os.ReadFile("../smf/testdata/kick-onsets.mid")
	if err != nil {
		t.Fatal(err)
	}
	c.send(Message{Address: "/chaosrack/midi/play", Args: []any{b}})
	if m := c.read(); m.Address != "/chaosrack/midi/length" || m.Args[0].(float32) < 3.8 {
		t.Errorf("/midi/play answered %v", m)
	}
	if !r.Player().Playing {
		t.Error("/midi/play did not start the Player")
	}
	c.send(Message{Address: "/chaosrack/midi/stop"})
	sync()
	if r.Player().Playing {
		t.Error("/midi/stop did not stop the Player")
	}
	c.send(Message{Address: "/chaosrack/midi/play"})
	sync()
	if !r.Player().Playing {
		t.Error("/midi/play with nothing did not play the file loaded")
	}

	for _, m := range []Message{
		{Address: "/chaosrack/drum", Args: []any{int32(20), int32(100)}},
		{Address: "/chaosrack/note", Args: []any{int32(60)}},
		{Address: "/chaosrack/note", Args: []any{int32(60), int32(100), float32(-1)}},
		{Address: "/chaosrack/midi/play", Args: []any{"song.mid"}},
	} {
		c.send(m)
		if got := c.read(); got.Address != "/chaosrack/error" {
			t.Errorf("%v answered %v, want an error", m, got)
		}
	}
}
