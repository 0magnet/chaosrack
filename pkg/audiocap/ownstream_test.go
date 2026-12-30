//go:build !js

package audiocap

import (
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
)

// ownPlay runs a matcher through what a page says and streams do, each at
// its millisecond, stepping it every 5 ms as the capture does.
type ownPlay struct {
	at   int
	word audiosrc.OwnWord
	// stream starts, or stops when negative. From 100 on, it is that less 100
	// and something else of it changes.
	stream int
}

func ownAfterPlay(plays []ownPlay, until int) *ownStream {
	var o ownStream
	t0 := time.Unix(1000, 0)
	for ms := 0; ms <= until; ms++ {
		at := t0.Add(time.Duration(ms) * time.Millisecond)
		for _, p := range plays {
			switch {
			case p.at != ms:
			case p.word != "":
				o.hear(p.word, at)
			case p.stream > 100:
				o.changed(uint32(p.stream-100), at) //nolint:gosec // a test's small numbers
			case p.stream > 0:
				o.moved(uint32(p.stream), true, at) //nolint:gosec // a test's small numbers
			default:
				o.moved(uint32(-p.stream), false, at) //nolint:gosec // a test's small numbers
			}
		}
		if ms%5 == 0 {
			o.step(at)
		}
	}
	return &o
}

func TestThePagesStreamIsTheOneThatMovesWithIt(t *testing.T) {
	const none = 0
	tests := []struct {
		name  string
		plays []ownPlay
		until int
		clear bool
		out   uint32
	}{
		{"a page that does not play has none", []ownPlay{{0, audiosrc.OwnIdle, 0}, {5, "", 7}}, 1000, true, none},
		{"a page that played before the server", []ownPlay{{0, audiosrc.OwnPlaying, 0}}, 1000, false, none},
		{"its first sound", []ownPlay{{0, audiosrc.OwnIdle, 0}, {100, audiosrc.OwnStarting, 0}, {180, "", 7}, {190, audiosrc.OwnStarted, 0}}, 185, true, 7},
		{"its first sound as the server is met", []ownPlay{{0, "", 7}, {5, audiosrc.OwnStarted, 0}, {20, audiosrc.OwnPlaying, 0}}, 1000, true, 7},
		{"a stream after it is another's", []ownPlay{{0, audiosrc.OwnIdle, 0}, {100, audiosrc.OwnStarting, 0}, {180, "", 7}, {190, audiosrc.OwnStarted, 0}, {900, "", 8}}, 1000, true, 7},
		{"two at once are unclear", []ownPlay{{0, audiosrc.OwnIdle, 0}, {100, audiosrc.OwnStarting, 0}, {180, "", 7}, {190, audiosrc.OwnStarted, 0}, {200, "", 8}}, 1000, false, none},
		{"two at once, one stopped with it", []ownPlay{
			{0, audiosrc.OwnPlaying, 0},
			{100, audiosrc.OwnStopping, 0}, {102, audiosrc.OwnStopped, 0}, {110, "", -7},
			{500, audiosrc.OwnStarting, 0}, {504, audiosrc.OwnStarted, 0}, {508, "", 7}, {510, "", 8}}, 1000, true, 7},
		{"stopped, another page may take the stream", []ownPlay{
			{0, audiosrc.OwnStarting, 0}, {5, "", 7}, {5, audiosrc.OwnStarted, 0},
			{900, audiosrc.OwnStopping, 0}, {902, audiosrc.OwnStopped, 0}, {910, "", -7}, {1500, "", 7}}, 2000, true, none},
		{"a long silence stops it, and a sound starts it", []ownPlay{
			{0, audiosrc.OwnStarting, 0}, {5, "", 7}, {5, audiosrc.OwnStarted, 0},
			{900, "", -7}, {2000, "", 7}, {2030, audiosrc.OwnSounding, 0}}, 2100, true, 7},
		{"a sound after a silence that did not stop it", []ownPlay{
			{0, audiosrc.OwnStarting, 0}, {5, "", 7}, {5, audiosrc.OwnStarted, 0},
			{3000, "", 8}, {3100, audiosrc.OwnSounding, 0}}, 4000, true, 7},
		{"or another page's sound does", []ownPlay{
			{0, audiosrc.OwnStarting, 0}, {5, "", 7}, {5, audiosrc.OwnStarted, 0},
			{900, "", -7}, {2000, "", 7}}, 2100, false, none},
		{"a muted tab has none", []ownPlay{{0, audiosrc.OwnStarting, 0}, {5, audiosrc.OwnStarted, 0}}, 1000, true, none},
		{"until it is let sound", []ownPlay{{0, audiosrc.OwnStarting, 0}, {5, audiosrc.OwnStarted, 0}, {900, "", 7}}, 1000, false, none},
		{"a stream that stopped with it and started late", []ownPlay{
			{0, audiosrc.OwnStopping, 0}, {2, audiosrc.OwnStopped, 0}, {10, "", -7},
			{60, audiosrc.OwnStarting, 0}, {65, audiosrc.OwnStarted, 0}}, 1000, false, none},
		{"a muted tab beside another page's stream", []ownPlay{{0, "", 8}, {10, audiosrc.OwnIdle, 0}, {3000, audiosrc.OwnStarting, 0}, {3005, audiosrc.OwnStarted, 0}}, 4000, true, none},
		{"a stop too short for its stream to be seen", []ownPlay{{0, "", 7}, {10, audiosrc.OwnPlaying, 0},
			{3000, audiosrc.OwnStopping, 0}, {3002, audiosrc.OwnStopped, 0}, {3060, audiosrc.OwnStarting, 0}, {3065, audiosrc.OwnStarted, 0}}, 4000, false, none},
		{"or seen only to have changed", []ownPlay{{0, "", 7}, {10, audiosrc.OwnPlaying, 0},
			{3000, audiosrc.OwnStopping, 0}, {3002, audiosrc.OwnStopped, 0}, {3015, "", 107},
			{3300, audiosrc.OwnStarting, 0}, {3305, audiosrc.OwnStarted, 0}, {3310, "", 107}}, 4000, false, none},
		{"a stream that started before the page's late word", []ownPlay{{10, audiosrc.OwnIdle, 0}, {3000, "", 7},
			{3100, audiosrc.OwnStarting, 0}, {3105, audiosrc.OwnStarted, 0}}, 4000, false, none},
		{"a silence that did not stop a stream not known", []ownPlay{{0, "", 7}, {10, audiosrc.OwnPlaying, 0}, {3000, audiosrc.OwnSounding, 0}}, 4000, false, none},
		{"another starts while its own is seen only to have changed", []ownPlay{{0, "", 7}, {10, audiosrc.OwnPlaying, 0},
			{3000, audiosrc.OwnStopping, 0}, {3002, audiosrc.OwnStopped, 0}, {3015, "", 107},
			{3060, audiosrc.OwnStarting, 0}, {3065, audiosrc.OwnStarted, 0}, {3070, "", 107}, {3080, "", 8}}, 4000, false, none},
	}
	for _, tt := range tests {
		o := ownAfterPlay(tt.plays, tt.until)
		out, known := o.leftOut()
		if !known {
			out = none
		}
		if o.clear() != tt.clear || out != tt.out {
			t.Errorf("%s: clear %v leaving out %d, want %v and %d", tt.name, o.clear(), out, tt.clear, tt.out)
		}
	}
}

// Nothing is decided at the end of a window before what the streams did in it
// has been looked at.
func TestAWindowIsOverOnceItsStreamsAreKnown(t *testing.T) {
	var o ownStream
	at := time.Unix(1000, 0)
	o.hear(audiosrc.OwnIdle, at)
	o.hear(audiosrc.OwnStarting, at.Add(time.Second))
	o.hear(audiosrc.OwnStarted, at.Add(time.Second))
	o.step(at.Add(500 * time.Millisecond)) // seen until then, however late it is
	if o.clear() {
		t.Error("it is clear before the streams were looked at")
	}
	o.moved(7, true, at.Add(1010*time.Millisecond))
	o.step(at.Add(3 * time.Second))
	if out, known := o.leftOut(); !known || out != 7 {
		t.Errorf("leaves out %d, known %v, want 7", out, known)
	}
}

func TestAPrintIsBelievedTheSecondTimeInOneStream(t *testing.T) {
	at := time.Unix(1000, 0)
	for _, tt := range []struct {
		name  string
		alike []map[uint32]float64
		want  bool
	}{
		{"twice in one", []map[uint32]float64{{7: 0.99, 8: 0.2}, {7: 0.98, 8: 0.5}}, true},
		{"once", []map[uint32]float64{{7: 0.99, 8: 0.2}}, false},
		{"with a gap", []map[uint32]float64{{7: 0.99}, {7: 0.3}, {7: 0.99}}, false},
		{"in two", []map[uint32]float64{{7: 0.99, 8: 0.95}, {7: 0.99, 8: 0.95}}, false},
		{"in one and then another", []map[uint32]float64{{7: 0.99}, {8: 0.99}}, false},
	} {
		var o ownStream
		o.moved(7, true, at)
		o.moved(8, true, at)
		o.hear(audiosrc.OwnPlaying, at)
		for _, a := range tt.alike {
			o.heard(a)
		}
		if out, known := o.leftOut(); known != tt.want || known && out != 7 {
			t.Errorf("%s: leaves out %d, known %v, want %v", tt.name, out, known, tt.want)
		}
	}
}
