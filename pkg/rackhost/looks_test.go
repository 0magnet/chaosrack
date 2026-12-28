package rackhost

import (
	"bytes"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/lookdeck"
)

// looksRack is a rack whose looks come at once, on a clock that the test runs.
func looksRack(t *testing.T, s Store) (r *Rack, frame func(seconds float64) []byte) {
	t.Helper()
	r = presetRack(t, s)
	now := time.Unix(1000, 0)
	r.sound.now = func() time.Time { return now }
	set(t, r, "looks-start", "now", "looks-length", "2")
	return r, func(seconds float64) []byte {
		t.Helper()
		now = now.Add(time.Duration(seconds * float64(time.Second)))
		m, err := r.Scene(160, 90, 1)
		if err != nil {
			t.Fatal(err)
		}
		return bytes.Clone(m.Px)
	}
}

func looksPadPress(t *testing.T, r *Rack, pad string) {
	t.Helper()
	set(t, r, attractor.LooksPad+pad, "1")
}

// A pressed pad brings its model and its knobs, over a crossfade that ends on just the
// picture the rack draws without one.
func TestALookComesOverACrossfade(t *testing.T) {
	r, frame := looksRack(t, mapStore{})
	frame(0)
	frame(0.1)
	looksPadPress(t, r, "11")
	frame(0.05)
	if got := r.value("polyhedron-p"); r.model() != "polyhedron" || got != "4" && got != "5" {
		t.Fatalf("the pad brought %s with p at %s", r.model(), got)
	}
	_, _, fading := r.looksFade()
	if !fading {
		t.Fatal("no crossfade")
	}
	frame(0.4)
	if _, _, fading = r.looksFade(); !fading {
		t.Error("two beats of crossfade were over in half a second")
	}
	frame(2)
	if _, _, fading = r.looksFade(); fading {
		t.Error("the crossfade goes on")
	}
	if on := r.looks.deck.On(); on != 10 {
		t.Errorf("pad %d is on", on)
	}
}

// STORE keeps what the rack shows on the pad pressed next and goes back to play, and the
// pad is there on the next rack with the same store.
func TestALookStoredComesBackOnTheNextRack(t *testing.T) {
	store := mapStore{}
	r, frame := looksRack(t, store)
	set(t, r, "mode-select", "torus", "camera-zoom", "12", "line-width", "3", "gen-x-freq", "60", "looks-store", "store")
	frame(0.1)
	looksPadPress(t, r, "16")
	frame(0.1)
	if got := r.value(attractor.LooksStore); got != attractor.LooksPlay {
		t.Errorf("STORE stands at %s", got)
	}
	kept := r.looksBook().Pad(15)
	if !strings.HasPrefix(kept.State, "torus&") || !strings.Contains(kept.State, "z=12") || kept.Still == nil {
		t.Fatalf("the pad holds %q", kept.State)
	}

	next, frame := looksRack(t, store)
	if _, _, _, err := next.LinkLoad("#lorenz&lw=2", false); err != nil {
		t.Fatal(err)
	}
	set(t, next, "looks-start", "now")
	looksPadPress(t, next, "16")
	frame(0.1)
	frame(3)
	for _, id := range []string{"camera-zoom", "line-width", "gen-x-freq"} {
		if got, want := next.value(id), r.value(id); got != want {
			t.Errorf("%s comes back as %s, want %s", id, got, want)
		}
	}
	if next.model() != "torus" {
		t.Errorf("the model comes back as %s", next.model())
	}
}

// CARRY brings the one half and leaves the other as it is.
func TestCarryBringsHalfALook(t *testing.T) {
	store := mapStore{}
	r, frame := looksRack(t, store)
	set(t, r, "mode-select", "torus", "gen-x-freq", "60", "looks-store", "store")
	looksPadPress(t, r, "16")
	frame(0.1)
	for _, c := range []struct{ carry, model, freq string }{
		{attractor.LookSound, "lorenz", "60"}, {attractor.LookPicture, "torus", "45"}, {"all", "torus", "60"},
	} {
		set(t, r, "mode-select", "lorenz", "gen-x-freq", "45", "looks-carry", c.carry)
		frame(0.1)
		looksPadPress(t, r, "16")
		frame(0.1)
		frame(3)
		if r.model() != c.model || r.value("gen-x-freq") != c.freq {
			t.Errorf("carry %s left %s at %s Hz, want %s at %s", c.carry, r.model(), r.value("gen-x-freq"), c.model, c.freq)
		}
	}
}

// A look never turns the video bay on, and a link that is loaded leaves the pads alone.
func TestLooksLeaveTheVideoAndLinksLeaveThePads(t *testing.T) {
	store := mapStore{}
	r, frame := looksRack(t, store)
	set(t, r, "looks-store", "store")
	looksPadPress(t, r, "1")
	frame(0.1)
	kept := r.looksBook().Pad(0).State
	if _, _, _, err := r.LinkLoad("#torus&lkb=B", false); err != nil {
		t.Fatal(err)
	}
	if got := r.looksBook().Pad(0).State; got != kept || len(store) != 1 {
		t.Errorf("after a link the pad holds %q, was %q", got, kept)
	}
	if r.looks.deck.On() != lookdeck.PadNone {
		t.Error("a look is on after a link")
	}
	video := r.value("video-power")
	for i, l := range r.looksBook().Factory {
		if strings.Contains(l.State, "&vp=") || attractor.LookOf(l.State) != l.State {
			t.Errorf("pad %d holds %q, with what a look leaves out", i+1, l.State)
		}
	}
	set(t, r, "looks-bank", "A")
	looksPadPress(t, r, "9")
	frame(0.1)
	if got := r.value("video-power"); got != video {
		t.Errorf("a look turned the video bay to %s", got)
	}
}

// OUTPUT without a second window says so on the monitor and goes back to off, and with
// one follows it: shut by hand, the knob goes back too.
func TestOutputFollowsItsWindow(t *testing.T) {
	r, frame := looksRack(t, mapStore{})
	set(t, r, "looks-output", "window")
	frame(0.1)
	if r.value("looks-output") != "off" || r.looks.out.trouble == "" {
		t.Errorf("OUTPUT at %s, the monitor says %q", r.value("looks-output"), r.looks.out.trouble)
	}
	var shown OutputPicture
	shut := 0
	r.OutputWindowSet(func(p OutputPicture) (func(), error) { shown = p; return func() { shut++ }, nil })
	set(t, r, "looks-output", "window", "looks-dim", "50")
	frame(0.1)
	frame(0.1)
	m, dim := shown.Newest()
	if m == nil || dim != 0.5 {
		t.Fatalf("the window has %v at dim %v", m, dim)
	}
	if k := float64(m.Rect.Dx()) / float64(m.Rect.Dy()); k < 1.7 || k > 1.85 {
		t.Errorf("the picture is %v", m.Rect)
	}
	set(t, r, "looks-hold", "hold")
	frame(0.1)
	still, _ := shown.Newest()
	frame(0.5)
	if again, _ := shown.Newest(); again != still {
		t.Error("HOLD let the picture move")
	}
	set(t, r, "looks-hold", "off")
	frame(0.1)
	shown.Gone()
	frame(0.1)
	if r.value("looks-output") != "off" || shut != 0 {
		t.Errorf("the window shut by hand left OUTPUT at %s, and was shut %d times", r.value("looks-output"), shut)
	}
	set(t, r, "looks-output", "window")
	frame(0.1)
	set(t, r, "power-sw", "0")
	frame(0.1)
	if m, _ := shown.Newest(); m != nil {
		t.Error("with the power off the window still has a picture")
	}
	set(t, r, "power-sw", "1", "looks-output", "off")
	frame(0.1)
	if shut != 1 {
		t.Errorf("OUTPUT off shut the window %d times", shut)
	}
}

// Every look the rack comes with loads whole here and has a still.
func TestEveryFactoryLookLoads(t *testing.T) {
	r := newRack(t)
	for _, l := range attractor.LooksFactory() {
		_, skipped, _, err := r.LinkLoad("#"+l.State, false)
		if err != nil || len(skipped) > 0 {
			t.Errorf("%s: skipped %q: %v", l.Name, skipped, err)
		}
		if l.Still == nil || l.Still.Rect.Size() != image.Pt(lookdeck.StillWide, lookdeck.StillHigh) {
			t.Errorf("%s has no still", l.Name)
		}
	}
}

// A look leaves nothing of the one before in the picture: every pad after another has the
// colors that its own link has on a rack just opened.
func TestALookKeepsNoColorsOfTheLast(t *testing.T) {
	r, frame := looksRack(t, mapStore{})
	for i, pad := range []string{"2", "11", "5", "12", "2", "4"} {
		looksPadPress(t, r, pad)
		frame(0.1)
		frame(3)
		look := r.looksBook().Pad(r.looks.deck.On())
		alone := newRack(t)
		if _, _, _, err := alone.LinkLoad("#"+look.State, false); err != nil {
			t.Fatal(err)
		}
		if _, err := alone.Scene(160, 90, 1); err != nil {
			t.Fatal(err)
		}
		for _, id := range []string{"gradient-source", "gradient-colors", "line-width", "auto-rotate", "camera-zoom"} {
			if got, want := r.value(id), alone.value(id); got != want {
				t.Errorf("press %d, %s: %s is %s, want %s", i, look.Name, id, got, want)
			}
		}
	}
}
