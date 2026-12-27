package rackhost

import (
	"slices"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/testpattern"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// testBandRack is a rack with the Video bay on the band TEST and its power on.
func testBandRack(t *testing.T, pairs ...string) *Rack {
	t.Helper()
	r := newRack(t)
	if !slices.Contains(r.ctls[r.byID[videoBand]].Options, videodeck.BandTest) {
		t.Skip("the catalog is from before the band TEST")
	}
	set(t, r, append([]string{videoBand, videodeck.BandTest, videoPower, "1"}, pairs...)...)
	scenePicture(t, r, 80, 60)
	return r
}

func (r *Rack) testShown() (on bool, p testpattern.Pattern) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.videoIn.test.on, r.videoIn.test.pattern
}

// A test pattern is the camera's picture, for all that reads it, while POWER and the
// rack's own power are both on, whichever came first.
func TestATestPatternIsTheCamera(t *testing.T) {
	r := testBandRack(t)
	seen := func() bool {
		scenePicture(t, r, 80, 60)
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.camFrame() != nil
	}
	if on, p := r.testShown(); !on || p != 0 || !seen() {
		t.Fatalf("on %v at pattern %d, seen %v", on, p, seen())
	}
	r.mu.Lock()
	r.press("btn video-next")
	r.mu.Unlock()
	if on, p := r.testShown(); !on || p != 1 {
		t.Errorf("Next: on %v at pattern %d", on, p)
	}
	set(t, r, videoPower, "0")
	if on, _ := r.testShown(); on || seen() {
		t.Error("on with the bay's power off")
	}
	set(t, r, videoPower, "1")
	if on, p := r.testShown(); !on || p != 1 {
		t.Errorf("on again: %v at pattern %d", on, p)
	}
	set(t, r, "power-sw", "0")
	if seen() {
		t.Error("on with the rack's power off")
	}
	set(t, r, "power-sw", "1")
	if !seen() {
		t.Error("what was on is off with the rack's power back")
	}
	set(t, r, videoPower, "0", "power-sw", "0")
	scenePicture(t, r, 80, 60)
	set(t, r, videoPower, "1")
	if on, _ := r.testShown(); on || seen() {
		t.Error("the bay's power put a pattern on in a rack without power")
	}
	set(t, r, "power-sw", "1")
	if !seen() {
		t.Error("the bay's power is on and so is the rack's, and there is no pattern")
	}
}

// The scopes draw a picture that is on, and only what the knobs change makes them
// draw again.
func TestTheVideoScopesDrawThePicture(t *testing.T) {
	r := testBandRack(t)
	if _, ok := r.byID[attractor.VideoTestLevel]; !ok {
		t.Skip("the catalog is from before the Video scopes")
	}
	screens := map[string]func(w, h int) int{}
	lit := func(pix []byte) (n int) {
		for i := 0; i+3 < len(pix); i += 4 {
			if int(pix[i])+int(pix[i+1])+int(pix[i+2]) > 150 {
				n++
			}
		}
		return n
	}
	screens["waveform"] = func(w, h int) int { return lit(r.videoWaveformFrame(w, h).Pix) }
	screens["vectorscope"] = func(w, h int) int { return lit(r.videoVectorFrame(w, h).Pix) }
	screens["picture"] = func(w, h int) int { return lit(r.videoLineFrame(w, h).Pix) }
	on := map[string]int{}
	r.mu.Lock()
	for name, draw := range screens {
		on[name] = draw(200, 120)
	}
	read := r.videoScopes.pictures
	for _, draw := range screens {
		draw(200, 120)
	}
	if r.videoScopes.pictures != read {
		t.Errorf("a picture that stands was read %d times", r.videoScopes.pictures)
	}
	r.mu.Unlock()
	set(t, r, videoPower, "0")
	scenePicture(t, r, 80, 60)
	r.mu.Lock()
	defer r.mu.Unlock()
	for name, draw := range screens {
		if off := draw(200, 120); on[name] < 100 || off >= on[name] {
			t.Errorf("%s: %d pixels lit with a picture and %d without", name, on[name], off)
		}
	}
}

// Both models are in the picture's colors, and stand with nothing on.
func TestThePictureCloudsAreDrawn(t *testing.T) {
	for _, model := range []string{"colorcloud", "waveform3d"} {
		r := newRack(t)
		if c := &r.ctls[r.byID[r.modelControl()]]; !slices.Contains(c.Options, model) {
			c.Options = append(slices.Clone(c.Options), model) // a catalog from before the model
		}
		set(t, r, r.modelControl(), model)
		m := scenePicture(t, r, 160, 90)
		var red, green, blue, holes int
		for i := 0; i+2 < len(m.Px); i += 3 {
			p := [3]uint8(m.Px[i : i+3])
			if p[0] < sceneBack.R || p[1] < sceneBack.G || p[2] < sceneBack.B {
				holes++
			}
			switch {
			case p[0] > 120 && p[1] < 60 && p[2] < 60:
				red++
			case p[1] > 120 && p[0] < 60 && p[2] < 60:
				green++
			case p[2] > 120 && p[0] < 60 && p[1] < 60:
				blue++
			}
		}
		if holes > 0 {
			t.Errorf("%s: %d pixels darker than the background", model, holes)
		}
		if red == 0 || green == 0 || blue == 0 {
			t.Errorf("%s: %d red pixels, %d green, %d blue", model, red, green, blue)
		}
	}
}

// The older waveforms of DEPTH's time, which are dimmer, do not cover the newest one
// where they are behind it.
func TestTheNewestWaveformIsSeen(t *testing.T) {
	r := newRack(t)
	const model = "waveform3d"
	if !slices.Contains(r.ctls[r.byID[r.modelControl()]].Options, model) {
		t.Skip("the catalog is from before the model")
	}
	at := time.Unix(1000, 0)
	r.sound.now = func() time.Time { return at }
	set(t, r, videoBand, videodeck.BandTest, videoPower, "1", "auto-rotate", "0", r.modelControl(), model, attractor.Waveform3DDepth, "2")
	bright := func() (n int) {
		at = at.Add(100 * time.Millisecond)
		m := scenePicture(t, r, 160, 90)
		for i := 0; i+2 < len(m.Px); i += 3 {
			if slices.Max(m.Px[i:i+3]) > 170 {
				n++
			}
		}
		return n
	}
	first := bright()
	for range 30 {
		bright()
	}
	if got := bright(); first == 0 || got < first*9/10 {
		t.Errorf("%d bright pixels, and %d when it was alone", got, first)
	}
}
